package api

import (
	"context"
	"dockback/internal/backup"
	"dockback/internal/store"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
)

type recoveryIssue struct {
	Node   string `json:"node"`
	Target string `json:"target"`
	ID     string `json:"id"`
	Action string `json:"action"`
	Route  string `json:"route"`
}
type recoveryOverview struct {
	Selected  int64           `json:"selected"`
	Unknown   int             `json:"unknown"`
	Local     int64           `json:"local"`
	External  int64           `json:"external"`
	Targets   int             `json:"targets"`
	Excluded  int             `json:"excluded"`
	Drilled   int             `json:"drilled"`
	DrillDays int             `json:"drill_days"`
	Issues    []recoveryIssue `json:"issues"`
}

func (s *Server) recoverySummary(ctx context.Context) (recoveryOverview, error) {
	out := recoveryOverview{Issues: []recoveryIssue{}, DrillDays: s.drillIntervalDays()}
	type target struct{ node, name string }
	seen, success := map[target]bool{}, map[target]bool{}
	latestDrill := map[target]*store.Drill{}
	err := s.store.WalkRecoveryHistory(ctx, func(b *store.Backup, d *store.Drill) {
		k := target{b.NodeID, b.TargetName}
		issue := func(action, route string) {
			out.Issues = append(out.Issues, recoveryIssue{b.NodeID, b.TargetName, b.ID, action, route})
		}
		if !seen[k] && b.Status == "failed" {
			issue("Latest backup failed. Review its log and retry.", "backup")
		}
		seen[k] = true
		if b.Status != "success" {
			return
		}
		if d.RanAt > 0 && (latestDrill[k] == nil || latestDrill[k].RanAt < d.RanAt) {
			latestDrill[k] = d
		}
		latest := !success[k]
		var locs []backup.Location
		if b.LocationsJSON == "" || b.LocationsJSON == "[]" {
			locs = []backup.Location{{Kind: "local"}}
		} else if json.Unmarshal([]byte(b.LocationsJSON), &locs) != nil || len(locs) == 0 {
			if latest {
				issue("Check unreadable copy metadata.", "backup")
			}
		}
		for _, l := range locs {
			if l.Status == "" || l.Status == backup.LocationIncomplete {
				if l.Kind == "local" {
					out.Local += b.SizeBytes
				} else if l.Kind == "dest" {
					out.External += b.SizeBytes
				}
			}
			if latest && l.Status != "deferred" && (l.Status != "" || l.VerifyOK != nil && !*l.VerifyOK) {
				issue("Check "+l.Name+" and verify or repair this copy.", "backup")
			}
		}
		if !latest {
			return
		}
		success[k] = true
		out.Targets++
		if b.Verified != "verified" {
			issue("Verify the newest backup before relying on it.", "backup")
		}
		var m struct {
			SelectionBytes int64                 `json:"selection_bytes"`
			Skipped        []backup.SkippedMount `json:"skipped_mounts"`
			Findings       []backup.Finding      `json:"findings"`
			Original       bool                  `json:"has_original_compose"`
			WorkingDir     string                `json:"stack_working_dir"`
		}
		if json.Unmarshal([]byte(b.ManifestJSON), &m) != nil {
			out.Unknown++
			issue("Review missing or unreadable manifest.", "backup")
			return
		}
		if m.SelectionBytes > 0 {
			out.Selected += m.SelectionBytes
		} else {
			out.Unknown++
		}
		gap := false
		for _, sk := range m.Skipped {
			if sk.CoveredBy != "" {
				continue
			}
			if sk.Intentional() {
				out.Excluded++
			} else {
				gap = true
			}
		}
		if gap {
			issue("Review mounts omitted without an explicit exclusion.", "mounts")
		}
		if !m.Original && b.Stack != "" && strings.HasPrefix(m.WorkingDir, "/data/compose/") {
			issue("Check Portainer access or export reconstructed Compose.", "backup")
		}
		other := false
		for _, f := range m.Findings {
			if f.Severity == backup.FindingInfo {
				continue
			}
			if f.Code == "stateful-volume-undetected-engine" {
				issue("Check database consistency and snapshot support.", "backup")
			} else {
				other = true
			}
		}
		if other {
			issue("Review source findings in the backup details.", "backup")
		}
	})
	for k, d := range latestDrill {
		if d.OK {
			out.Drilled++
		} else {
			out.Issues = append(out.Issues, recoveryIssue{k.node, k.name, d.BackupID, "Latest isolated restore drill failed. Review the result.", "backup"})
		}
	}
	sort.SliceStable(out.Issues, func(i, j int) bool {
		a, b := out.Issues[i], out.Issues[j]
		if a.Node != b.Node {
			return a.Node < b.Node
		}
		return a.Target < b.Target
	})
	return out, err
}
func (s *Server) handleRecoveryOverview(w http.ResponseWriter, r *http.Request) {
	v, err := s.recoverySummary(r.Context())
	if err != nil {
		errJSON(w, 500, "Could not read backup history")
		return
	}
	writeJSON(w, 200, v)
}
