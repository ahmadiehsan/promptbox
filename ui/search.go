package ui

import (
	"strings"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"

	"promptbox/core"
)

type searchState struct {
	editor     widget.Editor
	results    []core.SearchResult
	open       bool
	field      widget.Clickable
	wasFocused bool
	rows       clicks
	list       List
}

func (s *searchState) focus(gtx layout.Context) {
	gtx.Execute(key.FocusCmd{Tag: &s.editor})
	s.editor.SetCaret(s.editor.Len(), s.editor.Len())
}

func (s *searchState) end() {
	s.editor.SetText("")
	s.results = nil
	s.open = false
}

func (w *Workspace) runSearch() {
	query := w.search.editor.Text()
	if strings.TrimSpace(query) == "" {
		w.search.results = nil
		w.search.open = false
		return
	}
	results, err := w.store.Search(query)
	if w.fail(err) {
		return
	}
	w.search.results = results
	w.search.open = true
}

// openResult selects the result's category and prompt in the workspace and
// highlights the field that matched. It never starts an edit.
func (w *Workspace) openResult(gtx layout.Context, result core.SearchResult) {
	w.commitEdit()
	w.resetFills()
	w.view = viewWorkspace
	w.categoryID = result.Category.ID
	w.promptID = result.Prompt.ID
	w.variablesOpen = result.Field == core.MatchVariable
	w.search.end()
	w.reload()
	w.beginHighlight(result.Field, result.MatchID, gtx)
}
