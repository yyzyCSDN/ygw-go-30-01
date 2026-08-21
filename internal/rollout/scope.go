package rollout

import (
	"sort"

	"example.com/firmware/internal/model"
)

// Scope controls which fleet groups a rollout may touch.
type Scope struct {
	Included []string
	Frozen   []string
}

// NewScope creates a scope with the given included groups.
func NewScope(included ...string) Scope {
	return Scope{Included: append([]string(nil), included...)}
}

// Allows reports whether one group is inside the rollout scope and not frozen.
func (s Scope) Allows(group string) bool {
	for _, frozen := range s.Frozen {
		if frozen == group {
			return false
		}
	}
	if len(s.Included) == 0 {
		return true
	}
	for _, included := range s.Included {
		if included == group {
			return true
		}
	}
	return false
}

// Freeze excludes one group from the scope.
func (s *Scope) Freeze(group string) {
	for _, frozen := range s.Frozen {
		if frozen == group {
			return
		}
	}
	s.Frozen = append(s.Frozen, group)
}

// Thaw re-includes one group in the scope.
func (s *Scope) Thaw(group string) {
	kept := make([]string, 0, len(s.Frozen))
	for _, frozen := range s.Frozen {
		if frozen != group {
			kept = append(kept, frozen)
		}
	}
	s.Frozen = kept
}

// Filter restricts a device list to the allowed groups.
func (s Scope) Filter(devices []*model.Device) []string {
	result := make([]string, 0)
	for _, device := range devices {
		if s.Allows(device.Group) {
			result = append(result, device.ID)
		}
	}
	sort.Strings(result)
	return result
}

// Describe renders the scope for reports.
func (s Scope) Describe() string {
	result := "included="
	for i, group := range s.Included {
		if i > 0 {
			result += ","
		}
		result += group
	}
	result += " frozen="
	for i, group := range s.Frozen {
		if i > 0 {
			result += ","
		}
		result += group
	}
	return result
}

// CanaryFirst orders the included groups so a canary group is released first.
func CanaryFirst(groups []string, canary string) []string {
	result := make([]string, 0, len(groups))
	if canary != "" {
		result = append(result, canary)
	}
	for _, group := range groups {
		if group != canary {
			result = append(result, group)
		}
	}
	return result
}
