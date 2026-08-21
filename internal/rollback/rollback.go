// Package rollback reverts failed upgrades to the previous firmware version
// without clobbering newer manual upgrades.
package rollback

import (
	"time"

	"example.com/firmware/internal/audit"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
)

// Executor performs rollback decisions for failed upgrades.
type Executor struct {
	registry *registry.Registry
	audit    *audit.Journal
	now      func() time.Time
	locked   map[string]bool
}

// New creates a rollback executor.
func New(reg *registry.Registry, journal *audit.Journal, now func() time.Time) *Executor {
	if now == nil {
		now = time.Now
	}
	return &Executor{registry: reg, audit: journal, now: now, locked: make(map[string]bool)}
}

// Rollback reverts one device to its previous version. A device that was
// manually moved to a newer version is left untouched.
func (e *Executor) Rollback(deviceID string) error {
	device, ok := e.registry.Device(deviceID)
	if !ok {
		return model.ErrUnknownDevice
	}
	if !e.recoverable(device) {
		return nil
	}
	previous := device.PreviousVersion
	if previous == "" {
		return nil
	}
	if e.manuallyUpgraded(device) {
		return nil
	}
	target := device.TargetVersion
	device.State = model.DeviceRolledBack
	device.CurrentVersion = previous
	device.TargetVersion = ""
	device.UpdatedAt = e.now()
	e.registry.Update(device)
	e.audit.Record(model.UpgradeRecord{
		DeviceID: deviceID,
		From:     target,
		To:       previous,
		Result:   "rolled_back",
		At:       e.now(),
	})
	return nil
}

// Lock prevents automatic rollback of one device.
func (e *Executor) Lock(deviceID string) {
	e.locked[deviceID] = true
}

// Unlock re-enables automatic rollback of one device.
func (e *Executor) Unlock(deviceID string) {
	delete(e.locked, deviceID)
}

// Locked reports whether one device is excluded from automatic rollback.
func (e *Executor) Locked(deviceID string) bool {
	return e.locked[deviceID]
}

// recoverable reports whether a device is in a state that may be rolled back.
func (e *Executor) recoverable(device *model.Device) bool {
	if e.locked[device.ID] {
		return false
	}
	return device.State == model.DeviceFailed || device.State == model.DeviceVerifying
}

// manuallyUpgraded reports whether the device moved past its failed target,
// in which case an automatic rollback would regress a newer version.
func (e *Executor) manuallyUpgraded(device *model.Device) bool {
	if device.CurrentVersion == "" {
		return false
	}
	return device.CurrentVersion != device.PreviousVersion
}
