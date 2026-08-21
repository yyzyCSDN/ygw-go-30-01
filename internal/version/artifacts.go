package version

import (
	"fmt"
	"hash/crc32"
	"sort"
	"strings"

	"example.com/firmware/internal/model"
)

// ArtifactStore is the integrity-artifact repository of one version.
type ArtifactStore struct {
	checksums  map[string]string
	signatures map[string]string
	sizes      map[string]int64
	artifacts  map[string][]string
}

// NewArtifacts creates an empty artifact store.
func NewArtifacts() *ArtifactStore {
	return &ArtifactStore{
		checksums:  make(map[string]string),
		signatures: make(map[string]string),
		sizes:      make(map[string]int64),
		artifacts:  make(map[string][]string),
	}
}

// Persist writes the checksum, signature and artifact list of one version.
func (a *ArtifactStore) Persist(firmware *model.Firmware) {
	a.checksums[firmware.Version] = firmware.Checksum
	a.signatures[firmware.Version] = firmware.Signature
	a.sizes[firmware.Version] = firmware.Size
	a.artifacts[firmware.Version] = append([]string(nil), firmware.Artifacts...)
}

// Checksum returns the stored checksum of one version.
func (a *ArtifactStore) Checksum(version string) string {
	return a.checksums[version]
}

// Signature returns the stored signature of one version.
func (a *ArtifactStore) Signature(version string) string {
	return a.signatures[version]
}

// Size returns the stored size of one version.
func (a *ArtifactStore) Size(version string) int64 {
	return a.sizes[version]
}

// Artifacts returns the stored artifact names of one version.
func (a *ArtifactStore) Artifacts(version string) []string {
	return append([]string(nil), a.artifacts[version]...)
}

// Ready reports whether every integrity artifact of one version is present.
func (a *ArtifactStore) Ready(version string) bool {
	return a.checksums[version] != "" && a.signatures[version] != "" && len(a.artifacts[version]) > 0
}

// ComputeChecksum derives a deterministic checksum for a firmware build.
func ComputeChecksum(version string, size int64) string {
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(version+"/"+fmt.Sprint(size))))
}

// ComputeSignature derives a deterministic signature for a firmware build.
func ComputeSignature(version string, checksum string) string {
	return strings.ToUpper(version) + "-" + checksum
}

// SyncFrom copies artifacts into the version manager records.
func (a *ArtifactStore) SyncFrom(manager *Manager) {
	for _, version := range manager.Versions() {
		firmware, ok := manager.Firmware(version)
		if !ok {
			continue
		}
		if stored := a.Checksum(version); stored != "" {
			firmware.Checksum = stored
		}
		if stored := a.Signature(version); stored != "" {
			firmware.Signature = stored
		}
		if stored := a.Size(version); stored > 0 {
			firmware.Size = stored
		}
		if stored := a.Artifacts(version); len(stored) > 0 {
			firmware.Artifacts = stored
		}
	}
}

// Describe renders the artifact state of one version.
func (a *ArtifactStore) Describe(version string) string {
	names := a.Artifacts(version)
	sort.Strings(names)
	return fmt.Sprintf("version=%s checksum=%s signature=%s size=%d artifacts=%v",
		version, a.Checksum(version), a.Signature(version), a.Size(version), names)
}
