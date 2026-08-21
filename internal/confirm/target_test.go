package confirm

import (
	"testing"
	"time"

	"example.com/firmware/internal/audit"
	"example.com/firmware/internal/model"
	"example.com/firmware/internal/registry"
	"example.com/firmware/internal/version"
)

func TestExpiryUsesHeartbeat(t *testing.T) {
	now := time.Unix(10000, 0)
	reg := registry.New()
	device := &model.Device{
		ID: "a1", Group: "alpha", State: model.DeviceDownloading,
		CurrentVersion: "v1.0.0", TargetVersion: "v1.2.0",
		LastHeartbeat: now.Add(-time.Minute), LastConfirmed: now.Add(-2 * time.Hour),
	}
	reg.Register(device)
	c := New(reg, version.New(), audit.New(), func() time.Time { return now })
	expired, err := c.Expired("a1", 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if expired {
		t.Fatal("a device that is still heartbeating must not be treated as expired")
	}
}
