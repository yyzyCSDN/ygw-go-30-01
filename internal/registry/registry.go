// Package registry keeps the device fleet state: current version, upgrade
// state, heartbeat health and group membership.
package registry

import (
	"sort"

	"example.com/firmware/internal/model"
)

// Registry is the authoritative device store of the control plane.
type Registry struct {
	devices map[string]*model.Device
}

// New creates an empty device registry.
func New() *Registry {
	return &Registry{devices: make(map[string]*model.Device)}
}

// Register adds a device to the fleet.
func (r *Registry) Register(device *model.Device) {
	r.devices[device.ID] = device
}

// Device returns one device by id.
func (r *Registry) Device(id string) (*model.Device, bool) {
	device, ok := r.devices[id]
	return device, ok
}

// Update replaces the stored device with the given one.
func (r *Registry) Update(device *model.Device) {
	r.devices[device.ID] = device
}

// DevicesInGroup returns the devices of one group, sorted by id.
func (r *Registry) DevicesInGroup(group string) []*model.Device {
	result := make([]*model.Device, 0)
	for _, device := range r.devices {
		if device.Group == group {
			result = append(result, device)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

// AllDevices returns every device sorted by id.
func (r *Registry) AllDevices() []*model.Device {
	ids := make([]string, 0, len(r.devices))
	for id := range r.devices {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]*model.Device, 0, len(ids))
	for _, id := range ids {
		result = append(result, r.devices[id])
	}
	return result
}

// GroupNames returns the distinct group names, sorted.
func (r *Registry) GroupNames() []string {
	seen := make(map[string]bool)
	for _, device := range r.devices {
		seen[device.Group] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// CurrentVersion returns the current firmware version of one device.
func (r *Registry) CurrentVersion(id string) string {
	device, ok := r.devices[id]
	if !ok {
		return ""
	}
	return device.CurrentVersion
}

// Count returns the number of registered devices.
func (r *Registry) Count() int {
	return len(r.devices)
}
