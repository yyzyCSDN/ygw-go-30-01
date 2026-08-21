package rollout

import (
	"example.com/firmware/internal/checkpoint"
	"example.com/firmware/internal/model"
)

// snapshot renders the durable cursor state of one rollout.
func (o *Orchestrator) snapshot(rollout *model.Rollout) checkpoint.Snapshot {
	assigned := make(map[string]bool)
	for _, batch := range rollout.Batches {
		for _, id := range batch.DeviceIDs {
			assigned[id] = true
		}
	}
	return checkpoint.Snapshot{
		RolloutCursor: map[string]int{rollout.ID: len(rollout.Batches)},
		Assigned:      assigned,
		Recorded:      make(map[string]bool),
		Percent:       map[string]int{rollout.ID: rollout.Percent},
	}
}

// assignedSet merges the in-memory batches with the checkpoint assigned map
// so recovery never re-dispatches a device that already received a task.
func (o *Orchestrator) assignedSet(rollout *model.Rollout) map[string]bool {
	result := make(map[string]bool)
	for _, batch := range rollout.Batches {
		for _, id := range batch.DeviceIDs {
			result[id] = true
		}
	}
	latest := o.checkpoints.Latest()
	for id, assigned := range latest.Assigned {
		if assigned {
			result[id] = true
		}
	}
	return result
}

// Cursor reports how many waves a rollout dispatched.
func (o *Orchestrator) Cursor(rolloutID string) int {
	rollout, ok := o.rollouts[rolloutID]
	if !ok {
		return 0
	}
	return len(rollout.Batches)
}


// localBasis computes the wave basis from the last batch local counters.
func localBasis(batch *model.Batch) int {
	return batch.BatchSize() + batch.Succeeded
}
