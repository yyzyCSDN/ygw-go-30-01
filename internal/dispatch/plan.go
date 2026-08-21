package dispatch

import (
	"fmt"
	"sort"
	"strings"

	"example.com/firmware/internal/registry"
)

// Plan is one dispatch wave plan grouped by fleet group.
type Plan struct {
	Groups map[string][]string
	Total  int
}

// BuildPlan groups device ids by their registry group.
func BuildPlan(reg *registry.Registry, deviceIDs []string) Plan {
	groups := make(map[string][]string)
	for _, id := range deviceIDs {
		device, ok := reg.Device(id)
		if !ok {
			continue
		}
		groups[device.Group] = append(groups[device.Group], id)
	}
	for group := range groups {
		sort.Strings(groups[group])
	}
	total := 0
	for _, ids := range groups {
		total += len(ids)
	}
	return Plan{Groups: groups, Total: total}
}

// Render formats the dispatch plan as text.
func (p Plan) Render() string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("dispatch total=%d\n", p.Total))
	groups := make([]string, 0, len(p.Groups))
	for group := range p.Groups {
		groups = append(groups, group)
	}
	sort.Strings(groups)
	for _, group := range groups {
		builder.WriteString(fmt.Sprintf("  %s=%v\n", group, p.Groups[group]))
	}
	return builder.String()
}

// MissingGroups reports the groups that have no device in the plan.
func (p Plan) MissingGroups(reg *registry.Registry) []string {
	missing := make([]string, 0)
	for _, group := range reg.GroupNames() {
		if len(p.Groups[group]) == 0 {
			missing = append(missing, group)
		}
	}
	return missing
}
