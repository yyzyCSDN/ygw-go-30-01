// Package version manages firmware versions, their integrity artifacts and
// the publish state machine.
package version

import (
	"sort"

	"example.com/firmware/internal/model"
)

// Manager owns the firmware version registry.
type Manager struct {
	firmwares map[string]*model.Firmware
}

// New creates an empty version manager.
func New() *Manager {
	return &Manager{firmwares: make(map[string]*model.Firmware)}
}

// Register adds a draft firmware version.
func (m *Manager) Register(firmware *model.Firmware) error {
	if _, exists := m.firmwares[firmware.Version]; exists {
		return model.ErrUnknownVersion
	}
	firmware.State = model.FirmwareDraft
	m.firmwares[firmware.Version] = firmware
	return nil
}

// Stage moves a draft version to staged after its artifacts are persisted.
func (m *Manager) Stage(version string) error {
	firmware, ok := m.firmwares[version]
	if !ok {
		return model.ErrUnknownVersion
	}
	if firmware.State != model.FirmwareDraft {
		return model.ErrVersionNotReady
	}
	firmware.State = model.FirmwareStaged
	return nil
}

// Publish moves a staged version into the rolling state, starting the
// grayscale rollout for it.
func (m *Manager) Publish(version string) error {
	firmware, ok := m.firmwares[version]
	if !ok {
		return model.ErrUnknownVersion
	}
	if firmware.State != model.FirmwareStaged {
		return model.ErrVersionNotReady
	}
	if !m.artifactsReady(firmware) {
		return model.ErrChecksumMismatch
	}
	firmware.State = model.FirmwareRolling
	return nil
}

// Complete marks a rolling version as fully delivered.
func (m *Manager) Complete(version string) error {
	firmware, ok := m.firmwares[version]
	if !ok {
		return model.ErrUnknownVersion
	}
	if firmware.State == model.FirmwareRolling || firmware.State == model.FirmwarePaused {
		firmware.State = model.FirmwareCompleted
		return nil
	}
	return model.ErrVersionNotReady
}

// Firmware returns one version by name.
func (m *Manager) Firmware(version string) (*model.Firmware, bool) {
	firmware, ok := m.firmwares[version]
	return firmware, ok
}

// Active returns the version currently rolling, if any.
func (m *Manager) Active() (*model.Firmware, bool) {
	for _, firmware := range m.firmwares {
		if firmware.State == model.FirmwareRolling {
			return firmware, true
		}
	}
	return nil, false
}

// Verify checks the checksum of one version against the expected value.
func (m *Manager) Verify(version, checksum string) bool {
	firmware, ok := m.firmwares[version]
	if !ok {
		return false
	}
	return firmware.Checksum != "" && firmware.Checksum == checksum
}

// States returns the lifecycle state of every version, sorted by name.
func (m *Manager) States() map[string]model.FirmwareState {
	result := make(map[string]model.FirmwareState, len(m.firmwares))
	for version, firmware := range m.firmwares {
		result[version] = firmware.State
	}
	return result
}

// Versions returns the version names, sorted.
func (m *Manager) Versions() []string {
	names := make([]string, 0, len(m.firmwares))
	for name := range m.firmwares {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// artifactsReady reports whether the integrity artifacts are persisted.
func (m *Manager) artifactsReady(firmware *model.Firmware) bool {
	return firmware.Checksum != "" && firmware.Signature != "" && len(firmware.Artifacts) > 0
}
