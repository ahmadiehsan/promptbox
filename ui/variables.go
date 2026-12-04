package ui

import (
	"fmt"
	"image/color"
	"strings"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"promptbox/core"
)

func (w *Workspace) variablesBlock(gtx layout.Context, prompt core.Prompt, open bool, fold *widget.Clickable) layout.Dimensions {
	p := w.theme.Palette
	background := color.NRGBA{}
	if fold.Hovered() {
		background = p.Hover
	}
	head := func(gtx layout.Context) layout.Dimensions {
		return pressArea(gtx, fold, func(gtx layout.Context) layout.Dimensions {
			return surface{background: background, radius: 7}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if !open {
					return w.sectionLabel(gtx, "Variables", "", iconWidget(iconChevronRight, p.Text4))
				}
				return w.sectionHead(gtx, "Variables", "", iconWidget(iconChevronDown, p.Text4))
			})
		})
	}
	if !open {
		return w.foldFrame(gtx, head)
	}
	rows := make([]layout.FlexChild, 0, len(prompt.Variables))
	for i, variable := range prompt.Variables {
		top := unit.Dp(0)
		if i > 0 {
			top = 8
		}
		rows = append(rows, rigid(func(gtx layout.Context) layout.Dimensions {
			return inset{top: top}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return w.variableRow(gtx, variable)
			})
		}))
	}
	return w.blockFrame(gtx, head, column(0, rows...))
}

// variableRow shows one variable as a chip, its kind, its default and, for a
// choice, the options line. Every control edits in place.
func (w *Workspace) variableRow(gtx layout.Context, variable core.Variable) layout.Dimensions {
	t := w.theme
	p := t.Palette
	chipBackground := p.AccentSoft
	if w.highlight.on(gtx.Now, core.MatchVariable, variable.ID) {
		chipBackground = p.Mark
	}
	children := []layout.FlexChild{
		rigid(func(gtx layout.Context) layout.Dimensions {
			return surface{
				background: chipBackground,
				radius:     6,
				padding:    inset{top: 3, bottom: 3, left: 8, right: 8},
			}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				style := t.text(12, p.Accent2)
				style.Mono = true
				return t.Layout(gtx, style, "{{"+variable.Name+"}}")
			})
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return w.kindSelect(gtx, variable)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return w.defaultControl(gtx, variable)
		}),
	}
	if variable.Kind == core.VariableChoice {
		children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return w.value(gtx, EditKey{Kind: EditVariableOptions, ID: variable.ID},
				strings.Join(variable.Options, ", "), "One, Two, Three")
		}))
	}
	return gapFlex{axis: layout.Horizontal, gap: 8, alignment: layout.Middle}.layout(gtx, children...)
}

func (w *Workspace) kindSelect(gtx layout.Context, variable core.Variable) layout.Dimensions {
	return w.selectControl(gtx, selectStyle{
		anchor:   fmt.Sprintf("kind-%d", variable.ID),
		metrics:  fieldCompact,
		size:     13,
		options:  kindOptions,
		selected: string(variable.Kind),
		onPick: func(value string) {
			w.setVariableKind(variable, core.VariableKind(value))
		},
	})
}

var kindOptions = []selectOption{
	{Value: string(core.VariableText), Label: core.VariableText.Label()},
	{Value: string(core.VariableBoolean), Label: core.VariableBoolean.Label()},
	{Value: string(core.VariableChoice), Label: core.VariableChoice.Label()},
}

func (w *Workspace) setVariableKind(variable core.Variable, kind core.VariableKind) {
	if kind == variable.Kind {
		return
	}
	delete(w.fills.values, variable.Name)
	delete(w.fills.editors, variable.Name)
	if !w.fail(ignoreValue(w.store.SetVariableKind(w.promptID, variable.Name, kind))) {
		w.reload()
	}
}

