// Package report renders operator views of devices, versions, rollouts and
// batches.
package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"example.com/firmware/internal/confirm"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/rollout"
	"example.com/firmware/internal/version"
)

// RegistryReport renders every device of the fleet.
func RegistryReport(reg *registry.Registry) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("fleet devices=%d groups=%v\n", reg.Count(), reg.GroupNames()))
	for _, device := range reg.AllDevices() {
		builder.WriteString("  " + device.Summary() + "\n")
	}
	return builder.String()
}

// VersionReport renders the lifecycle state of every firmware version.
func VersionReport(manager *version.Manager) string {
	var builder strings.Builder
	for _, name := range manager.Versions() {
		firmware, ok := manager.Firmware(name)
		if ok {
			builder.WriteString("  " + firmware.VersionSummary() + "\n")
		}
	}
	return builder.String()
}

// RolloutReport renders one rollout with all its batches.
func RolloutReport(orchestrator *rollout.Orchestrator, id string) string {
	rollout, ok := orchestrator.Rollout(id)
	if !ok {
		return "unknown rollout " + id
	}
	var builder strings.Builder
	builder.WriteString("  " + rollout.RolloutSummary() + "\n")
	for _, batch := range rollout.Batches {
		builder.WriteString(fmt.Sprintf("    batch[%d] target=%s size=%d cursor=%d succeeded=%d failed=%d\n",
			batch.Index, batch.Target, batch.BatchSize(), batch.Cursor, batch.Succeeded, batch.Failed))
	}
	return builder.String()
}

// BatchReport renders the devices of one batch.
func BatchReport(orchestrator *rollout.Orchestrator, id string, index int) string {
	batch, ok := orchestrator.Batch(id, index)
	if !ok {
		return fmt.Sprintf("no batch %d in rollout %s", index, id)
	}
	return fmt.Sprintf("batch[%d] devices=%v", batch.Index, batch.DeviceIDs)
}

// HeartbeatReport renders the heartbeat health of the fleet.
func HeartbeatReport(confirmer *confirm.Confirmer, reg *registry.Registry, timeout time.Duration) string {
	var builder strings.Builder
	builder.WriteString("heartbeat health:\n")
	for _, device := range reg.AllDevices() {
		healthy := confirmer.Healthy(device.ID, timeout)
		builder.WriteString(fmt.Sprintf("  %s healthy=%t heartbeat=%v\n",
			device.ID, healthy, confirmer.LastHeartbeat(device.ID)))
	}
	return builder.String()
}

// StateSummary aggregates device states into one line.
func StateSummary(reg *registry.Registry) string {
	counts := model.StateCounts(reg.AllDevices())
	states := make([]string, 0, len(counts))
	for state := range counts {
		states = append(states, string(state))
	}
	sort.Strings(states)
	parts := make([]string, 0, len(states))
	for _, state := range states {
		parts = append(parts, fmt.Sprintf("%s=%d", state, counts[model.DeviceState(state)]))
	}
	return strings.Join(parts, " ")
}
