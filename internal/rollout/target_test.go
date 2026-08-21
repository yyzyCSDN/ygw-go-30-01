package rollout

import (
	"testing"
	"time"

	"example.com/firmware/internal/checkpoint"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/version"
)

func newFleet(count int) *registry.Registry {
	reg := registry.New()
	for i := 0; i < count; i++ {
		id := string(rune('a' + i))
		reg.Register(&model.Device{ID: id, Group: "alpha", State: model.DeviceIdle, CurrentVersion: "v1.0.0", LastHeartbeat: time.Unix(100, 0)})
	}
	return reg
}

func publishTarget(reg *registry.Registry, versions *version.Manager, checkpoints *checkpoint.Store) *Orchestrator {
	firmware := &model.Firmware{Version: "v1.2.0", Size: 2048, Checksum: "abc", Signature: "sig", Artifacts: []string{"a.bin"}}
	_ = versions.Register(firmware)
	_ = versions.Stage("v1.2.0")
	_ = versions.Publish("v1.2.0")
	return New(reg, versions, checkpoints, func() time.Time { return time.Unix(1000, 0) })
}

func TestResumeSkipsAssigned(t *testing.T) {
	reg := newFleet(4)
	versions := version.New()
	checkpoints := checkpoint.New(50)
	torch := publishTarget(reg, versions, checkpoints)
	plan, err := torch.Start("v1.2.0", 50)
	if err != nil {
		t.Fatal(err)
	}
	first, err := torch.Advance(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := torch.Pause(plan.ID); err != nil {
		t.Fatal(err)
	}
	if err := torch.Resume(plan.ID); err != nil {
		t.Fatal(err)
	}
	second, err := torch.Advance(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	assigned := map[string]bool{}
	for _, id := range first.DeviceIDs {
		assigned[id] = true
	}
	for _, id := range second.DeviceIDs {
		if assigned[id] {
			t.Fatalf("resume must not replay devices from the previous wave: %s", id)
		}
	}
}
