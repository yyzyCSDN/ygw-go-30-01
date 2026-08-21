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

func TestWaveSizeUsesFleetBasis(t *testing.T) {
	reg := newFleet(10)
	versions := version.New()
	checkpoints := checkpoint.New(50)
	torch := publishTarget(reg, versions, checkpoints)
	plan, err := torch.Start("v1.2.0", 20)
	if err != nil {
		t.Fatal(err)
	}
	first, err := torch.Advance(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.DeviceIDs) != 2 {
		t.Fatalf("first wave must be 20 percent of the fleet, got %d", len(first.DeviceIDs))
	}
	first.Succeeded = 1
	first.Failed = 1
	second, err := torch.Advance(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.DeviceIDs) != 2 {
		t.Fatalf("wave size must stay a percentage of the whole fleet, got %d", len(second.DeviceIDs))
	}
}
