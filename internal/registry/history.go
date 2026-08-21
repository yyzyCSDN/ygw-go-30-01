package registry

import (
	"sort"

	"example.com/firmware/internal/model"
)

// VersionEvent is one recorded version change of a device.
type VersionEvent struct {
	DeviceID string
	From     string
	To       string
	Reason   string
	At       string
}

// History tracks the version timeline of every device.
type History struct {
	events []VersionEvent
}

// NewHistory creates an empty version history.
func NewHistory() *History {
	return &History{}
}

// Record appends one version event.
func (h *History) Record(event VersionEvent) {
	h.events = append(h.events, event)
}

// ForDevice returns the events of one device, oldest first.
func (h *History) ForDevice(deviceID string) []VersionEvent {
	result := make([]VersionEvent, 0)
	for _, event := range h.events {
		if event.DeviceID == deviceID {
			result = append(result, event)
		}
	}
	return result
}

// Events returns every event sorted by device id then timestamp.
func (h *History) Events() []VersionEvent {
	result := append([]VersionEvent(nil), h.events...)
	sort.Slice(result, func(i, j int) bool {
		if result[i].DeviceID != result[j].DeviceID {
			return result[i].DeviceID < result[j].DeviceID
		}
		return result[i].At < result[j].At
	})
	return result
}

// Count returns the number of recorded events.
func (h *History) Count() int {
	return len(h.events)
}

// VersionsTouched returns the distinct target versions in the history.
func (h *History) VersionsTouched() []string {
	seen := make(map[string]bool)
	for _, event := range h.events {
		seen[event.To] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Capture snapshots the current version of every device into the history.
func (h *History) Capture(reg *Registry, reason string, at string) {
	for _, device := range reg.AllDevices() {
		if device.CurrentVersion == "" {
			continue
		}
		h.events = append(h.events, VersionEvent{
			DeviceID: device.ID,
			From:     device.PreviousVersion,
			To:       device.CurrentVersion,
			Reason:   reason,
			At:       at,
		})
	}
}

// Describe renders the version history of one device.
func (h *History) Describe(deviceID string) string {
	result := ""
	for _, event := range h.ForDevice(deviceID) {
		if result != "" {
			result += " -> "
		}
		result += event.To + "@" + event.At
	}
	return result
}

// ReasonCount counts the events of one reason.
func (h *History) ReasonCount(reason string) int {
	count := 0
	for _, event := range h.events {
		if event.Reason == reason {
			count++
		}
	}
	return count
}

// AtVersion counts the devices that ever reached one version.
func (h *History) AtVersion(target string) int {
	seen := make(map[string]bool)
	for _, event := range h.events {
		if event.To == target {
			seen[event.DeviceID] = true
		}
	}
	return len(seen)
}

var _ = model.DeviceIdle
