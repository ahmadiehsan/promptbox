package ui

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

func roundRect(gtx layout.Context, size image.Point, radius unit.Dp) clip.RRect {
	r := gtx.Dp(radius)
	if half := min(size.X, size.Y) / 2; r > half {
		r = half
	}
	return clip.RRect{Rect: image.Rectangle{Max: size}, SE: r, SW: r, NE: r, NW: r}
}

func fill(gtx layout.Context, size image.Point, c color.NRGBA, radius unit.Dp) {
	if c.A == 0 || size.X <= 0 || size.Y <= 0 {
		return
	}
	defer roundRect(gtx, size, radius).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// strokeBox draws a border inside the box, the way border-box sizing does, by
// centring the stroke half its width in from the edge.
func strokeBox(gtx layout.Context, size image.Point, c color.NRGBA, radius unit.Dp, width unit.Dp) {
	if c.A == 0 || size.X <= 0 || size.Y <= 0 {
		return
	}
	w := float32(gtx.Dp(width))
	if w <= 0 {
		w = 1
	}
	edge := w / 2
	r := float32(gtx.Dp(radius)) - edge
	if r < 0 {
		r = 0
	}
	var path clip.Path
	path.Begin(gtx.Ops)
	traceRoundRect(&path, edge, edge, float32(size.X)-edge, float32(size.Y)-edge, r)
	stroke := clip.Stroke{Path: path.End(), Width: w}.Op()
	defer stroke.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// traceRoundRect walks a rounded rectangle in real coordinates, which the
// integer clip shapes cannot express at the half pixel a border sits on.
func traceRoundRect(path *clip.Path, x0, y0, x1, y1, r float32) {
	if half := min32((x1-x0)/2, (y1-y0)/2); r > half {
		r = half
	}
	const k = 0.5522847498
	c := r * k
	path.MoveTo(f32.Pt(x0+r, y0))
	path.LineTo(f32.Pt(x1-r, y0))
	path.CubeTo(f32.Pt(x1-r+c, y0), f32.Pt(x1, y0+r-c), f32.Pt(x1, y0+r))
	path.LineTo(f32.Pt(x1, y1-r))
	path.CubeTo(f32.Pt(x1, y1-r+c), f32.Pt(x1-r+c, y1), f32.Pt(x1-r, y1))
	path.LineTo(f32.Pt(x0+r, y1))
	path.CubeTo(f32.Pt(x0+r-c, y1), f32.Pt(x0, y1-r+c), f32.Pt(x0, y1-r))
	path.LineTo(f32.Pt(x0, y0+r))
	path.CubeTo(f32.Pt(x0, y0+r-c), f32.Pt(x0+r-c, y0), f32.Pt(x0+r, y0))
	path.Close()
}

func min32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// shadow approximates a CSS box-shadow by stacking rings of decreasing opacity
// outside the box, since the renderer has no blur of its own.
func shadow(gtx layout.Context, size image.Point, radius unit.Dp, offsetY, blur unit.Dp, c color.NRGBA) {
	steps := gtx.Dp(blur) / 2
	if steps < 1 {
		steps = 1
	}
	if steps > 24 {
		steps = 24
	}
	dy := gtx.Dp(offsetY)
	for i := steps; i >= 1; i-- {
		spread := i
		alpha := float64(c.A) / float64(steps) * 0.55
		layer := c
		layer.A = uint8(alpha)
		stack := op.Offset(image.Pt(-spread, dy-spread)).Push(gtx.Ops)
		fill(gtx, image.Pt(size.X+2*spread, size.Y+2*spread), layer, radius+unit.Dp(spread))
		stack.Pop()
	}
}

// faded mixes a colour towards the surface behind it, standing in for the CSS
// opacity a disabled control carries.
func faded(c, behind color.NRGBA, alpha float64) color.NRGBA {
	mix := func(a, b uint8) uint8 {
		return uint8(float64(a)*alpha + float64(b)*(1-alpha) + 0.5)
	}
	return color.NRGBA{R: mix(c.R, behind.R), G: mix(c.G, behind.G), B: mix(c.B, behind.B), A: 0xff}
}

type inset struct{ top, right, bottom, left unit.Dp }

func (i inset) layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return layout.Inset{Top: i.top, Right: i.right, Bottom: i.bottom, Left: i.left}.Layout(gtx, w)
}

// gapFlex lays children out along an axis with a fixed gap between them, the
// way a flex container with `gap` does.
type gapFlex struct {
	axis      layout.Axis
	gap       unit.Dp
	alignment layout.Alignment
	spacing   layout.Spacing
}

func (f gapFlex) layout(gtx layout.Context, children ...layout.FlexChild) layout.Dimensions {
	// A flex line is as tall as its tallest child unless something gave it a
	// height, so the cross axis never inherits a minimum from further out.
	if f.axis == layout.Horizontal {
		gtx.Constraints.Min.Y = 0
	}
	spaced := make([]layout.FlexChild, 0, len(children)*2)
	for i, child := range children {
		if i > 0 && f.gap != 0 {
			gap := f.gap
			spaced = append(spaced, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if f.axis == layout.Horizontal {
					return layout.Dimensions{Size: image.Pt(gtx.Dp(gap), 0)}
				}
				return layout.Dimensions{Size: image.Pt(0, gtx.Dp(gap))}
			}))
		}
		spaced = append(spaced, child)
	}
	return layout.Flex{Axis: f.axis, Alignment: f.alignment, Spacing: f.spacing}.Layout(gtx, spaced...)
}

