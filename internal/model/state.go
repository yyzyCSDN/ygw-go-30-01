package model

import (
	"fmt"
	"sort"
	"strings"
)

// DeviceSnapshot is a read-only view of one device used by dispatch and
// reports.
type DeviceSnapshot struct {
	ID             string
	Group          string
	State          DeviceState
	CurrentVersion string
	TargetVersion  string
	Previous       string
}

// Snapshot renders one device without mutating it.
func (d *Device) Snapshot() DeviceSnapshot {
	return DeviceSnapshot{
		ID:             d.ID,
		Group:          d.Group,
		State:          d.State,
		CurrentVersion: d.CurrentVersion,
		TargetVersion:  d.TargetVersion,
		Previous:       d.PreviousVersion,
	}
}

// VersionSummary renders the lifecycle of one firmware version.
func (f *Firmware) VersionSummary() string {
	return fmt.Sprintf("version=%s state=%s size=%d artifacts=%d",
		f.Version, f.State, f.Size, len(f.Artifacts))
}

// RolloutSummary renders the current state of one rollout.
func (r *Rollout) RolloutSummary() string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("rollout=%s target=%s percent=%d state=%s batches=%d eligible=%d",
		r.ID, r.TargetVersion, r.Percent, r.State, len(r.Batches), r.TotalEligible))
	for _, batch := range r.Batches {
		builder.WriteString(fmt.Sprintf(" [%d:%d/%d]", batch.Index, batch.Cursor, batch.BatchSize()))
	}
	return builder.String()
}

// StateCounts groups devices by state, used by reports.
func StateCounts(devices []*Device) map[DeviceState]int {
	counts := make(map[DeviceState]int)
	for _, device := range devices {
		counts[device.State]++
	}
	return counts
}

// SortedDeviceIDs returns the device ids sorted for deterministic batches.
func SortedDeviceIDs(devices []*Device) []string {
	ids := make([]string, 0, len(devices))
	for _, device := range devices {
		ids = append(ids, device.ID)
	}
	sort.Strings(ids)
	return ids
}

// BatchLabels renders the batch indexes of a rollout.
func BatchLabels(rollout *Rollout) string {
	labels := make([]string, 0, len(rollout.Batches))
	for _, batch := range rollout.Batches {
		labels = append(labels, fmt.Sprintf("%d", batch.Index))
	}
	return strings.Join(labels, ",")
}
