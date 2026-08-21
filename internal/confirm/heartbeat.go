package confirm

import (
	"sort"
	"time"

	"example.com/firmware/internal/model"
)

// HeartbeatTable tracks the heartbeat times of a fleet for reporting.
type HeartbeatTable struct {
	times map[string]time.Time
}

// NewHeartbeatTable creates an empty heartbeat table.
func NewHeartbeatTable() *HeartbeatTable {
	return &HeartbeatTable{times: make(map[string]time.Time)}
}

// Observe records one heartbeat observation.
func (h *HeartbeatTable) Observe(deviceID string, at time.Time) {
	h.times[deviceID] = at
}

// Last returns the latest observation of one device.
func (h *HeartbeatTable) Last(deviceID string) time.Time {
	return h.times[deviceID]
}

// Stale returns the ids of devices without a heartbeat after the cutoff.
func (h *HeartbeatTable) Stale(cutoff time.Time) []string {
	ids := make([]string, 0)
	for id, at := range h.times {
		if at.Before(cutoff) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// Merge folds the device registry heartbeat times into the table.
func (h *HeartbeatTable) Merge(devices []*model.Device) {
	for _, device := range devices {
		if !device.LastHeartbeat.IsZero() {
			h.times[device.ID] = device.LastHeartbeat
		}
	}
}

// Size returns how many devices have observations.
func (h *HeartbeatTable) Size() int {
	return len(h.times)
}
