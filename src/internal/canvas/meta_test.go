package canvas

import (
	"VIO/internal/model"
	"reflect"
	"testing"
	"time"
)

func TestReconcileMetaUS22(t *testing.T) {
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	daysAgo := func(n int) *time.Time {
		v := now.AddDate(0, 0, -n)
		return &v
	}
	present := []model.Assignment{
		{ID: "canvas-assignment-1"},
		{ID: "canvas-assignment-2"},
		{ID: "manual-1", Manual: true},
	}
	meta := map[string]model.AssignmentMeta{
		"canvas-assignment-1": {Priority: model.PriorityHigh},                         // still in Canvas
		"canvas-assignment-2": {Started: true, OrphanedAt: daysAgo(3)},                // came back
		"manual-1":            {Note: "mine"},                                         // manual: never orphaned
		"canvas-assignment-3": {EstimateMinutes: 60},                                  // just left Canvas
		"canvas-assignment-4": {Priority: model.PriorityLow, OrphanedAt: daysAgo(29)}, // gone 29 days: kept
		"canvas-assignment-5": {Priority: model.PriorityLow, OrphanedAt: daysAgo(30)}, // gone 30 days: dropped
		"canvas-assignment-6": {Priority: model.PriorityLow, OrphanedAt: daysAgo(31)}, // gone 31 days: dropped
	}
	before := map[string]model.AssignmentMeta{}
	for k, v := range meta {
		before[k] = v
	}

	got := ReconcileMeta(meta, present, now)
	want := map[string]model.AssignmentMeta{
		"canvas-assignment-1": {Priority: model.PriorityHigh},
		"canvas-assignment-2": {Started: true},
		"manual-1":            {Note: "mine"},
		"canvas-assignment-3": {EstimateMinutes: 60, OrphanedAt: &now},
		"canvas-assignment-4": {Priority: model.PriorityLow, OrphanedAt: daysAgo(29)},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(got), len(want), got)
	}
	for id, w := range want {
		g, ok := got[id]
		if !ok {
			t.Errorf("%s dropped", id)
			continue
		}
		if g.Priority != w.Priority || g.Started != w.Started || g.EstimateMinutes != w.EstimateMinutes || g.Note != w.Note ||
			(g.OrphanedAt == nil) != (w.OrphanedAt == nil) || (g.OrphanedAt != nil && !g.OrphanedAt.Equal(*w.OrphanedAt)) {
			t.Errorf("%s = %+v, want %+v", id, g, w)
		}
	}
	if !reflect.DeepEqual(meta, before) {
		t.Error("ReconcileMeta changed its input map")
	}
	if got := ReconcileMeta(nil, present, now); got != nil {
		t.Errorf("ReconcileMeta(nil) = %+v, want nil", got)
	}
}
