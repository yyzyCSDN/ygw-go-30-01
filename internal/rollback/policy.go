package rollback

// Policy decides which devices may be rolled back and how.
type Policy struct {
	AllowManualUpgradeGuard bool
	MaxAttempts             int
}

// DefaultPolicy allows automatic rollback and three retry attempts.
func DefaultPolicy() Policy {
	return Policy{AllowManualUpgradeGuard: true, MaxAttempts: 3}
}

// Allowed reports whether rollback may run for the given attempt count.
func (p Policy) Allowed(attempts int) bool {
	return p.MaxAttempts <= 0 || attempts <= p.MaxAttempts
}

// GuardEnabled reports whether the manual-upgrade guard is active.
func (p Policy) GuardEnabled() bool {
	return p.AllowManualUpgradeGuard
}

// Outcome classifies a rollback decision.
func (p Policy) Outcome(skipped bool, reason string) string {
	if skipped {
		return "skipped:" + reason
	}
	return "rolled_back"
}
