package report

import (
	"fmt"
	"strings"

	"example.com/firmware/internal/audit"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/rollback"
	"example.com/firmware/internal/rollout"
)

// RolloutDetail renders the full state of one rollout including plans and
// batches.
func RolloutDetail(orchestrator *rollout.Orchestrator, id string) string {
	item, ok := orchestrator.Rollout(id)
	if !ok {
		return "unknown rollout " + id
	}
	plan := orchestrator.Plan(item)
	return fmt.Sprintf("remaining=%d projected=%v total=%d", plan.Remaining, plan.Projected, plan.TotalDevices)
}

// HistoryReport renders the version history of one device.
func HistoryReport(history *registry.History, deviceID string) string {
	return "history " + deviceID + ": " + history.Describe(deviceID)
}

// AuditReport renders the audit summary.
func AuditReport(summary audit.Summary) string {
	return summary.Render()
}

// RollbackQueueReport renders the pending rollback jobs.
func RollbackQueueReport(queue *rollback.Queue) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("rollback queue size=%d\n", queue.Size()))
	for _, job := range queue.Pending() {
		builder.WriteString(fmt.Sprintf("  %s target=%s attempts=%d done=%t\n",
			job.DeviceID, job.Target, job.Attempts, job.Done))
	}
	return builder.String()
}

// PlanReport renders the dispatch plan grouped by fleet group.
func PlanReport(groups map[string][]string, total int) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("plan total=%d\n", total))
	for group, ids := range groups {
		builder.WriteString(fmt.Sprintf("  %s=%v\n", group, ids))
	}
	return builder.String()
}
