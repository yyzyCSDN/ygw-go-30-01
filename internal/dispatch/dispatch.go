// Package dispatch generates per-device delivery tasks for a firmware wave
// and keeps the assignment checkpoint durable.
package dispatch

import (
	"sort"

	"example.com/firmware/internal/checkpoint"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/version"
)

// Dispatcher creates delivery tasks and records assignments.
type Dispatcher struct {
	registry    *registry.Registry
	versions    *version.Manager
	checkpoints *checkpoint.Store
	tasks       map[string]model.Task
	assigned    map[string]bool
}

// New creates a dispatcher.
func New(reg *registry.Registry, versions *version.Manager, checkpoints *checkpoint.Store) *Dispatcher {
	return &Dispatcher{
		registry:    reg,
		versions:    versions,
		checkpoints: checkpoints,
		tasks:       make(map[string]model.Task),
		assigned:    make(map[string]bool),
	}
}

// Generate creates one task per eligible device and returns the dispatched
// device ids in deterministic order.
func (d *Dispatcher) Generate(deviceIDs []string, target string) ([]string, error) {
	if _, ok := d.versions.Firmware(target); !ok {
		return nil, model.ErrUnknownVersion
	}
	dispatched := make([]string, 0)
	for _, id := range deviceIDs {
		device, ok := d.registry.Device(id)
		if !ok {
			continue
		}
		if device.Terminal() {
			continue
		}
		if d.alreadyAssigned(id) {
			continue
		}
		d.tasks[id] = model.Task{DeviceID: id, Target: target, State: "pending", Assigned: true}
		d.assigned[id] = true
		device.State = model.DeviceDownloading
		device.TargetVersion = target
		d.registry.Update(device)
		dispatched = append(dispatched, id)
	}
	sort.Strings(dispatched)
	d.checkpoints.Record(d.snapshot())
	return dispatched, nil
}

// Task returns one task by device id.
func (d *Dispatcher) Task(deviceID string) (model.Task, bool) {
	task, ok := d.tasks[deviceID]
	return task, ok
}

// Assigned reports whether a device received a task in this session or in the
// latest checkpoint.
func (d *Dispatcher) Assigned(deviceID string) bool {
	return d.alreadyAssigned(deviceID)
}

// Tasks returns every task sorted by device id.
func (d *Dispatcher) Tasks() []model.Task {
	ids := make([]string, 0, len(d.tasks))
	for id := range d.tasks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]model.Task, 0, len(ids))
	for _, id := range ids {
		result = append(result, d.tasks[id])
	}
	return result
}

// Count returns how many tasks were created.
func (d *Dispatcher) Count() int {
	return len(d.tasks)
}

// alreadyAssigned merges the in-memory assignment with the checkpoint so a
// crash cannot re-deliver a task.
func (d *Dispatcher) alreadyAssigned(deviceID string) bool {
	if d.assigned[deviceID] {
		return true
	}
	return d.checkpoints.Assigned(deviceID)
}

// snapshot renders the durable assignment state of the dispatcher.
func (d *Dispatcher) snapshot() checkpoint.Snapshot {
	assigned := make(map[string]bool, len(d.assigned))
	recorded := make(map[string]bool, len(d.assigned))
	for id, value := range d.assigned {
		assigned[id] = value
		recorded[id] = value
	}
	return checkpoint.Snapshot{
		RolloutCursor: make(map[string]int),
		Assigned:      assigned,
		Recorded:      recorded,
		Percent:       make(map[string]int),
	}
}
