package confirm

import (
	"sort"
	"time"

	"example.com/firmware/internal/model"
)

// Watchdog is the timeout policy of the confirmation path.
type Watchdog struct {
	Timeout time.Duration
	Grace   time.Duration
}

// DefaultWatchdog allows five minutes of silence before a device is treated
// as lost, plus a short grace period.
func DefaultWatchdog() Watchdog {
	return Watchdog{Timeout: 5 * time.Minute, Grace: 30 * time.Second}
}

// Expired reports whether the given heartbeat time is older than the timeout.
func (w Watchdog) Expired(lastHeartbeat, at time.Time) bool {
	if lastHeartbeat.IsZero() {
		return false
	}
	return at.Sub(lastHeartbeat) > w.Timeout+w.Grace
}

// Due reports whether a device is due for a watchdog sweep.
func (w Watchdog) Due(lastHeartbeat, at time.Time) bool {
	if lastHeartbeat.IsZero() {
		return true
	}
	return at.Sub(lastHeartbeat) >= w.Timeout
}

// Sweep scans the fleet for devices that stopped heartbeating.
func (c *Confirmer) Sweep(timeout time.Duration) []string {
	ids := make([]string, 0)
	for _, device := range c.registry.AllDevices() {
		expired, err := c.Expired(device.ID, timeout)
		if err == nil && expired {
			ids = append(ids, device.ID)
		}
	}
	sort.Strings(ids)
	return ids
}

// SweepInFlight scans only devices that are mid-upgrade.
func (c *Confirmer) SweepInFlight(timeout time.Duration) []string {
	ids := make([]string, 0)
	for _, device := range c.registry.AllDevices() {
		if device.State != model.DeviceDownloading && device.State != model.DeviceInstalling &&
			device.State != model.DeviceVerifying {
			continue
		}
		expired, err := c.Expired(device.ID, timeout)
		if err == nil && expired {
			ids = append(ids, device.ID)
		}
	}
	sort.Strings(ids)
	return ids
}
