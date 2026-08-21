package audit

import (
	"fmt"
	"sort"
	"strings"
)

// Summary aggregates the audit journal by target version and result.
type Summary struct {
	ByVersion map[string]map[string]int
	Total     int
}

// Summarize builds a summary from a journal.
func Summarize(journal *Journal) Summary {
	byVersion := make(map[string]map[string]int)
	total := 0
	for _, record := range journal.Entries() {
		entry := byVersion[record.To]
		if entry == nil {
			entry = make(map[string]int)
			byVersion[record.To] = entry
		}
		entry[record.Result]++
		total++
	}
	return Summary{ByVersion: byVersion, Total: total}
}

// Render formats the summary as text.
func (s Summary) Render() string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("audit total=%d\n", s.Total))
	versions := make([]string, 0, len(s.ByVersion))
	for version := range s.ByVersion {
		versions = append(versions, version)
	}
	sort.Strings(versions)
	for _, version := range versions {
		results := make([]string, 0, len(s.ByVersion[version]))
		for result := range s.ByVersion[version] {
			results = append(results, result)
		}
		sort.Strings(results)
		parts := make([]string, 0, len(results))
		for _, result := range results {
			parts = append(parts, fmt.Sprintf("%s=%d", result, s.ByVersion[version][result]))
		}
		builder.WriteString(fmt.Sprintf("  version=%s %s\n", version, strings.Join(parts, " ")))
	}
	return builder.String()
}

// SuccessRate returns the fraction of succeeded records.
func (s Summary) SuccessRate() float64 {
	if s.Total == 0 {
		return 0
	}
	succeeded := 0
	for _, entry := range s.ByVersion {
		succeeded += entry["succeeded"]
	}
	return float64(succeeded) / float64(s.Total)
}
