package registry

import (
	"sort"

	"github.com/spaolacci/murmur3"

	"example.com/firmware/internal/model"
)

// FleetView is a defensive snapshot of the whole device fleet taken before a
// dispatch or rollout decision.
type FleetView struct {
	Devices []model.DeviceSnapshot
}

// Snapshot returns a defensive copy of the fleet state.
func (r *Registry) Snapshot() FleetView {
	devices := r.AllDevices()
	views := make([]model.DeviceSnapshot, 0, len(devices))
	for _, device := range devices {
		views = append(views, device.Snapshot())
	}
	return FleetView{Devices: views}
}

// EligibleDevices filters the view to devices that can still take the target
// version, sorted by id.
func (v FleetView) EligibleDevices(target string) []model.DeviceSnapshot {
	result := make([]model.DeviceSnapshot, 0)
	for _, device := range v.Devices {
		if device.CurrentVersion == target {
			continue
		}
		if device.State == model.DeviceSucceeded || device.State == model.DeviceFailed ||
			device.State == model.DeviceRolledBack {
			continue
		}
		result = append(result, device)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

// ByID indexes the view by device id.
func (v FleetView) ByID() map[string]model.DeviceSnapshot {
	result := make(map[string]model.DeviceSnapshot, len(v.Devices))
	for _, device := range v.Devices {
		result[device.ID] = device
	}
	return result
}

// GroupOf returns the group of one device in the view.
func (v FleetView) GroupOf(id string) string {
	for _, device := range v.Devices {
		if device.ID == id {
			return device.Group
		}
	}
	return ""
}

// StateCounts aggregates the view by device state.
func (v FleetView) StateCounts() map[model.DeviceState]int {
	counts := make(map[model.DeviceState]int)
	for _, device := range v.Devices {
		counts[device.State]++
	}
	return counts
}

// HashBucket divides device ids into buckets using the murmur hash of the id,
// which keeps batch membership stable across restarts.
func HashBucket(id string, buckets int) int {
	return hashBucket(id, buckets)
}

func hashBucket(id string, buckets int) int {
	if buckets <= 0 {
		return 0
	}
	hash := murmur3.Sum32([]byte(id))
	return int(hash % uint32(buckets))
}
