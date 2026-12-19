package canvas

import (
	"VIO/internal/model"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Fuzz tests check laws: rules that must hold for every input. See
// docs/testing.md. To search for new failing
// inputs: go test -run '^$' -fuzz FuzzNextLink -fuzztime 30s ./internal/canvas

// Law C1: reading a Link header never panics, and the URL it returns is
// copied from inside that header (never made up).
func FuzzNextLink(f *testing.F) {
	for _, s := range []string{
		"",
		`<https://x/api/v1/courses?page=2>; rel="next", <https://x/api/v1/courses?page=1>; rel="first"`,
		`<https://x/a?page=1>; rel="current",<https://x/a?page=2>; rel="next"`,
		`rel="next"`, `>; rel="next" <`, `<<>>; rel="next"`, `<a,b>; rel="next"`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, header string) {
		next := nextLink(header)
		if next != "" && !strings.Contains(header, "<"+next+">") {
			t.Fatalf("nextLink(%q) = %q, which is not a <url> in the header", header, next)
		}
	})
}

// Law C2: merging keeps Canvas in charge of which courses exist and the
// user in charge of their own fields. The result has exactly Canvas's
// courses, in Canvas's order, and each one keeps the location, meetings and
// notes the user gave the course with the same Canvas ID.
func FuzzMergeCourses(f *testing.F) {
	f.Add([]byte{1, 2, 3}, []byte{3, 1, 4})
	f.Add([]byte{}, []byte{1})
	f.Add([]byte{1, 1}, []byte{1})
	f.Fuzz(func(t *testing.T, existingIDs, freshIDs []byte) {
		var existing, fresh []model.Course
		userLoc := map[int]string{}
		for i, b := range existingIDs {
			id := int(b % 8)
			loc := fmt.Sprintf("room-%d", i)
			existing = append(existing, model.Course{CanvasID: id, Location: loc, Notes: loc})
			userLoc[id] = loc // the last course with an ID is the one kept
		}
		for _, b := range freshIDs {
			id := int(b % 8)
			fresh = append(fresh, model.Course{CanvasID: id, Name: fmt.Sprintf("course %d", id)})
		}

		merged := mergeCourses(existing, fresh)
		if len(merged) != len(fresh) {
			t.Fatalf("merged %d courses, Canvas sent %d", len(merged), len(fresh))
		}
		for i, c := range merged {
			if c.CanvasID != fresh[i].CanvasID || c.Name != fresh[i].Name {
				t.Fatalf("course %d is %+v, want Canvas's %+v", i, c, fresh[i])
			}
			if c.Location != userLoc[c.CanvasID] || c.Notes != userLoc[c.CanvasID] {
				t.Fatalf("course %d (Canvas ID %d) location %q, want the user's %q", i, c.CanvasID, c.Location, userLoc[c.CanvasID])
			}
		}
	})
}

// Law C3: after a successful sync, the user's field entries for
// assignments still present lose their orphan stamp; an entry whose
// assignment is gone is stamped with the sync time, or keeps its earlier
// stamp until 30 days after it, and is then dropped. Nothing else changes,
// no entry is added, and the map passed in is left as it was (US-22).
func FuzzReconcileMeta(f *testing.F) {
	f.Add(int64(1797462000), []byte{0, 1, 0, 1, 0, 5, 2, 0, 29, 3, 0, 30, 4, 0, 31, 5, 1, 200})
	f.Add(int64(1805102400), []byte{7, 0, 255, 6, 1, 1})
	f.Add(int64(0), []byte{})
	f.Fuzz(func(t *testing.T, nowSec int64, raw []byte) {
		now := time.Unix(nowSec%(int64(1)<<33), 0)
		meta := map[string]model.AssignmentMeta{}
		var present []model.Assignment
		// 3 bytes an entry: which ID, whether its assignment is present, and
		// how many days ago it was stamped (0 means not stamped)
		for i := 0; i+3 <= len(raw) && i < 3*40; i += 3 {
			id := fmt.Sprintf("canvas-assignment-%d", raw[i]%8)
			m := model.AssignmentMeta{Priority: model.PriorityHigh, EstimateMinutes: int(raw[i]) + 1}
			if days := int(raw[i+2]); days > 0 {
				v := now.AddDate(0, 0, -days).Add(time.Duration(raw[i]) * time.Minute)
				m.OrphanedAt = &v
			}
			meta[id] = m
			if raw[i+1]%2 == 1 {
				present = append(present, model.Assignment{ID: id})
			}
		}
		before := map[string]model.AssignmentMeta{}
		for k, v := range meta {
			before[k] = v
		}

		got := ReconcileMeta(meta, present, now)
		if !reflect.DeepEqual(meta, before) {
			t.Fatal("ReconcileMeta changed the map passed in")
		}
		isPresent := map[string]bool{}
		for _, a := range present {
			isPresent[a.ID] = true
		}
		for id := range got {
			if _, ok := meta[id]; !ok {
				t.Fatalf("entry %q was added", id)
			}
		}
		for id, m := range meta {
			g, kept := got[id]
			if kept && (g.Priority != m.Priority || g.EstimateMinutes != m.EstimateMinutes) {
				t.Fatalf("entry %q changed: %+v -> %+v", id, m, g)
			}
			switch {
			case isPresent[id]:
				if !kept || g.OrphanedAt != nil {
					t.Fatalf("entry %q for a present assignment: kept %v, stamp %v", id, kept, g.OrphanedAt)
				}
			case m.OrphanedAt == nil:
				if !kept || g.OrphanedAt == nil || !g.OrphanedAt.Equal(now) {
					t.Fatalf("entry %q that just left Canvas: kept %v, stamp %v, want %v", id, kept, g.OrphanedAt, now)
				}
			case now.Before(m.OrphanedAt.AddDate(0, 0, 30)):
				if !kept || g.OrphanedAt == nil || !g.OrphanedAt.Equal(*m.OrphanedAt) {
					t.Fatalf("entry %q stamped %v: kept %v, stamp %v", id, m.OrphanedAt, kept, g.OrphanedAt)
				}
			default:
				if kept {
					t.Fatalf("entry %q stamped %v was kept at %v, 30 days or more later", id, m.OrphanedAt, now)
				}
			}
		}
	})
}
