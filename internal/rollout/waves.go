package rollout

import (
	"fmt"
	"math"

	"example.com/firmware/internal/model"
)

// WavePlan describes how many waves a rollout still needs and the projected
// device count of each one.
type WavePlan struct {
	Remaining    int
	Projected    []int
	TotalDevices int
}

// Plan computes the projected waves of one rollout from the fleet basis.
func (o *Orchestrator) Plan(rollout *model.Rollout) WavePlan {
	wave := o.waveSize(rollout)
	if wave <= 0 {
		wave = 1
	}
	assigned := o.assignedSet(rollout)
	remaining := 0
	for _, device := range o.registry.Snapshot().EligibleDevices(rollout.TargetVersion) {
		if !assigned[device.ID] {
			remaining++
		}
	}
	projected := make([]int, 0)
	left := remaining
	for left > 0 {
		count := wave
		if count > left {
			count = left
		}
		projected = append(projected, count)
		left -= count
	}
	return WavePlan{
		Remaining:    remaining,
		Projected:    projected,
		TotalDevices: rollout.TotalEligible,
	}
}

// PercentProjection returns the fraction of the fleet that would be covered
// after the given number of waves.
func PercentProjection(total, percent, waves int) float64 {
	if total <= 0 || percent <= 0 {
		return 0
	}
	covered := 0
	for i := 0; i < waves; i++ {
		wave := int(math.Ceil(float64(total) * float64(percent) / 100.0))
		if wave < 1 {
			wave = 1
		}
		covered += wave
	}
	if covered > total {
		covered = total
	}
	return float64(covered) / float64(total) * 100.0
}

// RemainingFor returns how many eligible devices are still waiting.
func (o *Orchestrator) RemainingFor(rollout *model.Rollout) int {
	assigned := o.assignedSet(rollout)
	count := 0
	for _, device := range o.registry.Snapshot().EligibleDevices(rollout.TargetVersion) {
		if !assigned[device.ID] {
			count++
		}
	}
	return count
}

// BatchCursorState renders the cursor state of every batch of one rollout.
func BatchCursorState(rollout *model.Rollout) string {
	result := ""
	for _, batch := range rollout.Batches {
		if result != "" {
			result += " "
		}
		result += fmt.Sprintf("%d/%d", batch.Progress(), batch.BatchSize())
	}
	return result
}
