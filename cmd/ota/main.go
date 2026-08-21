// Command ota starts a demo firmware OTA control plane and exercises the whole
// path: version publish, grayscale rollout, dispatch, heartbeat, confirmation,
// rollback and audit.
package main

import (
	"fmt"
	"time"

	"example.com/firmware/internal/audit"
	"example.com/firmware/internal/checkpoint"
	"example.com/firmware/internal/confirm"
	"example.com/firmware/internal/dispatch"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/report"
	"example.com/firmware/internal/rollback"
	"example.com/firmware/internal/rollout"
	"example.com/firmware/internal/version"
)

var now = time.Date(2026, 8, 21, 12, 0, 0, 0, time.UTC)

func tick() time.Time {
	now = now.Add(time.Minute)
	return now
}

func main() {
	reg := registry.New()
	versions := version.New()
	artifacts := version.NewArtifacts()
	rolloutCheckpoints := checkpoint.New(50)
	dispatchCheckpoints := checkpoint.New(50)
	journal := audit.New()
	rollouts := rollout.New(reg, versions, rolloutCheckpoints, tick)
	confirmer := confirm.New(reg, versions, journal, tick)
	reverter := rollback.New(reg, journal, tick)

	// 1. Fleet registration: three groups with mixed current versions.
	for _, id := range []string{"a1", "a2", "a3", "a4", "b1", "b2", "b3", "c1", "c2", "c3", "c4", "c5"} {
		group := "alpha"
		switch id[0] {
		case 'b':
			group = "beta"
		case 'c':
			group = "gamma"
		}
		reg.Register(&model.Device{
			ID: id, Group: group, State: model.DeviceIdle, CurrentVersion: "v1.0.0",
			LastHeartbeat: tick(),
		})
	}
	fmt.Println(report.GroupCounts(reg))

	// 2. Version publish: register draft, persist artifacts, stage, publish.
	firmware := &model.Firmware{Version: "v1.2.0", Size: 2048}
	if err := versions.Register(firmware); err != nil {
		panic(err)
	}
	firmware.Checksum = version.ComputeChecksum("v1.2.0", 2048)
	firmware.Signature = version.ComputeSignature("v1.2.0", firmware.Checksum)
	firmware.Artifacts = []string{"firmware.bin", "manifest.json"}
	artifacts.Persist(firmware)
	artifacts.SyncFrom(versions)
	if err := versions.Stage("v1.2.0"); err != nil {
		panic(err)
	}
	if err := versions.Publish("v1.2.0"); err != nil {
		panic(err)
	}
	fmt.Println(report.VersionReport(versions))
	fmt.Println("artifact:", artifacts.Describe("v1.2.0"))

	// 3. Grayscale rollout with 25% waves.
	rolloutPlan, err := rollouts.Start("v1.2.0", 25)
	if err != nil {
		panic(err)
	}
	fmt.Println("started:", rolloutPlan.RolloutSummary())
	dispatcher := dispatch.New(reg, versions, dispatchCheckpoints)
	for wave := 0; wave < 4; wave++ {
		batch, err := rollouts.Advance(rolloutPlan.ID)
		if err != nil {
			fmt.Println("advance stopped:", err)
			break
		}
		dispatched, err := dispatcher.Generate(batch.DeviceIDs, "v1.2.0")
		if err != nil {
			panic(err)
		}
		fmt.Printf("wave %d dispatched=%v\n", batch.Index, dispatched)
		for _, id := range dispatched {
			if err := confirmer.Heartbeat(id); err != nil {
				panic(err)
			}
			checksum := version.ComputeChecksum("v1.2.0", 2048)
			if id == "a1" {
				checksum = "corrupt"
			}
			if err := confirmer.Confirm(id, checksum); err != nil {
				fmt.Printf("device %s confirm rejected: %v\n", id, err)
				if rbErr := reverter.Rollback(id); rbErr != nil {
					panic(rbErr)
				}
			}
		}
	}
	fmt.Println("rollout:", report.RolloutReport(rollouts, rolloutPlan.ID))
	fmt.Println("batch0:", report.BatchReport(rollouts, rolloutPlan.ID, 0))

	// 4. Pause / resume demonstration.
	if err := rollouts.Pause(rolloutPlan.ID); err != nil {
		panic(err)
	}
	if err := rollouts.Resume(rolloutPlan.ID); err != nil {
		panic(err)
	}
	fmt.Println("cursor after resume:", rollouts.Cursor(rolloutPlan.ID))

	// 5. Manual upgrade guard: a device moved to a newer version must not be
	// rolled back automatically.
	device, _ := reg.Device("b1")
	device.CurrentVersion = "v1.3.0"
	device.PreviousVersion = "v1.2.0"
	device.State = model.DeviceFailed
	device.TargetVersion = "v1.2.0"
	reg.Update(device)
	if err := reverter.Rollback("b1"); err != nil {
		panic(err)
	}
	device, _ = reg.Device("b1")
	fmt.Printf("b1 after guard rollback: current=%s state=%s\n", device.CurrentVersion, device.State)

	// 6. Checkpoint restore and task book.
	book := dispatch.NewTaskBook()
	book.RestoreFrom(dispatchCheckpoints.Latest())
	fmt.Println("task book:", book.Describe())
	if _, ok := dispatcher.Task("a2"); ok {
		fmt.Println("a2 task assigned:", dispatcher.Assigned("a2"))
	}
	fmt.Println("dispatcher tasks:", dispatcher.Count())
	dispatchCheckpoints.MarkAssigned("x9")
	dispatchCheckpoints.MarkRecorded("x9")
	fmt.Println("checkpoint assigned x9:", dispatchCheckpoints.Assigned("x9"), "recorded:", dispatchCheckpoints.Recorded("x9"))

	// 7. Audit and heartbeat reporting.
	fmt.Println("audit results:", journal.Results(), "count:", journal.Count())
	fmt.Println(report.HeartbeatReport(confirmer, reg, 5*time.Minute))
	fmt.Println(report.StateSummary(reg))
	fmt.Println(report.Table(reg))
	fmt.Println(report.VersionTable(versions))
	fmt.Println(report.RegistryReport(reg))

	// 8. Operator utilities: history, waves, watchdog, guard, summary, queue.
	history := registry.NewHistory()
	history.Capture(reg, "demo", tick().Format(time.RFC3339))
	fmt.Println("history events:", history.Count(), "versions:", history.VersionsTouched())
	fmt.Println("history a2:", history.Describe("a2"))
	fmt.Println("history reasons:", history.ReasonCount("demo"), "at v1.2.0:", history.AtVersion("v1.2.0"))

	plan := rollouts.Plan(rolloutPlan)
	fmt.Printf("wave plan remaining=%d projected=%v total=%d\n", plan.Remaining, plan.Projected, plan.TotalDevices)
	fmt.Printf("percent projection after 2 waves: %.1f%%\n", rollout.PercentProjection(rolloutPlan.TotalEligible, rolloutPlan.Percent, 2))
	fmt.Println("remaining for:", rollouts.RemainingFor(rolloutPlan))
	fmt.Println("batch cursor state:", rollout.BatchCursorState(rolloutPlan))

	watchdog := confirm.DefaultWatchdog()
	fmt.Printf("watchdog timeout=%v grace=%v due=%t expired=%t\n",
		watchdog.Timeout, watchdog.Grace,
		watchdog.Due(now.Add(-time.Hour), now), watchdog.Expired(now.Add(-time.Hour), now))
	fmt.Println("sweep:", confirmer.Sweep(5*time.Minute))
	fmt.Println("sweep in-flight:", confirmer.SweepInFlight(5*time.Minute))

	guard := version.NewPublishGuard(artifacts)
	fmt.Println("guard v1.2.0 ready:", guard.Ready("v1.2.0"), "missing:", guard.Missing("v1.2.0"))
	fmt.Println("guard blocked staged:", guard.CheckAll(versions))
	fmt.Println("guard summary:", guard.ArtifactSummary(versions))

	summary := audit.Summarize(journal)
	fmt.Println(report.AuditReport(summary))
	fmt.Printf("success rate: %.2f\n", summary.SuccessRate())

	queue := rollback.NewQueue()
	queue.Enqueue(deviceFor(reg, "a1"))
	queue.Enqueue(deviceFor(reg, "b1"))
	queue.MarkDone("b1")
	fmt.Println(report.RollbackQueueReport(queue))
	fmt.Println("queue attempts a1:", queue.Attempts("a1"), "size:", queue.Size())

	dispatchPlan := dispatch.BuildPlan(reg, model.SortedDeviceIDs(reg.AllDevices()))
	fmt.Println(dispatchPlan.Render())
	fmt.Println(report.PlanReport(dispatchPlan.Groups, dispatchPlan.Total))
	fmt.Println("missing groups:", dispatchPlan.MissingGroups(reg))
	fmt.Println("batch labels:", model.BatchLabels(rolloutPlan))
	fmt.Println("batch 0 pending:", rollouts.MustBatch(rolloutPlan.ID, 0).Pending())
	if snapshot, ok := reg.Device("a2"); ok {
		view := snapshot.Snapshot()
		fmt.Printf("a2 snapshot: state=%s current=%s target=%s\n", view.State, view.CurrentVersion, view.TargetVersion)
	}
	fmt.Println("a1 eligible for v1.2.0:", deviceFor(reg, "a1").EligibleFor("v1.2.0"))
	fmt.Println("a2 terminal:", deviceFor(reg, "a2").Terminal())
	fmt.Println("rollout detail:", report.RolloutDetail(rollouts, rolloutPlan.ID))
	fmt.Println("history report:", report.HistoryReport(history, "a2"))

	// 9. Control-plane operations: table, guard, policy, checkpoint restore.
	fmt.Println("audit succeeded records:", journal.CountResult("succeeded"))
	view := reg.Snapshot()
	byID := view.ByID()
	fmt.Printf("snapshot byID a1 group=%s bucket=%d\n", byID["a1"].Group, registry.HashBucket("a1", 4))
	fmt.Println("snapshot group of a1:", view.GroupOf("a1"))
	fmt.Println("history events sorted:", len(history.Events()))

	table := confirm.NewHeartbeatTable()
	table.Merge(reg.AllDevices())
	table.Observe("a2", tick())
	fmt.Println("heartbeat table size:", table.Size(), "a2 last:", table.Last("a2"))
	fmt.Println("stale devices:", table.Stale(now.Add(-time.Minute)))

	fmt.Println("dispatch tasks:", len(dispatcher.Tasks()))
	fmt.Println("rollouts registered:", len(rollouts.Rollouts()))

	policy := rollback.DefaultPolicy()
	fmt.Printf("rollback policy allowed(2)=%t guard=%t outcome=%s\n",
		policy.Allowed(2), policy.GuardEnabled(), policy.Outcome(true, "manual_upgrade"))
	reverter.Lock("c1")
	fmt.Println("c1 locked:", reverter.Locked("c1"))
	reverter.Unlock("c1")
	fmt.Println("c1 locked after unlock:", reverter.Locked("c1"))

	fmt.Println("guard validate:", guard.Validate("v1.2.0"))
	if active, ok := versions.Active(); ok {
		fmt.Println("active version:", active.VersionSummary())
	}
	fmt.Println("version states:", versions.States())
	if err := versions.Complete("v1.2.0"); err == nil {
		fmt.Println("version completed:", versions.States()["v1.2.0"])
	}

	snap := dispatchCheckpoints.Restore(1)
	fmt.Printf("checkpoint restore: assigned=%d recorded=%d cursor=%d\n",
		len(snap.Assigned), len(snap.Recorded), len(snap.RolloutCursor))

	// 10. Rollout scope and dispatch retry book.
	scope := rollout.NewScope("alpha", "beta")
	scope.Freeze("beta")
	fmt.Println("scope:", scope.Describe(), "alpha allowed:", scope.Allows("alpha"), "beta allowed:", scope.Allows("beta"))
	scope.Thaw("beta")
	fmt.Println("beta allowed after thaw:", scope.Allows("beta"))
	fmt.Println("canary first:", rollout.CanaryFirst(reg.GroupNames(), "alpha"))
	fmt.Println("scope filtered:", scope.Filter(reg.AllDevices()))

	retryBook := dispatch.NewRetryBook()
	retryBook.MarkFailure("c3")
	retryBook.MarkFailure("c3")
	retryBook.MarkSuccess("c3")
	fmt.Println("retry book:", retryBook.Pending(), "attempts c3:", retryBook.Attempts("c3"), "size:", retryBook.Size())
	retryBook.Clear()
	fmt.Println("retry book after clear:", retryBook.Size())

	fmt.Println("demo complete")
}

func deviceFor(reg *registry.Registry, id string) *model.Device {
	device, _ := reg.Device(id)
	return device
}
