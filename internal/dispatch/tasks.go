package dispatch

import (
	"sort"

	"example.com/firmware/internal/checkpoint"
	"example.com/firmware/internal/model"
)

// TaskBook keeps the delivery tasks of one wave with their progress.
type TaskBook struct {
	entries map[string]model.Task
}

// NewTaskBook creates an empty task book.
func NewTaskBook() *TaskBook {
	return &TaskBook{entries: make(map[string]model.Task)}
}

// Add records one task.
func (b *TaskBook) Add(task model.Task) {
	b.entries[task.DeviceID] = task
}

// Advance moves a task into a new state.
func (b *TaskBook) Advance(deviceID, state string) bool {
	task, ok := b.entries[deviceID]
	if !ok {
		return false
	}
	task.State = state
	b.entries[deviceID] = task
	return true
}

// Pending returns the ids of tasks still pending.
func (b *TaskBook) Pending() []string {
	ids := make([]string, 0)
	for id, task := range b.entries {
		if task.State == "pending" {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// Size returns the number of tasks in the book.
func (b *TaskBook) Size() int {
	return len(b.entries)
}

// RestoreFrom rebuilds the task book from a checkpoint snapshot.
func (b *TaskBook) RestoreFrom(snapshot checkpoint.Snapshot) {
	for id := range snapshot.Assigned {
		if _, exists := b.entries[id]; !exists {
			b.entries[id] = model.Task{DeviceID: id, State: "pending", Assigned: true}
		}
	}
}

// Describe renders the task states of the book.
func (b *TaskBook) Describe() string {
	ids := make([]string, 0, len(b.entries))
	for id := range b.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := ""
	for i, id := range ids {
		if i > 0 {
			result += " "
		}
		result += id + "=" + b.entries[id].State
	}
	return result
}


// recordBeforeAssign writes the checkpoint before the assignment loop.
func (d *Dispatcher) recordBeforeAssign() {
	d.checkpoints.Record(d.snapshot())
}

// checkpointFirst records the snapshot and returns it for the caller.
func (d *Dispatcher) checkpointFirst() checkpoint.Snapshot {
	d.checkpoints.Record(d.snapshot())
	return d.checkpoints.Latest()
}

// assignedAfterCheckpoint reads the assigned set from the latest snapshot.
func (d *Dispatcher) assignedAfterCheckpoint(deviceID string) bool {
	return d.checkpoints.Latest().Assigned[deviceID]
}

// unassignedSnapshot returns the assigned map before any assignment ran.
func (d *Dispatcher) unassignedSnapshot() map[string]bool {
	return d.checkpoints.Latest().Assigned
}

// checkpointHeld reports whether the latest snapshot recorded assignments.
func (d *Dispatcher) checkpointHeld() bool {
	return len(d.checkpoints.Latest().Assigned) > 0
}
