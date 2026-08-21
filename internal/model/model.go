// Package model defines the firmware OTA domain types shared by every
// component.
package model

import (
	"fmt"
	"time"
)

// DeviceState is the lifecycle state of one device during an upgrade.
type DeviceState string

const (
	DeviceIdle        DeviceState = "idle"
	DeviceDownloading DeviceState = "downloading"
	DeviceInstalling  DeviceState = "installing"
	DeviceVerifying   DeviceState = "verifying"
	DeviceSucceeded   DeviceState = "succeeded"
	DeviceFailed      DeviceState = "failed"
	DeviceRolledBack  DeviceState = "rolled_back"
)

// FirmwareState is the lifecycle state of one firmware version.
type FirmwareState string

const (
	FirmwareDraft     FirmwareState = "draft"
	FirmwareStaged    FirmwareState = "staged"
	FirmwareRolling   FirmwareState = "rolling"
	FirmwareCompleted FirmwareState = "completed"
	FirmwarePaused    FirmwareState = "paused"
	FirmwareFailed    FirmwareState = "failed"
)

// RolloutState is the lifecycle state of one grayscale rollout.
type RolloutState string

const (
	RolloutActive   RolloutState = "active"
	RolloutPaused   RolloutState = "paused"
	RolloutComplete RolloutState = "complete"
)

// Device is one fleet member receiving firmware.
type Device struct {
	ID              string
	Group           string
	State           DeviceState
	CurrentVersion  string
	TargetVersion   string
	PreviousVersion string
	LastHeartbeat   time.Time
	LastConfirmed   time.Time
	UpdatedAt       time.Time
}

// Firmware is one published version with its integrity artifacts.
type Firmware struct {
	Version   string
	State     FirmwareState
	Checksum  string
	Signature string
	Size      int64
	Artifacts []string
	CreatedAt time.Time
}

// Batch is one slice of devices inside a rollout.
type Batch struct {
	Index     int
	Target    string
	DeviceIDs []string
	Cursor    int
	Base      int
	Succeeded int
	Failed    int
	Assigned  int
}

// Rollout is the grayscale plan of one target version.
type Rollout struct {
	ID            string
	TargetVersion string
	Percent       int
	State         RolloutState
	Batches       []*Batch
	TotalEligible int
	StartedAt     time.Time
}

// UpgradeRecord is one auditable upgrade attempt.
type UpgradeRecord struct {
	DeviceID string
	From     string
	To       string
	Result   string
	At       time.Time
}

// Task is one device delivery job created by the dispatcher.
type Task struct {
	DeviceID string
	Target   string
	State    string
	Assigned bool
}

// Terminal reports whether a device reached a final state.
func (d *Device) Terminal() bool {
	return d.State == DeviceSucceeded || d.State == DeviceFailed || d.State == DeviceRolledBack
}

// EligibleFor reports whether a device may be selected for the target version.
func (d *Device) EligibleFor(target string) bool {
	if d.Terminal() {
		return false
	}
	if d.CurrentVersion == target {
		return false
	}
	return d.State != DeviceInstalling && d.State != DeviceVerifying
}

// Summary renders a compact device summary for reports and the demo log.
func (d *Device) Summary() string {
	return fmt.Sprintf("device=%s group=%s state=%s current=%s target=%s",
		d.ID, d.Group, d.State, d.CurrentVersion, d.TargetVersion)
}

// BatchSize returns how many devices the batch holds.
func (b *Batch) BatchSize() int {
	return len(b.DeviceIDs)
}

// Progress returns how many devices of the batch were already assigned.
func (b *Batch) Progress() int {
	if b.Cursor > len(b.DeviceIDs) {
		return len(b.DeviceIDs)
	}
	return b.Cursor
}

// Pending returns the devices of the batch that were not assigned yet.
func (b *Batch) Pending() []string {
	if b.Cursor >= len(b.DeviceIDs) {
		return nil
	}
	return append([]string(nil), b.DeviceIDs[b.Cursor:]...)
}
