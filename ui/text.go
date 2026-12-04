package ui

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"

	"golang.org/x/image/math/fixed"
)

// Text is one run of text with the properties set on it. Letter spacing and the
// line box height are carried here because the layout depends on both.
type Text struct {
	Size       unit.Sp
	Bold       bool
	Mono       bool
	Color      color.NRGBA
	Spacing    float32
	LineHeight float32
	MaxLines   int
	Ellipsis   bool
	Align      text.Alignment
}

func (t *Theme) text(size unit.Sp, c color.NRGBA) Text {
	return Text{Size: size, Color: c, MaxLines: 1}
}

func (s Text) font() font.Font {
	f := font.Font{Typeface: faceUI}
	if s.Mono {
		f.Typeface = faceMono
	}
	if s.Bold {
		f.Weight = font.Bold
	}
	return f
}

func (s Text) bold(on bool) Text {
	s.Bold = on
	return s
}

func (s Text) tracking(em float32) Text {
	s.Spacing = em
	return s
}

func (s Text) wrap(lines int, lineHeight float32) Text {
	s.MaxLines = lines
	s.LineHeight = lineHeight
	return s
}

func (s Text) clipped() Text {
	s.Ellipsis = true
	return s
}

// Layout shapes and paints the run. Glyph positions are shifted by the tracking
// the CSS asks for, which the shaper itself has no notion of.
func (t *Theme) Layout(gtx layout.Context, style Text, txt string) layout.Dimensions {
	shaper := t.Shaper
	sizePx := gtx.Sp(style.Size)
	spacing := style.Spacing * float32(sizePx)
	lineHeight := fixed.Int26_6(0)
	if style.LineHeight != 0 {
		lineHeight = fixed.I(int(math.Round(float64(style.LineHeight * float32(sizePx)))))
	}
	maxLines := style.MaxLines
	truncator := ""
	if style.Ellipsis {
		truncator = "…"
	}
	maxWidth := gtx.Constraints.Max.X
	if spacing != 0 {
		// Tracking is applied after shaping, so the width the shaper wraps at
		// has to be corrected by the tracking the run will gain or lose.
		maxWidth -= int(spacing * float32(len([]rune(txt))))
	}
	shaper.LayoutString(text.Parameters{
		Font:       style.font(),
		PxPerEm:    fixed.I(sizePx),
		MaxLines:   maxLines,
		Truncator:  truncator,
		Alignment:  style.Align,
		MaxWidth:   maxWidth,
		MinWidth:   0,
		Locale:     gtx.Locale,
		LineHeight: lineHeight,
	}, txt)

	var (
		lines    [][]text.Glyph
		current  []text.Glyph
		ascent   fixed.Int26_6
		descent  fixed.Int26_6
		widest   float32
		index    int
		lineWide float32
	)
	for glyph, ok := shaper.NextGlyph(); ok; glyph, ok = shaper.NextGlyph() {
		if glyph.Ascent > ascent {
			ascent = glyph.Ascent
		}
		if glyph.Descent > descent {
			descent = glyph.Descent
		}
		glyph.X += fixed.Int26_6(spacing * 64 * float32(index))
		index++
		lineWide = fixedToFloat(glyph.X+glyph.Advance) + spacing
		current = append(current, glyph)
		if glyph.Flags&text.FlagLineBreak != 0 {
			if lineWide > widest {
				widest = lineWide
			}
			lines = append(lines, current)
			current = nil
			index = 0
			lineWide = 0
		}
	}
	if len(current) > 0 {
		if lineWide > widest {
			widest = lineWide
		}
		lines = append(lines, current)
	}
	if len(lines) == 0 {
		return layout.Dimensions{Size: gtx.Constraints.Constrain(image.Pt(0, lineBox(gtx, style, ascent, descent)))}
	}

	height := lineBox(gtx, style, ascent, descent)
	size := image.Pt(int(math.Round(float64(widest))), height*len(lines))
	size = gtx.Constraints.Constrain(size)

	material := op.Record(gtx.Ops)
	paint.ColorOp{Color: style.Color}.Add(gtx.Ops)
	call := material.Stop()

	area := clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, size.Y)}.Push(gtx.Ops)
	for _, line := range lines {
		offset := f32.Point{X: fixedToFloat(line[0].X), Y: float32(line[0].Y)}
		stack := op.Affine(f32.AffineId().Offset(offset)).Push(gtx.Ops)
		outline := clip.Outline{Path: shaper.Shape(line)}.Op().Push(gtx.Ops)
		call.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		outline.Pop()
		if bitmaps := shaper.Bitmaps(line); bitmaps != (op.CallOp{}) {
			bitmaps.Add(gtx.Ops)
		}
		stack.Pop()
	}
	area.Pop()

	return layout.Dimensions{Size: size, Baseline: size.Y - int(lines[0][0].Y)}
}

func lineBox(gtx layout.Context, style Text, ascent, descent fixed.Int26_6) int {
	if style.LineHeight != 0 {
		return int(math.Round(float64(style.LineHeight * float32(gtx.Sp(style.Size)))))
	}
	return (ascent + descent).Ceil()
}

func fixedToFloat(v fixed.Int26_6) float32 { return float32(v) / 64 }

// measureWidget reports the width a widget occupies when nothing constrains it.
func (t *Theme) measureWidget(gtx layout.Context, w layout.Widget) int {
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max = image.Pt(1<<20, 1<<20)
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	macro.Stop()
	return dims.Size.X
}

// measure reports the width the run occupies, for the places a box is sized to
// its text.
func (t *Theme) measure(gtx layout.Context, style Text, txt string) int {
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max = image.Pt(1<<20, 1<<20)
	macro := op.Record(gtx.Ops)
	dims := t.Layout(gtx, style, txt)
	macro.Stop()
	return dims.Size.X
}