func (w *Workspace) defaultControl(gtx layout.Context, variable core.Variable) layout.Dimensions {
	switch variable.Kind {
	case core.VariableBoolean:
		return w.booleanDefault(gtx, variable)
	case core.VariableChoice:
		return w.choiceDefault(gtx, variable)
	}
	width := gtx.Dp(unit.Dp(170))
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
	return w.value(gtx, EditKey{Kind: EditVariableDefault, ID: variable.ID},
		variable.Default, "Default (optional)")
}

func (w *Workspace) booleanDefault(gtx layout.Context, variable core.Variable) layout.Dimensions {
	t := w.theme
	p := t.Palette
	click := w.clicks.at("variable-default-%d", variable.ID)
	if click.Clicked(gtx) {
		value := "true"
		if variable.Default == "true" {
			value = "false"
		}
		if !w.fail(ignoreValue(w.store.SetVariableDefault(w.promptID, variable.Name, value))) {
			w.reload()
		}
	}
	return row(6,
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Checkbox(gtx, click, variable.Default == "true")
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Layout(gtx, t.text(13, p.Text4), "Default on")
		}),
	)(gtx)
}

// choiceDefault offers "No default" plus one option each; the default is
// picked from the list rather than typed and then rejected.
func (w *Workspace) choiceDefault(gtx layout.Context, variable core.Variable) layout.Dimensions {
	options := []selectOption{{Value: "", Label: "No default"}}
	for _, option := range variable.Options {
		options = append(options, selectOption{Value: option, Label: option})
	}
	return w.selectControl(gtx, selectStyle{
		anchor:   fmt.Sprintf("default-%d", variable.ID),
		metrics:  fieldCompact,
		size:     13,
		options:  options,
		selected: variable.Default,
		onPick: func(value string) {
			if !w.fail(ignoreValue(w.store.SetVariableDefault(w.promptID, variable.Name, value))) {
				w.reload()
			}
		},
	})
}

func (w *Workspace) fillBlock(gtx layout.Context, prompt core.Prompt) layout.Dimensions {
	return w.block(gtx, "Fill", func(gtx layout.Context) layout.Dimensions {
		cells := make([]layout.Widget, 0, len(prompt.Variables))
		for _, variable := range prompt.Variables {
			variable := variable
			cells = append(cells, func(gtx layout.Context) layout.Dimensions {
				return w.fillRow(gtx, variable)
			})
		}
		return autoFit(gtx, 280, 18, 8, cells)
	})
}

func (w *Workspace) fillRow(gtx layout.Context, variable core.Variable) layout.Dimensions {
	t := w.theme
	p := t.Palette
	label := t.text(12, p.Muted)
	label.Mono = true
	return row(10,
		rigid(func(gtx layout.Context) layout.Dimensions {
			width := gtx.Dp(unit.Dp(130))
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
			return t.Layout(gtx, label.clipped(), "{{"+variable.Name+"}}")
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return w.fillControl(gtx, variable)
		}),
	)(gtx)
}

func (w *Workspace) fillControl(gtx layout.Context, variable core.Variable) layout.Dimensions {
	switch variable.Kind {
	case core.VariableBoolean:
		return w.booleanFill(gtx, variable)
	case core.VariableChoice:
		return w.choiceFill(gtx, variable)
	}
	return w.textFill(gtx, variable)
}

func (w *Workspace) textFill(gtx layout.Context, variable core.Variable) layout.Dimensions {
	t := w.theme
	p := t.Palette
	editor := w.fills.editor(variable.Name)
	for {
		event, ok := editor.Update(gtx)
		if !ok {
			break
		}
		if _, changed := event.(widget.ChangeEvent); changed {
			w.fills.values[variable.Name] = editor.Text()
			w.touch()
		}
	}
	return w.textField(gtx, textFieldSpec{
		editor:      editor,
		anchor:      fmt.Sprintf("focus-fill-%d", variable.ID),
		hint:        "Value",
		size:        13,
		metrics:     fieldControl,
		background:  p.Surface,
		border:      p.Border2,
		borderWidth: 1,
	})
}

