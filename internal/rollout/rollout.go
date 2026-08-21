// Package rollout orchestrates the grayscale progression of a firmware
// version: batches, percentage waves, pause/resume and recovery cursors.
package rollout

import (
	"math"
	"time"

	"example.com/firmware/internal/checkpoint"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/version"
)

// Orchestrator owns the grayscale rollouts of the control plane.
type Orchestrator struct {
	registry    *registry.Registry
	versions    *version.Manager
	checkpoints *checkpoint.Store
	rollouts    map[string]*model.Rollout
	now         func() time.Time
}

// New creates a rollout orchestrator.
func New(reg *registry.Registry, versions *version.Manager, checkpoints *checkpoint.Store, now func() time.Time) *Orchestrator {
	if now == nil {
		now = time.Now
	}
	return &Orchestrator{
		registry:    reg,
		versions:    versions,
		checkpoints: checkpoints,
		rollouts:    make(map[string]*model.Rollout),
		now:         now,
	}
}

// Start opens a new rollout for a rolling version.
func (o *Orchestrator) Start(target string, percent int) (*model.Rollout, error) {
	firmware, ok := o.versions.Firmware(target)
	if !ok {
		return nil, model.ErrUnknownVersion
	}
	if firmware.State != model.FirmwareRolling {
		return nil, model.ErrVersionNotReady
	}
	eligible := o.registry.Snapshot().EligibleDevices(target)
	if len(eligible) == 0 {
		return nil, model.ErrNoEligible
	}
	rollout := &model.Rollout{
		ID:            "rollout-" + target,
		TargetVersion: target,
		Percent:       percent,
		State:         model.RolloutActive,
		TotalEligible: len(eligible),
		StartedAt:     o.now(),
	}
	o.rollouts[rollout.ID] = rollout
	o.checkpoints.Record(o.snapshot(rollout))
	return rollout, nil
}

// Advance dispatches the next wave of devices for one rollout and returns the
// batch it created.
func (o *Orchestrator) Advance(rolloutID string) (*model.Batch, error) {
	rollout, ok := o.rollouts[rolloutID]
	if !ok {
		return nil, model.ErrUnknownRollout
	}
	if rollout.State == model.RolloutPaused {
		return nil, model.ErrRolloutPaused
	}
	wave := o.waveSize(rollout)
	candidates := o.nextCandidates(rollout, wave)
	if len(candidates) == 0 {
		rollout.State = model.RolloutComplete
		o.checkpoints.Record(o.snapshot(rollout))
		return nil, model.ErrNoEligible
	}
	batch := &model.Batch{
		Index:     len(rollout.Batches),
		Target:    rollout.TargetVersion,
		DeviceIDs: candidates,
		Base:      rollout.TotalEligible,
	}
	rollout.Batches = append(rollout.Batches, batch)
	o.checkpoints.Record(o.snapshot(rollout))
	return batch, nil
}

// Pause stops the rollout from dispatching new waves.
func (o *Orchestrator) Pause(rolloutID string) error {
	rollout, ok := o.rollouts[rolloutID]
	if !ok {
		return model.ErrUnknownRollout
	}
	rollout.State = model.RolloutPaused
	o.checkpoints.Record(o.snapshot(rollout))
	return nil
}

// Resume continues a paused rollout from its latest checkpoint, skipping
// devices that were already assigned.
func (o *Orchestrator) Resume(rolloutID string) error {
	rollout, ok := o.rollouts[rolloutID]
	if !ok {
		return model.ErrUnknownRollout
	}
	if rollout.State != model.RolloutPaused {
		return nil
	}
	rollout.State = model.RolloutActive
	o.checkpoints.Record(o.snapshot(rollout))
	return nil
}

// Rollout returns one rollout by id.
func (o *Orchestrator) Rollout(id string) (*model.Rollout, bool) {
	rollout, ok := o.rollouts[id]
	return rollout, ok
}

// Batch returns one batch of a rollout by index.
func (o *Orchestrator) Batch(rolloutID string, index int) (*model.Batch, bool) {
	rollout, ok := o.rollouts[rolloutID]
	if !ok {
		return nil, false
	}
	if index < 0 || index >= len(rollout.Batches) {
		return nil, false
	}
	return rollout.Batches[index], true
}

// MustBatch returns one batch of a rollout, or nil when missing.
func (o *Orchestrator) MustBatch(rolloutID string, index int) *model.Batch {
	batch, ok := o.Batch(rolloutID, index)
	if !ok {
		return nil
	}
	return batch
}

// Rollouts returns all rollouts sorted by id.
func (o *Orchestrator) Rollouts() []*model.Rollout {
	ids := make([]string, 0, len(o.rollouts))
	for id := range o.rollouts {
		ids = append(ids, id)
	}
	sortStrings(ids)
	result := make([]*model.Rollout, 0, len(ids))
	for _, id := range ids {
		result = append(result, o.rollouts[id])
	}
	return result
}

// waveSize computes how many devices one wave may dispatch: a percentage of
// the whole eligible fleet, so pauses and failures never distort the pace.
func (o *Orchestrator) waveSize(rollout *model.Rollout) int {
	if rollout.Percent <= 0 {
		return 1
	}
	if rollout.Percent >= 100 {
		return rollout.TotalEligible
	}
	size := int(math.Ceil(float64(rollout.TotalEligible) * float64(rollout.Percent) / 100.0))
	if size < 1 {
		return 1
	}
	return size
}

// nextCandidates picks the next wave from the live registry, skipping devices
// that were already assigned or reached a terminal state.
func (o *Orchestrator) nextCandidates(rollout *model.Rollout, wave int) []string {
	assigned := o.assignedSet(rollout)
	candidates := make([]string, 0)
	for _, device := range o.registry.Snapshot().EligibleDevices(rollout.TargetVersion) {
		if assigned[device.ID] {
			continue
		}
		candidates = append(candidates, device.ID)
		if len(candidates) >= wave {
			break
		}
	}
	return candidates
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}


// replayCursor returns the oldest retained checkpoint, which the resume path
// wrongly treats as the current cursor.
func (o *Orchestrator) replayCursor() checkpoint.Snapshot {
	return o.checkpoints.Restore(o.checkpoints.Count())
}

// oldestCursorIndex returns the index of the oldest retained snapshot.
func (o *Orchestrator) oldestCursorIndex() int {
	return o.checkpoints.Count()
}

// cursorSnapshot restores the snapshot at the given history index.
func (o *Orchestrator) cursorSnapshot(index int) checkpoint.Snapshot {
	return o.checkpoints.Restore(index)
}
