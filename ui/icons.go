package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// Icon is an inline SVG: a 24x24 viewBox, a stroke width in those units, and
// the box size the icon is drawn into.
type Icon struct {
	Size   unit.Dp
	Stroke float32
	draw   func(*builder)
}

func (i Icon) sized(size unit.Dp) Icon {
	i.Size = size
	return i
}

func drawIcon(gtx layout.Context, icon Icon, c color.NRGBA) layout.Dimensions {
	px := gtx.Dp(icon.Size)
	scale := float32(px) / 24
	var path clip.Path
	path.Begin(gtx.Ops)
	icon.draw(&builder{path: &path, scale: scale})
	stroke := clip.Stroke{Path: path.End(), Width: icon.Stroke * scale}.Op()
	defer stroke.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	return layout.Dimensions{Size: image.Pt(px, px)}
}

func iconWidget(icon Icon, c color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return drawIcon(gtx, icon, c) }
}

var iconMark = Icon{Size: 16, Stroke: 3, draw: func(b *builder) {
	b.Polyline(20, 6, 9, 17, 4, 12)
}}

var iconSearch = Icon{Size: 17, Stroke: 2, draw: func(b *builder) {
	b.Circle(11, 11, 7)
	b.Line(16.5, 16.5, 21, 21)
}}

var iconMinimize = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Line(4, 12, 20, 12)
}}

var iconFullscreenEnter = Icon{Size: 15, Stroke: 2, draw: func(b *builder) {
	b.Rect(4, 4, 16, 16, 2)
}}

var iconFullscreenExit = Icon{Size: 15, Stroke: 2, draw: func(b *builder) {
	b.Rect(8, 8, 12, 12, 2)
	b.Path("M16 4H6a2 2 0 0 0-2 2v10")
}}

var iconClose = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Line(5, 5, 19, 19)
	b.Line(19, 5, 5, 19)
}}

var iconPlus = Icon{Size: 14, Stroke: 2, draw: func(b *builder) {
	b.Line(12, 5, 12, 19)
	b.Line(5, 12, 19, 12)
}}

var iconTrash = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Polyline(3, 6, 21, 6)
	b.Path("M8 6V4h8v2")
	b.Path("M6 6l1 14h10l1-14")
}}

var iconFolder = Icon{Size: 17, Stroke: 2, draw: func(b *builder) {
	b.Path("M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z")
}}

var iconPrompt = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Path("M4 5h16v11H9l-5 3z")
}}

var iconChevronDown = Icon{Size: 15, Stroke: 2, draw: func(b *builder) {
	b.Polyline(5, 9, 12, 16, 19, 9)
}}

var iconChevronRight = Icon{Size: 15, Stroke: 2, draw: func(b *builder) {
	b.Polyline(9, 5, 16, 12, 9, 19)
}}

var iconRestore = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Polyline(3, 5, 3, 11, 9, 11)
	b.Path("M3.5 15a9 9 0 1 0 2-8.5L3 11")
}}

var iconCopy = Icon{Size: 14, Stroke: 2, draw: func(b *builder) {
	b.Rect(9, 9, 11, 11, 2)
	b.Path("M15 6V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h1")
}}

var iconCheck = Icon{Size: 15, Stroke: 2.4, draw: func(b *builder) {
	b.Polyline(20, 6, 9, 17, 4, 12)
}}

var iconThemeSystem = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Rect(3, 4, 18, 12, 2)
	b.Line(9, 20, 15, 20)
	b.Line(12, 16, 12, 20)
}}

var iconThemeLight = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Circle(12, 12, 4.2)
	b.Line(12, 3, 12, 5)
	b.Line(12, 19, 12, 21)
	b.Line(3, 12, 5, 12)
	b.Line(19, 12, 21, 12)
	b.Line(5.6, 5.6, 7, 7)
	b.Line(17, 17, 18.4, 18.4)
	b.Line(18.4, 5.6, 17, 7)
	b.Line(7, 17, 5.6, 18.4)
}}

var iconThemeNight = Icon{Size: 16, Stroke: 2, draw: func(b *builder) {
	b.Path("M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5z")
}}