func (w *Workspace) booleanFill(gtx layout.Context, variable core.Variable) layout.Dimensions {
	click := w.clicks.at("fill-%d", variable.ID)
	on := w.fills.values[variable.Name] == "true"
	if click.Clicked(gtx) {
		w.fills.values[variable.Name] = "false"
		if !on {
			w.fills.values[variable.Name] = "true"
		}
		w.touch()
	}
	return w.theme.Checkbox(gtx, click, on)
}

func (w *Workspace) choiceFill(gtx layout.Context, variable core.Variable) layout.Dimensions {
	options := []selectOption{{Value: "", Label: "Choose"}}
	for _, option := range variable.Options {
		options = append(options, selectOption{Value: option, Label: option})
	}
	return w.selectControl(gtx, selectStyle{
		anchor:   fmt.Sprintf("fill-%d", variable.ID),
		metrics:  fieldControl,
		size:     13,
		stretch:  true,
		options:  options,
		selected: w.fills.values[variable.Name],
		onPick: func(value string) {
			w.fills.values[variable.Name] = value
			w.touch()
		},
	})
}

// copyRow is the Copy control with the line that says why it is disabled.
func (w *Workspace) copyRow(gtx layout.Context) layout.Dimensions {
	if w.detail == nil {
		return layout.Dimensions{}
	}
	t := w.theme
	p := t.Palette
	resolution := core.Resolve(*w.detail, w.fills.values)
	click := w.clicks.at("copy")
	if click.Clicked(gtx) && resolution.Ready() {
		w.copyText(gtx, resolution.Text)
	}
	icon, label := &iconCopy, "Copy"
	success := w.copied && gtx.Now.Before(w.copiedUntil)
	if success {
		icon, label = &iconCheck, "Copied"
	}
	return row(10,
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Button(gtx, Button{
				Kind:     buttonPrimary,
				Icon:     icon,
				Label:    label,
				Disabled: !resolution.Ready(),
				Success:  success,
				Click:    click,
			})
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			if resolution.Ready() {
				return layout.Dimensions{}
			}
			return t.Layout(gtx, t.text(13, p.Muted), copyReason(resolution))
		}),
		grow(),
	)(gtx)
}

func copyReason(resolution core.Resolution) string {
	if resolution.EmptyText {
		return "Add prompt text"
	}
	missing := len(resolution.Missing)
	if missing == 1 {
		return "Fill 1 field"
	}
	return fmt.Sprintf("Fill %d fields", missing)
}

// ensureFills starts each fill field at its variable's default and drops the
// values that belong to variables no longer in the prompt text.
func (w *Workspace) ensureFills(gtx layout.Context) {
	if w.detail == nil {
		return
	}
	if w.fills.values == nil {
		w.fills.reset()
	}
	live := map[string]bool{}
	for _, variable := range w.detail.Variables {
		live[variable.Name] = true
		value, ok := w.fills.values[variable.Name]
		switch variable.Kind {
		case core.VariableBoolean:
			if !ok || (value != "true" && value != "false") {
				start := "false"
				if variable.Default == "true" {
					start = "true"
				}
				w.fills.values[variable.Name] = start
			}
		case core.VariableChoice:
			switch {
			case !ok:
				start := ""
				if containsString(variable.Options, variable.Default) {
					start = variable.Default
				}
				w.fills.values[variable.Name] = start
			case value != "" && !containsString(variable.Options, value):
				w.fills.values[variable.Name] = ""
			}
		default:
			if !ok {
				w.fills.values[variable.Name] = variable.Default
			}
			editor := w.fills.editor(variable.Name)
			if shown := w.fills.values[variable.Name]; !gtx.Focused(editor) && editor.Text() != shown {
				editor.SetText(shown)
			}
		}
	}
	for name := range w.fills.values {
		if !live[name] {
			delete(w.fills.values, name)
		}
	}
	for name := range w.fills.editors {
		if !live[name] {
			delete(w.fills.editors, name)
		}
	}
	if w.copied && !gtx.Now.Before(w.copiedUntil) {
		w.copied = false
	}
}

func containsString(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
