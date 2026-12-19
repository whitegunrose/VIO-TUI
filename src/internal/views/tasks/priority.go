package tasks

import (
	"VIO/internal/model"
	"VIO/internal/theme"

	"github.com/rivo/tview"
)

// PriorityBadge is the short mark shown after a task's or assignment's
// title in lists (US-22): !!! high (red), !! medium (yellow), ! low
// (muted). No priority shows nothing.
func PriorityBadge(p string) string {
	switch model.NormalizePriority(p) {
	case model.PriorityHigh:
		return theme.TagRed + theme.TagBold + "!!!" + theme.TagReset
	case model.PriorityMedium:
		return theme.TagYellow + "!!" + theme.TagReset
	case model.PriorityLow:
		return theme.TagMuted + "!" + theme.TagReset
	}
	return ""
}

// PriorityLabels are the form's choices, in the order of model.Priorities.
var PriorityLabels = []string{"None", "Low", "Medium", "High"}

// PriorityText is a priority spelled out for detail pages, with its badge.
func PriorityText(p string) string {
	for i, level := range model.Priorities {
		if level == model.NormalizePriority(p) {
			if badge := PriorityBadge(level); badge != "" {
				return PriorityLabels[i] + "  " + badge
			}
			return theme.TagMuted + PriorityLabels[i] + theme.TagReset
		}
	}
	return theme.TagMuted + "None" + theme.TagReset
}

// priorityOption is the dropdown index for a priority.
func priorityOption(p string) int {
	for i, level := range model.Priorities {
		if level == model.NormalizePriority(p) {
			return i
		}
	}
	return 0
}

// NewPriorityField is the Priority dropdown used by the task form and the
// assignment forms; get returns the chosen level.
func NewPriorityField(p string) (field *tview.DropDown, get func() string) {
	field = tview.NewDropDown().SetLabel("Priority").SetOptions(PriorityLabels, nil).SetCurrentOption(priorityOption(p))
	return field, func() string {
		i, _ := field.GetCurrentOption()
		if i < 0 || i >= len(model.Priorities) {
			return ""
		}
		return model.Priorities[i]
	}
}
