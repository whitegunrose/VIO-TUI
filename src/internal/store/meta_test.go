package store

import (
	"VIO/internal/dates"
	"VIO/internal/model"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestNormalizeAssignmentMetaUS22(t *testing.T) {
	stamp := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	bad := time.Date(-1, 1, 1, 0, 0, 0, 0, time.UTC)
	data := validData()
	data.Tasks[0].Priority = " HIGH "
	data.AssignmentMeta = map[string]model.AssignmentMeta{
		"a1":    {Priority: "Med", Started: true, EstimateMinutes: 90, Note: "ask TA"},
		"gone":  {Priority: "low", OrphanedAt: &stamp},
		"":      {Started: true},
		"empty": {Priority: "urgent", EstimateMinutes: -5, Note: "  "},
		"big":   {EstimateMinutes: 99999999, OrphanedAt: &bad},
	}

	got, changed := normalizeAppData(data)
	if !changed {
		t.Error("normalize reported no change")
	}
	if got.Tasks[0].Priority != model.PriorityHigh {
		t.Errorf("task priority = %q, want high", got.Tasks[0].Priority)
	}
	want := map[string]model.AssignmentMeta{
		"a1":   {Priority: model.PriorityMedium, Started: true, EstimateMinutes: 90, Note: "ask TA"},
		"gone": {Priority: model.PriorityLow, OrphanedAt: &stamp}, // kept: sync drops orphans after 30 days
		"big":  {EstimateMinutes: model.MaxEstimateMinutes},
	}
	if !reflect.DeepEqual(got.AssignmentMeta, want) {
		t.Errorf("AssignmentMeta =\n %+v\nwant\n %+v", got.AssignmentMeta, want)
	}

	// Nothing the user entered: the map goes away
	data = validData()
	data.AssignmentMeta = map[string]model.AssignmentMeta{"a1": {Priority: "nope"}}
	if got, _ := normalizeAppData(data); got.AssignmentMeta != nil {
		t.Errorf("AssignmentMeta = %+v, want nil", got.AssignmentMeta)
	}
}

// The user's assignment fields and task priorities survive a save and load.
func TestAssignmentMetaSurvivesSaveUS22(t *testing.T) {
	path := filepath.Join(t.TempDir(), dataFileName)
	data := validData()
	data.Tasks[0].Priority = model.PriorityLow
	data.AssignmentMeta = map[string]model.AssignmentMeta{
		"a1": {Priority: model.PriorityHigh, Started: true, EstimateMinutes: 45, Note: "start with part 2"},
	}
	if err := saveAppDataTo(path, data); err != nil {
		t.Fatal(err)
	}
	got, err := loadAppDataFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.AssignmentMeta, data.AssignmentMeta) || got.Tasks[0].Priority != model.PriorityLow {
		t.Errorf("after save and load: meta %+v, task priority %q", got.AssignmentMeta, got.Tasks[0].Priority)
	}
}

// The estimate form and the store cap estimates at the same 999 hours.
func TestEstimateCapsMatchUS22(t *testing.T) {
	if model.MaxEstimateMinutes != dates.MaxDurationMinutes {
		t.Fatalf("model.MaxEstimateMinutes = %d, dates.MaxDurationMinutes = %d", model.MaxEstimateMinutes, dates.MaxDurationMinutes)
	}
}
