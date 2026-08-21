package report

import (
	"fmt"
	"strings"

	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
)

// Table renders a fixed-width fleet table.
func Table(reg *registry.Registry) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("%-14s %-10s %-12s %-10s %-10s\n",
		"DEVICE", "GROUP", "STATE", "CURRENT", "TARGET"))
	for _, device := range reg.AllDevices() {
		builder.WriteString(fmt.Sprintf("%-14s %-10s %-12s %-10s %-10s\n",
			device.ID, device.Group, device.State, device.CurrentVersion, device.TargetVersion))
	}
	return builder.String()
}

// VersionTable renders the firmware versions of the fleet.
func VersionTable(manager VersionLister) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("%-12s %-12s %-10s %-10s\n", "VERSION", "STATE", "SIZE", "ARTIFACTS"))
	for _, name := range manager.Versions() {
		firmware, ok := manager.Firmware(name)
		if !ok {
			continue
		}
		builder.WriteString(fmt.Sprintf("%-12s %-12s %-10d %-10d\n",
			name, firmware.State, firmware.Size, len(firmware.Artifacts)))
	}
	return builder.String()
}

// VersionLister is the version surface the table consumes.
type VersionLister interface {
	Versions() []string
	Firmware(version string) (*model.Firmware, bool)
}

// GroupCounts renders the device count of every group.
func GroupCounts(reg *registry.Registry) string {
	var builder strings.Builder
	for _, group := range reg.GroupNames() {
		devices := reg.DevicesInGroup(group)
		builder.WriteString(fmt.Sprintf("group=%s devices=%d\n", group, len(devices)))
	}
	return builder.String()
}
