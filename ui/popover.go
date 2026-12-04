package ui

import (
	"image"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

type popoverState struct {
	shown    bool
	anchor   string
	accept   widget.Clickable
	cancel   widget.Clickable
	message  string
	confirm  string
	onAccept func()
}

func (p *popoverState) open() bool { return p.shown }

func (p *popoverState) openConfirm(anchor, message, confirm string, onAccept func()) {
	p.shown = true
	p.anchor = anchor
	p.message = message
	p.confirm = confirm
	p.onAccept = onAccept
}

func (p *popoverState) close() {
	p.shown = false
	p.anchor = ""
	p.onAccept = nil
}

// deferEditCatcher clears the keyboard focus when a press lands outside the
// field that holds it, so the in-place edit commits the way a blurred input
// does. It drains the box marker every frame; the marker belongs to the
// focused field alone, so a press on another field counts as outside. It sits
// under the widgets: a press on the editor itself focuses it, and the later
// focus command wins.
func (w *Workspace) deferEditCatcher(gtx layout.Context) {
	inside := false
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &w.editBox, Kinds: pointer.Press})
		if !ok {
			break
		}
		if press, ok := ev.(pointer.Event); ok && press.Kind == pointer.Press {
			inside = true
		}
	}
	outside := false
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &w.editCatcher, Kinds: pointer.Press})
		if !ok {
			break
		}
		if press, ok := ev.(pointer.Event); ok && press.Kind == pointer.Press {
			outside = true
		}
	}
	if outside && !inside {
		gtx.Execute(key.FocusCmd{})
	}
}

// deferCatcher lays a full-window input trap under the popover. Deferred ops
// are hit-tested above everything drawn before them, so a click anywhere else
// reaches the trap.
func (w *Workspace) deferCatcher(gtx layout.Context) {
	if !w.popover.open() && !w.menusOpen() {
		return
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &w.popover, Kinds: pointer.Press})
		if !ok {
			break
		}
		if press, ok := ev.(pointer.Event); ok && press.Kind == pointer.Press {
			w.popover.close()
			w.closeMenus()
			w.touch()
		}
	}
	macro := op.Record(gtx.Ops)
	area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	event.Op(gtx.Ops, &w.popover)
	area.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}

const popoverMinWidth = unit.Dp(300)

// deferPopoverAt draws the popover above the control that opened it, with a gap
// between the two.
func (w *Workspace) deferPopoverAt(gtx layout.Context, anchor string) {
	if !w.popover.open() || w.popover.anchor != anchor {
		return
	}
	inner := gtx
	inner.Constraints.Min = image.Point{}
	inner.Constraints.Max.X = 1 << 20
	inner.Constraints.Max.Y = 1 << 20

	measure := op.Record(gtx.Ops)
	dims := w.layoutConfirmPopover(inner)
	measure.Stop()
	if dims.Size.X == 0 {
		return
	}

	macro := op.Record(gtx.Ops)
	stack := op.Offset(image.Pt(0, -dims.Size.Y-gtx.Dp(8))).Push(gtx.Ops)
	shadow(gtx, dims.Size, 12, 16, 40, w.theme.Palette.ShadowStrong)
	w.layoutConfirmPopover(inner)
	stack.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}

func (w *Workspace) popoverFrame(gtx layout.Context, body layout.Widget) layout.Dimensions {
	p := w.theme.Palette
	gtx.Constraints.Min.X = gtx.Dp(popoverMinWidth)
	return surface{
		background:  p.Surface,
		border:      p.Border2,
		borderWidth: 1,
		radius:      12,
		padding:     inset{top: 14 - 1, right: 14 - 1, bottom: 14 - 1, left: 14 - 1},
	}.layout(gtx, body)
}

func (w *Workspace) layoutConfirmPopover(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	if w.popover.accept.Clicked(gtx) {
		accept := w.popover.onAccept
		w.popover.close()
		if accept != nil {
			accept()
		}
		return layout.Dimensions{}
	}
	if w.popover.cancel.Clicked(gtx) {
		w.popover.close()
		return layout.Dimensions{}
	}
	message, confirm := w.popover.message, w.popover.confirm
	return w.popoverFrame(gtx, func(gtx layout.Context) layout.Dimensions {
		return column(0,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return inset{bottom: 12}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return t.Layout(gtx, t.text(14, p.Text).wrap(3, 0), message)
				})
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return row(8,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Button(gtx, Button{Kind: buttonDanger, Label: confirm, Click: &w.popover.accept})
					}),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Button(gtx, Button{Label: "Cancel", Click: &w.popover.cancel})
					}),
					grow(),
				)(gtx)
			}),
		)(gtx)
	})
}
