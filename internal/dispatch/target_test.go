package dispatch

import (
	"testing"

	"example.com/firmware/internal/checkpoint"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/version"
)

func TestCheckpointAfterAssign(t *testing.T) {
	reg := registry.New()
	versions := version.New()
	checkpoints := checkpoint.New(50)
	firmware := &model.Firmware{Version: "v1.2.0", Size: 1, Checksum: "c", Signature: "s", Artifacts: []string{"a"}}
	if err := versions.Register(firmware); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a1", "a2"} {
		reg.Register(&model.Device{ID: id, Group: "alpha", State: model.DeviceIdle, CurrentVersion: "v1.0.0"})
	}
	d := New(reg, versions, checkpoints)
	dispatched, err := d.Generate([]string{"a1", "a2"}, "v1.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(dispatched) != 2 {
		t.Fatalf("expected two dispatched devices, got %v", dispatched)
	}
	snapshot := checkpoints.Latest()
	if !snapshot.Assigned["a1"] || !snapshot.Assigned["a2"] {
		t.Fatal("the checkpoint must record assignments after they are made, so a crash cannot lose them")
	}
}
