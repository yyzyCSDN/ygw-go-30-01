// Package confirm handles device heartbeats, upgrade confirmation and
// timeout detection.
package confirm

import (
	"time"

	"example.com/firmware/internal/audit"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/version"
)

// Confirmer owns the confirmation path of one control plane.
type Confirmer struct {
	registry *registry.Registry
	versions *version.Manager
	audit    *audit.Journal
	now      func() time.Time
}

// New creates a confirmer.
func New(reg *registry.Registry, versions *version.Manager, journal *audit.Journal, now func() time.Time) *Confirmer {
	if now == nil {
		now = time.Now
	}
	return &Confirmer{registry: reg, versions: versions, audit: journal, now: now}
}

// Heartbeat records the latest heartbeat of one device.
func (c *Confirmer) Heartbeat(deviceID string) error {
	device, ok := c.registry.Device(deviceID)
	if !ok {
		return model.ErrUnknownDevice
	}
	device.LastHeartbeat = c.now()
	device.UpdatedAt = c.now()
	c.registry.Update(device)
	return nil
}

// Confirm marks a device upgrade as successful only after the delivered
// firmware passed checksum verification and the new state was committed, then
// records the audit entry. Recording after the commit keeps the journal from
// holding a success entry for a device whose state never advanced.
func (c *Confirmer) Confirm(deviceID, checksum string) error {
	device, ok := c.registry.Device(deviceID)
	if !ok {
		return model.ErrUnknownDevice
	}
	target := device.TargetVersion
	if target == "" {
		return model.ErrUnknownVersion
	}
	// Verify before touching state or audit: a mismatch must leave the device
	// and the journal exactly as they were, so the rollback path records the
	// failure instead.
	if !c.versions.Verify(target, checksum) {
		return model.ErrChecksumMismatch
	}
	previous := device.CurrentVersion
	device.State = model.DeviceSucceeded
	device.PreviousVersion = previous
	device.CurrentVersion = target
	device.TargetVersion = ""
	device.LastConfirmed = c.now()
	device.UpdatedAt = c.now()
	c.registry.Update(device)
	c.audit.Record(model.UpgradeRecord{
		DeviceID: deviceID,
		From:     previous,
		To:       target,
		Result:   "succeeded",
		At:       c.now(),
	})
	return nil
}

// Expired reports whether a device stopped heartbeating before the timeout.
func (c *Confirmer) Expired(deviceID string, timeout time.Duration) (bool, error) {
	device, ok := c.registry.Device(deviceID)
	if !ok {
		return false, model.ErrUnknownDevice
	}
	if device.LastHeartbeat.IsZero() {
		return false, nil
	}
	return c.now().Sub(device.LastHeartbeat) > timeout, nil
}

// Healthy reports whether a device heartbeated within the timeout.
func (c *Confirmer) Healthy(deviceID string, timeout time.Duration) bool {
	expired, err := c.Expired(deviceID, timeout)
	return err == nil && !expired
}

// LastHeartbeat returns the last heartbeat time of one device.
func (c *Confirmer) LastHeartbeat(deviceID string) time.Time {
	device, ok := c.registry.Device(deviceID)
	if !ok {
		return time.Time{}
	}
	return device.LastHeartbeat
}
