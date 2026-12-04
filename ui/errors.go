package ui

import (
	"errors"

	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"

	"promptbox/core"
)

type errorBanner struct {
	message  string
	detail   string
	shown    bool
	expanded bool
	toggle   widget.Clickable
	text     widget.Editor
}

func (b *errorBanner) show(err error) {
	if err == nil {
		return
	}
	b.shown = true
	b.expanded = false
	var coreErr *core.Error
	if errors.As(err, &coreErr) {
		b.message = coreErr.Message
		b.detail = coreErr.Detail()
	} else {
		b.message = "Something went wrong."
		b.detail = err.Error()
	}
	b.text.ReadOnly = true
	b.text.SetText(b.detail)
}

func (b *errorBanner) clear() {
	b.shown = false
	b.expanded = false
}

// errorBanner draws the error box in the danger colours.
func (t *Theme) errorBanner(gtx layout.Context, b *errorBanner) layout.Dimensions {
	if !b.shown {
		return layout.Dimensions{}
	}
	p := t.Palette
	if b.toggle.Clicked(gtx) {
		b.expanded = !b.expanded
	}
	more := "Show more"
	if b.expanded {
		more = "Show less"
	}
	return inset{left: 26, right: 26, bottom: 14}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return surface{
			background:  p.DangerSoft,
			border:      p.DangerBorder,
			borderWidth: 1,
			radius:      10,
			padding:     inset{top: 8 - 1, right: 12 - 1, bottom: 8 - 1, left: 12 - 1},
		}.layout(gtx, column(0,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return row(9,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return t.Layout(gtx, t.text(13, p.Danger), b.message)
					}),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Button(gtx, Button{Label: more, Click: &b.toggle})
					}),
				)(gtx)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				if !b.expanded {
					return layout.Dimensions{}
				}
				return inset{top: 8}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Max.Y = gtx.Dp(unit.Dp(160))
					style := t.editorStyle(&b.text, 13)
					style.Color = p.Muted
					return style.Layout(gtx)
				})
			}),
		))
	})
}
