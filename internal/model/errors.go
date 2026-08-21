package model

import "errors"

var (
	ErrUnknownDevice    = errors.New("firmware: unknown device")
	ErrUnknownVersion   = errors.New("firmware: unknown firmware version")
	ErrUnknownRollout   = errors.New("firmware: unknown rollout")
	ErrVersionNotReady  = errors.New("firmware: version is not staged for rollout")
	ErrChecksumMismatch = errors.New("firmware: checksum mismatch")
	ErrRolloutPaused    = errors.New("firmware: rollout is paused")
	ErrNoEligible       = errors.New("firmware: no eligible devices")
)
