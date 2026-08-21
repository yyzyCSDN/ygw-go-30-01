package confirm

import (
	"testing"
	"time"

	"example.com/firmware/internal/audit"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/version"
)

func TestAuditAfterStateCommit(t *testing.T) {
	reg := registry.New()
	versions := version.New()
	journal := audit.New()
	firmware := &model.Firmware{Version: "v1.2.0", Size: 1, Checksum: "good", Signature: "s", Artifacts: []string{"a"}}
	if err := versions.Register(firmware); err != nil {
		t.Fatal(err)
	}
	device := &model.Device{ID: "a1", Group: "alpha", State: model.DeviceDownloading, CurrentVersion: "v1.0.0", TargetVersion: "v1.2.0"}
	reg.Register(device)
	c := New(reg, versions, journal, func() time.Time { return time.Unix(1000, 0) })
	if err := c.Confirm("a1", "wrong"); err == nil {
		t.Fatal("confirm with a wrong checksum must fail")
	}
	if got := journal.CountResult("succeeded"); got != 0 {
		t.Fatalf("audit must not record success before the state commit, got %d", got)
	}
}