func row(gap unit.Dp, children ...layout.FlexChild) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return gapFlex{axis: layout.Horizontal, gap: gap, alignment: layout.Middle}.layout(gtx, children...)
	}
}

func column(gap unit.Dp, children ...layout.FlexChild) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return gapFlex{axis: layout.Vertical, gap: gap}.layout(gtx, children...)
	}
}

func rigid(w layout.Widget) layout.FlexChild { return layout.Rigid(w) }

func spacerWidget() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
}

// grow eats the space left over in its row. It has to claim the width the flex
// hands it, because a child that reports nothing is laid out as nothing.
func grow() layout.FlexChild {
	return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, 0)}
	})
}

// centreY places a widget in the middle of a given height, keeping its width.
func centreY(gtx layout.Context, height int, w layout.Widget) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	inner := gtx
	inner.Constraints.Min.Y = 0
	inner.Constraints.Max.Y = height
	dims := w(inner)
	call := macro.Stop()
	stack := op.Offset(image.Pt(0, (height-dims.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	stack.Pop()
	return layout.Dimensions{Size: image.Pt(dims.Size.X, height), Baseline: dims.Baseline}
}

// centreX places a widget in the middle of its width, keeping its own height.
func centreX(gtx layout.Context, w layout.Widget) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	inner := gtx
	inner.Constraints.Min = image.Point{}
	dims := w(inner)
	call := macro.Stop()
	stack := op.Offset(image.Pt((gtx.Constraints.Max.X-dims.Size.X+1)/2, 0)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	stack.Pop()
	return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, dims.Size.Y), Baseline: dims.Baseline}
}

// centre places a widget in the middle of its space. It rounds a half pixel up,
// which is the pixel the browser lands on.
func centre(gtx layout.Context, w layout.Widget) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	inner := gtx
	inner.Constraints.Min = image.Point{}
	dims := w(inner)
	call := macro.Stop()
	size := gtx.Constraints.Constrain(dims.Size)
	offset := image.Pt(
		(gtx.Constraints.Max.X-dims.Size.X+1)/2,
		(gtx.Constraints.Max.Y-dims.Size.Y+1)/2,
	)
	stack := op.Offset(offset).Push(gtx.Ops)
	call.Add(gtx.Ops)
	stack.Pop()
	return layout.Dimensions{Size: gtx.Constraints.Max, Baseline: size.Y - dims.Baseline}
}

// surface paints a background, and optionally a border, behind a widget of a
// size the widget itself decides.
type surface struct {
	background  color.NRGBA
	border      color.NRGBA
	borderWidth unit.Dp
	radius      unit.Dp
	height      unit.Dp
	width       unit.Dp
	padding     inset
	// centred places the content in the middle of both axes, the way a control
	// with `justify-content: center` does. Without it a fixed height only
	// centres the content vertically and normal flow places it on the left.
	centred bool
}

func (s surface) layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	if s.height == 0 {
		gtx.Constraints.Min.Y = 0
	}
	if s.width != 0 {
		px := gtx.Dp(s.width)
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = px, px
	}
	if s.height != 0 {
		px := gtx.Dp(s.height)
		gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = px, px
	}
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			fill(gtx, size, s.background, s.radius)
			if s.borderWidth > 0 {
				strokeBox(gtx, size, s.border, s.radius, s.borderWidth)
			}
			return layout.Dimensions{Size: size}
		},
		func(gtx layout.Context) layout.Dimensions {
			edge := s.padding
			if s.borderWidth > 0 {
				edge.top += s.borderWidth
				edge.bottom += s.borderWidth
				edge.left += s.borderWidth
				edge.right += s.borderWidth
			}
			return edge.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				switch {
				case s.centred:
					return centre(gtx, w)
				case s.height != 0:
					return centreY(gtx, gtx.Constraints.Max.Y, w)
				}
				return w(gtx)
			})
		},
	)
}

// hline is a CSS border on one edge: a rule the full width of its container.
func hline(c color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))
		fill(gtx, size, c, 0)
		return layout.Dimensions{Size: size}
	}
}

type List struct {
	state widget.List
}

func (l *List) Layout(gtx layout.Context, count int, item layout.ListElement) layout.Dimensions {
	l.state.Axis = layout.Vertical
	return l.state.Layout(gtx, count, item)
}

func (l *List) Position() layout.Position { return l.state.Position }

// clipRight rounds only the right hand corners, for the bar that marks the
// open category in the sidebar padding.
func clipRight(gtx layout.Context, size image.Point, radius int) clip.Stack {
	return clip.RRect{Rect: image.Rectangle{Max: size}, NE: radius, SE: radius}.Push(gtx.Ops)
}

func paintColor(gtx layout.Context, c color.NRGBA) {
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}
