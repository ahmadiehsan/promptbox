package ui

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// pressArea lays a clickable out and shows the hand cursor over its whole box.
func pressArea(gtx layout.Context, click *widget.Clickable, body layout.Widget) layout.Dimensions {
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dims := body(gtx)
		defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
		pointer.CursorPointer.Add(gtx.Ops)
		return dims
	})
}

type buttonKind int

const (
	buttonPlain buttonKind = iota
	buttonPrimary
	buttonDanger
)

// Button draws a button in its plain form, with icon, danger and primary
// variants.
type Button struct {
	Kind     buttonKind
	Icon     *Icon
	Label    string
	IconOnly bool
	Disabled bool
	Success  bool
	Click    *widget.Clickable
}

const (
	buttonHeight  = unit.Dp(32)
	buttonRadius  = unit.Dp(9)
	buttonPadding = unit.Dp(12)
	buttonGap     = unit.Dp(7)
	buttonText    = unit.Sp(13)
)

func (t *Theme) Button(gtx layout.Context, b Button) layout.Dimensions {
	p := t.Palette
	hovered := b.Click.Hovered() && !b.Disabled

	background, borderColor, foreground := p.Surface, p.Border2, p.Text
	switch b.Kind {
	case buttonPrimary:
		background, borderColor, foreground = p.Accent, p.Accent, p.OnAccent
		if b.Success {
			background, borderColor = p.OK, p.OK
		}
		if hovered && !b.Success {
			background, borderColor = p.Accent2, p.Accent2
		}
	case buttonDanger:
		foreground = p.Danger
		if hovered {
			background, borderColor = p.DangerSoft, p.DangerBorder
		}
	default:
		if b.IconOnly {
			foreground = p.Text4
		}
		if hovered {
			background, borderColor = p.Hover2, p.Faint
		}
	}
	if b.Disabled {
		background = faded(background, p.Surface, 0.45)
		borderColor = faded(borderColor, p.Surface, 0.45)
		foreground = faded(foreground, p.Surface, 0.45)
	}

	frame := surface{
		background:  background,
		border:      borderColor,
		borderWidth: 1,
		radius:      buttonRadius,
		height:      buttonHeight,
	}
	if b.IconOnly {
		frame.width = buttonHeight
		frame.centred = true
	} else {
		frame.padding = inset{left: buttonPadding - 1, right: buttonPadding - 1}
	}
	body := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.Y = 0
		children := []layout.FlexChild{}
		if b.Icon != nil {
			children = append(children, layout.Rigid(iconWidget(*b.Icon, foreground)))
		}
		if b.Label != "" {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(buttonText, foreground), b.Label)
			}))
		}
		return gapFlex{axis: layout.Horizontal, gap: buttonGap, alignment: layout.Middle,
			spacing: layout.SpaceSides}.layout(gtx, children...)
	}
	layoutBody := func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = 0
		return frame.layout(gtx, body)
	}
	if b.Disabled {
		return b.Click.Layout(gtx.Disabled(), layoutBody)
	}
	return pressArea(gtx, b.Click, layoutBody)
}

// IconButton is a bare 28 pixel square that only grows a background when the
// pointer is on it or it marks the open view.
func (t *Theme) IconButton(gtx layout.Context, click *widget.Clickable, icon Icon, on bool) layout.Dimensions {
	p := t.Palette
	background, foreground := color.NRGBA{}, p.Text4
	switch {
	case on:
		background, foreground = p.AccentSoft, p.Accent2
	case click.Hovered():
		background, foreground = p.Hover3, p.Accent2
	}
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return surface{background: background, radius: 7, width: 28, height: 28, centred: true}.layout(gtx,
			iconWidget(icon, foreground))
	})
}

// Kbd is the shortcut chip beside a label.
func (t *Theme) Kbd(gtx layout.Context, label string, size unit.Sp) layout.Dimensions {
	p := t.Palette
	return surface{
		background:  p.Hover2,
		border:      p.Border,
		borderWidth: 1,
		radius:      6,
		padding:     inset{top: 2, bottom: 2, left: 8, right: 8},
	}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return t.Layout(gtx, t.text(size, p.Muted), label)
	})
}

const checkboxSize = unit.Dp(15)

