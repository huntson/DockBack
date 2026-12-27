package api

import (
	"context"
	"dockback/internal/backup"
	"testing"
)

func TestRecoveryOverview(t *testing.T) {
	s := drillTestServer(t)
	for i, id := range []string{"old", "new"} {
		drillRow(t, s.store, id, "app", backup.Manifest{SelectionBytes: 100, SkippedMounts: []backup.SkippedMount{{Reason: "excluded by mount review"}, {CoveredBy: "other"}, {Reason: "unknown"}}}, int64(i+1))
		b, err := s.store.GetBackup(id)
		if err != nil {
			t.Fatal(err)
		}
		b.Verified = "verified"
		b.SizeBytes = 40
		b.LocationsJSON = `[{"kind":"local"},{"kind":"dest"},{"kind":"dest","status":"deferred"}]`
		if err = s.store.UpdateBackup(b); err != nil {
			t.Fatal(err)
		}
		if err = s.store.UpsertDrill(id, i == 1, "test", int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	v, err := s.recoverySummary(context.Background())
	if err != nil || v.Selected != 100 || v.Local != 80 || v.External != 80 || v.Targets != 1 || v.Drilled != 1 || v.Excluded != 1 || len(v.Issues) != 1 || v.Issues[0].Route != "mounts" {
		t.Fatalf("%+v %v", v, err)
	}
}
