package version

import (
	"testing"

	"example.com/firmware/internal/model"
)

func TestPublishRequiresArtifacts(t *testing.T) {
	manager := New()
	if err := manager.Register(&model.Firmware{Version: "v1.2.0", Size: 2048}); err != nil {
		t.Fatal(err)
	}
	if err := manager.Stage("v1.2.0"); err != nil {
		t.Fatal(err)
	}
	if err := manager.Publish("v1.2.0"); err == nil {
		t.Fatal("publish must fail when checksum, signature and artifacts are not persisted")
	}
	firmware, _ := manager.Firmware("v1.2.0")
	if firmware.State != model.FirmwareStaged {
		t.Fatalf("a version without artifacts must stay staged, got %s", firmware.State)
	}
}
