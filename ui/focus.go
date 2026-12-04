package ui

import (
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"

	"promptbox/core"
)

// detailStop is one control the Tab key visits in the prompt detail panel, in
// the order the panel reads: the text, the variables heading, each variable
// row's controls while it is open, each fill field, then Copy.
type detailStop struct {
	tag  event.Tag
	edit EditKey
}

func (s detailStop) is(other detailStop) bool {
	return s.tag == other.tag && s.edit == other.edit
}

func (w *Workspace) detailStops() []detailStop {
	if w.detail == nil {
		return nil
	}
	stops := []detailStop{{tag: &w.text}}
	if len(w.detail.Variables) > 0 {
		stops = append(stops, detailStop{tag: w.clicks.at("toggle-variables")})
		if w.variablesOpen {
			for _, variable := range w.detail.Variables {
				stops = append(stops, detailStop{tag: w.clicks.at("select-kind-%d", variable.ID)})
				switch variable.Kind {
				case core.VariableBoolean:
					stops = append(stops, detailStop{tag: w.clicks.at("variable-default-%d", variable.ID)})
				case core.VariableChoice:
					stops = append(stops,
						detailStop{tag: w.clicks.at("select-default-%d", variable.ID)},
						detailStop{tag: &w.edit.editor, edit: EditKey{Kind: EditVariableOptions, ID: variable.ID}},
					)
				default:
					stops = append(stops, detailStop{tag: &w.edit.editor,
						edit: EditKey{Kind: EditVariableDefault, ID: variable.ID}})
				}
			}
		}
	}
	for _, variable := range w.detail.Variables {
		switch variable.Kind {
		case core.VariableBoolean:
			stops = append(stops, detailStop{tag: w.clicks.at("fill-%d", variable.ID)})
		case core.VariableChoice:
			stops = append(stops, detailStop{tag: w.clicks.at("select-fill-%d", variable.ID)})
		default:
			stops = append(stops, detailStop{tag: w.fills.editor(variable.Name)})
		}
	}
	return append(stops, detailStop{tag: w.clicks.at("copy")})
}

func (w *Workspace) handleTabs(gtx layout.Context) {
	seen := map[event.Tag]bool{}
	for _, stop := range w.detailStops() {
		if seen[stop.tag] {
			continue
		}
		seen[stop.tag] = true
		from := stop
		if stop.tag == event.Tag(&w.edit.editor) && w.edit.key.active() {
			from = detailStop{tag: &w.edit.editor, edit: w.edit.key}
		}
		for {
			ev, ok := gtx.Event(key.Filter{Focus: stop.tag, Name: key.NameTab, Optional: key.ModShift})
			if !ok {
				break
			}
			pressed, ok := ev.(key.Event)
			if !ok || pressed.State != key.Press {
				continue
			}
			step := 1
			if pressed.Modifiers.Contain(key.ModShift) {
				step = -1
			}
			w.moveFocus(gtx, from, step)
		}
	}
}

func (w *Workspace) moveFocus(gtx layout.Context, from detailStop, step int) {
	stops := w.detailStops()
	at := -1
	for i, stop := range stops {
		if stop.is(from) {
			at = i
			break
		}
	}
	if at < 0 {
		return
	}
	target := stops[(at+step+len(stops))%len(stops)]
	w.commitEdit()
	if target.edit.active() {
		w.startEdit(gtx, target.edit, w.valueFor(target.edit))
		w.touch()
		return
	}
	gtx.Execute(key.FocusCmd{Tag: target.tag})
	w.touch()
}
