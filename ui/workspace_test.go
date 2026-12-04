package ui

import (
	"testing"

	"promptbox/core"
)

func detailWorkspace() *Workspace {
	w := &Workspace{
		detail: &core.Prompt{
			ID:    7,
			Title: "Decline a meeting",
			Text:  "Dear {{person}}, about {{urgent}} {{tone}}.",
			Variables: []core.Variable{
				{ID: 21, Name: "person", Kind: core.VariableText},
				{ID: 22, Name: "urgent", Kind: core.VariableBoolean},
				{ID: 23, Name: "tone", Kind: core.VariableChoice,
					Options: []string{"warm", "brief"}, Default: "warm"},
			},
		},
		variablesOpen: true,
	}
	w.fills.reset()
	return w
}

// Tab walks the panel's reading order: the text, the variables heading, each
// variable's setting, each fill field, then Copy.
func TestTabOrderIsTheDetailPanelsReadingOrder(t *testing.T) {
	w := detailWorkspace()
	stops := w.detailStops()
	if len(stops) != 13 {
		t.Fatalf("%d stops, want 13", len(stops))
	}
	if stops[0].tag != &w.text {
		t.Error("the text is not the first stop")
	}
	if stops[1].tag != w.clicks.at("toggle-variables") {
		t.Error("the variables heading does not follow the text")
	}
	wantEdits := []EditKey{
		{Kind: EditVariableDefault, ID: 21},
		{Kind: EditVariableOptions, ID: 23},
	}
	gotEdits := []EditKey{}
	for _, stop := range stops {
		if stop.edit.active() {
			gotEdits = append(gotEdits, stop.edit)
		}
	}
	if len(gotEdits) != len(wantEdits) {
		t.Fatalf("inline stops %+v", gotEdits)
	}
	for i := range wantEdits {
		if gotEdits[i] != wantEdits[i] {
			t.Errorf("stop %d is %+v, want %+v", i, gotEdits[i], wantEdits[i])
		}
	}
	if stops[9].tag != w.fills.editor("person") {
		t.Error("the text fill field does not follow the variable settings")
	}
	if stops[10].tag != w.clicks.at("fill-%d", 22) {
		t.Error("the boolean fill field is out of order")
	}
	if stops[11].tag != w.clicks.at("select-fill-%d", 23) {
		t.Error("the choice fill field is out of order")
	}
	if stops[12].tag != w.clicks.at("copy") {
		t.Error("Copy is not the last stop")
	}
}

func TestAClosedVariablesSectionLeavesTheTabOrder(t *testing.T) {
	w := detailWorkspace()
	w.variablesOpen = false
	stops := w.detailStops()
	if len(stops) != 6 {
		t.Fatalf("%d stops, want 6", len(stops))
	}
	for _, stop := range stops {
		if stop.edit.active() {
			t.Errorf("a closed section keeps the inline stop %+v", stop.edit)
		}
	}
	if stops[5].tag != w.clicks.at("copy") {
		t.Error("Copy is not the last stop")
	}
}

func TestCopyReasonNamesTheNextAction(t *testing.T) {
	cases := []struct {
		resolution core.Resolution
		want       string
	}{
		{core.Resolution{EmptyText: true}, "Add prompt text"},
		{core.Resolution{Missing: []string{"tone"}}, "Fill 1 field"},
		{core.Resolution{Missing: []string{"tone", "topic"}}, "Fill 2 fields"},
	}
	for _, c := range cases {
		if got := copyReason(c.resolution); got != c.want {
			t.Errorf("reason %q, want %q", got, c.want)
		}
	}
}

func TestSnippetKeepsTheMatchInView(t *testing.T) {
	text := "Write a short email declining the planning call. Three sentences at most, no excuses whatsoever, and no preamble either."
	got := snippet(text, "planning")
	if len(got) > 90 {
		t.Errorf("snippet is %d characters: %q", len(got), got)
	}
	if !containsText(got, "planning") {
		t.Errorf("snippet lost the match: %q", got)
	}
	if !containsText(got, "…") {
		t.Errorf("snippet does not mark what it cut: %q", got)
	}
	if short := snippet("a plan", "plan"); short != "a plan" {
		t.Errorf("a short text was cut: %q", short)
	}
}

func containsText(text, part string) bool {
	for i := 0; i+len(part) <= len(text); i++ {
		if text[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
