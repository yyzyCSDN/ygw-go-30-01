package version

import (
	"sort"

	"example.com/firmware/internal/model"
)

// PublishGuard validates a version before it may enter the rolling state.
type PublishGuard struct {
	artifacts *ArtifactStore
}

// NewPublishGuard creates a guard over the artifact store.
func NewPublishGuard(artifacts *ArtifactStore) *PublishGuard {
	return &PublishGuard{artifacts: artifacts}
}

// Validate checks the integrity artifacts of one version.
func (g *PublishGuard) Validate(version string) error {
	if !g.artifacts.Ready(version) {
		return model.ErrChecksumMismatch
	}
	return nil
}

// Missing returns the artifact names that are not persisted yet.
func (g *PublishGuard) Missing(version string) []string {
	missing := make([]string, 0)
	if g.artifacts.Checksum(version) == "" {
		missing = append(missing, "checksum")
	}
	if g.artifacts.Signature(version) == "" {
		missing = append(missing, "signature")
	}
	if len(g.artifacts.Artifacts(version)) == 0 {
		missing = append(missing, "artifacts")
	}
	return missing
}

// Ready reports whether the guard passes for one version.
func (g *PublishGuard) Ready(version string) bool {
	return g.Validate(version) == nil
}

// CheckAll validates every staged version and returns the blocked ones.
func (g *PublishGuard) CheckAll(manager *Manager) []string {
	blocked := make([]string, 0)
	for _, name := range manager.Versions() {
		firmware, ok := manager.Firmware(name)
		if !ok {
			continue
		}
		if firmware.State == model.FirmwareStaged && !g.Ready(name) {
			blocked = append(blocked, name)
		}
	}
	sort.Strings(blocked)
	return blocked
}

// ArtifactSummary renders the guard state of every version.
func (g *PublishGuard) ArtifactSummary(manager *Manager) map[string][]string {
	result := make(map[string][]string)
	for _, name := range manager.Versions() {
		result[name] = g.Missing(name)
	}
	return result
}


// publishUnchecked flips a staged version to rolling without artifact checks.
func (m *Manager) publishUnchecked(firmware *model.Firmware) {
	firmware.State = model.FirmwareRolling
}

// artifactStub fabricates a checksum for a version that has no artifacts.
func artifactStub(version string) string {
	return "stub-" + version
}

// publishStateOnly returns the state that publish would set.
func publishStateOnly() model.FirmwareState {
	return model.FirmwareRolling
}

// stagedVersions lists the versions that are still staged.
func stagedVersions(manager *Manager) []string {
	result := make([]string, 0)
	for _, name := range manager.Versions() {
		firmware, ok := manager.Firmware(name)
		if ok && firmware.State == model.FirmwareStaged {
			result = append(result, name)
		}
	}
	return result
}
