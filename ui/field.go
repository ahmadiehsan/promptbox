package ui

import (
	"fmt"
	"image/color"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type fieldMetrics struct{ height, radius, padX, padY unit.Dp }

var (
	fieldCompact = fieldMetrics{height: 28, radius: 7, padX: 6, padY: 0}
	fieldControl = fieldMetrics{height: 32, radius: 8, padX: 10, padY: 0}
	fieldArea    = fieldMetrics{height: 0, radius: 8, padX: 10, padY: 9}
	fieldTitle   = fieldMetrics{height: 0, radius: 8, padX: 7, padY: 1}
)

type fieldSpec struct {
	metrics     fieldMetrics
	editor      *widget.Editor
	anchor      string
	live        bool
	background  color.NRGBA
	border      color.NRGBA
	borderWidth unit.Dp
}

func (w *Workspace) fieldBox(gtx layout.Context, spec fieldSpec, content layout.Widget) layout.Dimensions {
	focused := spec.editor != nil && gtx.Focused(spec.editor)
	border := spec.border
	if focused {
		border = w.theme.Palette.AccentBorder
	}
	edge := inset{
		left:   max(0, spec.metrics.padX-spec.borderWidth),
		right:  max(0, spec.metrics.padX-spec.borderWidth),
		top:    max(0, spec.metrics.padY-spec.borderWidth),
		bottom: max(0, spec.metrics.padY-spec.borderWidth),
	}
	macro := op.Record(gtx.Ops)
	dims := surface{
		background:  spec.background,
		border:      border,
		borderWidth: spec.borderWidth,
		radius:      spec.metrics.radius,
		height:      spec.metrics.height,
		padding:     edge,
	}.layout(gtx, content)
	call := macro.Stop()
	area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	pointer.CursorText.Add(gtx.Ops)
	if focused {
		event.Op(gtx.Ops, &w.editBox)
	}
	var tag *widget.Clickable
	if spec.live {
		tag = w.clicks.at("%s", spec.anchor)
		event.Op(gtx.Ops, tag)
	}
	call.Add(gtx.Ops)
	area.Pop()
	if spec.live {
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
			if !ok {
				break
			}
			if press, ok := ev.(pointer.Event); ok && press.Kind == pointer.Press {
				gtx.Execute(key.FocusCmd{Tag: spec.editor})
			}
		}
	}
	return dims
}

type textFieldSpec struct {
	editor      *widget.Editor
	anchor      string
	hint        string
	size        unit.Sp
	metrics     fieldMetrics
	background  color.NRGBA
	border      color.NRGBA
	borderWidth unit.Dp
}

func (w *Workspace) textField(gtx layout.Context, f textFieldSpec) layout.Dimensions {
	style := w.theme.editorStyle(f.editor, f.size)
	style.Hint = f.hint
	return w.fieldBox(gtx, fieldSpec{
		metrics:     f.metrics,
		editor:      f.editor,
		anchor:      f.anchor,
		live:        true,
		background:  f.background,
		border:      f.border,
		borderWidth: f.borderWidth,
	}, style.Layout)
}

// shownFieldSpec is a value that turns into an editor in place. flush keeps the
// shown value against the box edge, so a title's hover and mark hug its text
// while the editor keeps the padding.
type shownFieldSpec struct {
	key         EditKey
	text        string
	blank       string
	size        unit.Sp
	bold        bool
	flush       bool
	metrics     fieldMetrics
	background  color.NRGBA
	border      color.NRGBA
	borderWidth unit.Dp
}

func (w *Workspace) shownField(gtx layout.Context, s shownFieldSpec) layout.Dimensions {
	t := w.theme
	p := t.Palette
	anchor := fmt.Sprintf("edit-%s-%d", s.key.Kind, s.key.ID)
	if w.edit.editing(s.key) {
		style := t.editorStyle(&w.edit.editor, s.size)
		if s.bold {
			style.Font.Weight = boldWeight
		}
		return w.fieldBox(gtx, fieldSpec{
			metrics:     s.metrics,
			editor:      &w.edit.editor,
			anchor:      anchor,
			live:        true,
			background:  p.Surface,
			border:      p.AccentBorder,
			borderWidth: 1,
		}, style.Layout)
	}
	click := w.clicks.at("%s", anchor)
	if click.Clicked(gtx) {
		w.startEdit(gtx, s.key, s.text)
	}
	shown, colour := s.text, p.Text
	if shown == "" {
		shown, colour = s.blank, p.Faint
	}
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		metrics := s.metrics
		if s.flush {
			metrics.padX = 0
		}
		return w.fieldBox(gtx, fieldSpec{
			metrics:     metrics,
			background:  s.background,
			border:      s.border,
			borderWidth: s.borderWidth,
		}, func(gtx layout.Context) layout.Dimensions {
			return w.shownText(gtx, s.size, colour, s.bold, shown)
		})
	})
}

// shownText lays a shown value out through the label the editor is shaped with,
// so the two states weight and measure the text the same way.
func (w *Workspace) shownText(gtx layout.Context, size unit.Sp, colour color.NRGBA, bold bool, txt string) layout.Dimensions {
	label := material.Label(w.theme.Theme, size, txt)
	label.Color = colour
	label.MaxLines = 1
	label.Truncator = "…"
	if bold {
		label.Font.Weight = boldWeight
	}
	return label.Layout(gtx)
}