// checkboxMargin is the margin around a checkbox, which its rows are spaced by.
var checkboxMargin = inset{top: 3, right: 3, bottom: 3, left: 4}

// Checkbox draws the default form-control checkbox, tinted with the accent
// colour.
func (t *Theme) Checkbox(gtx layout.Context, click *widget.Clickable, checked bool) layout.Dimensions {
	return checkboxMargin.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return t.checkbox(gtx, click, checked)
	})
}

func (t *Theme) checkbox(gtx layout.Context, click *widget.Clickable, checked bool) layout.Dimensions {
	p := t.Palette
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		px := gtx.Dp(checkboxSize)
		gtx.Constraints.Min = image.Pt(px, px)
		gtx.Constraints.Max = image.Pt(px, px)
		size := image.Pt(px, px)
		if checked {
			fill(gtx, size, p.Accent, 2)
			mark := Icon{Size: checkboxSize, Stroke: 3, draw: func(b *builder) {
				b.Polyline(18.5, 7.5, 10, 16.5, 5.5, 12)
			}}
			drawIcon(gtx, mark, p.OnAccent)
		} else {
			fill(gtx, size, p.Surface, 2)
			strokeBox(gtx, size, checkboxBorder(t.Dark), 2, 1)
		}
		return layout.Dimensions{Size: size}
	})
}

func checkboxBorder(dark bool) color.NRGBA {
	if dark {
		return rgb(0x8f8f8f)
	}
	return rgb(0x767676)
}

// Radio is the round form control on the Finish popover.
func (t *Theme) Radio(gtx layout.Context, click *widget.Clickable, checked bool) layout.Dimensions {
	p := t.Palette
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		px := gtx.Dp(unit.Dp(13))
		gtx.Constraints.Min = image.Pt(px, px)
		gtx.Constraints.Max = image.Pt(px, px)
		size := image.Pt(px, px)
		if checked {
			ellipse(gtx, size, p.Accent)
			inner := px / 3
			stack := clip.Ellipse{
				Min: image.Pt((px-inner)/2, (px-inner)/2),
				Max: image.Pt((px+inner)/2, (px+inner)/2),
			}.Push(gtx.Ops)
			paint.ColorOp{Color: p.Surface}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			stack.Pop()
		} else {
			ellipse(gtx, size, p.Surface)
			ellipseStroke(gtx, size, checkboxBorder(t.Dark))
		}
		return layout.Dimensions{Size: size}
	})
}

func ellipse(gtx layout.Context, size image.Point, c color.NRGBA) {
	defer clip.Ellipse{Max: size}.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

func ellipseStroke(gtx layout.Context, size image.Point, c color.NRGBA) {
	shape := clip.Ellipse{Min: image.Pt(0, 0), Max: size}
	stroke := clip.Stroke{Path: shape.Path(gtx.Ops), Width: 1}.Op()
	defer stroke.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// marked draws a run with the searched term on the highlight colour, the way a
// `<mark>` wraps a match.
func (t *Theme) marked(gtx layout.Context, style Text, txt, query string) layout.Dimensions {
	at := -1
	if query != "" {
		at = strings.Index(strings.ToLower(txt), strings.ToLower(query))
	}
	if at < 0 {
		return t.Layout(gtx, style.clipped(), txt)
	}
	end := at + len(query)
	return gapFlex{axis: layout.Horizontal, alignment: layout.Baseline}.layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Layout(gtx, style, txt[:at])
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Background{}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					fill(gtx, gtx.Constraints.Min, t.Palette.Mark, 3)
					return layout.Dimensions{Size: gtx.Constraints.Min}
				},
				func(gtx layout.Context) layout.Dimensions {
					return t.Layout(gtx, style, txt[at:end])
				},
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Layout(gtx, style.clipped(), txt[end:])
		}),
	)
}

// editorStyle dresses a Gio editor as an input.
func (t *Theme) editorStyle(editor *widget.Editor, size unit.Sp) material.EditorStyle {
	style := material.Editor(t.Theme, editor, "")
	style.Color = t.Palette.Text
	style.HintColor = t.Palette.Faint
	style.SelectionColor = t.Palette.AccentSoft
	style.TextSize = size
	style.Font.Typeface = faceUI
	return style
}

const boldWeight = font.Bold
