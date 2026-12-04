package ui

import (
	"math"
	"strconv"

	"gioui.org/f32"
	"gioui.org/op/clip"
)

// builder draws in a 24x24 SVG viewBox and scales every coordinate to the
// pixel box the icon is rendered into, so an icon keeps the geometry its path
// data describes.
type builder struct {
	path  *clip.Path
	scale float32
}

func (b *builder) point(x, y float32) f32.Point {
	return f32.Pt(x*b.scale, y*b.scale)
}

func (b *builder) Line(x1, y1, x2, y2 float32) {
	b.path.MoveTo(b.point(x1, y1))
	b.path.LineTo(b.point(x2, y2))
}

func (b *builder) Polyline(points ...float32) {
	for i := 0; i+1 < len(points); i += 2 {
		if i == 0 {
			b.path.MoveTo(b.point(points[0], points[1]))
			continue
		}
		b.path.LineTo(b.point(points[i], points[i+1]))
	}
}

func (b *builder) Circle(cx, cy, r float32) {
	const k = 0.5522847498
	b.path.MoveTo(b.point(cx+r, cy))
	b.cube(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	b.cube(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	b.cube(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	b.cube(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	b.path.Close()
}

func (b *builder) Rect(x, y, w, h, radius float32) {
	const k = 0.5522847498
	if radius <= 0 {
		b.path.MoveTo(b.point(x, y))
		b.path.LineTo(b.point(x+w, y))
		b.path.LineTo(b.point(x+w, y+h))
		b.path.LineTo(b.point(x, y+h))
		b.path.Close()
		return
	}
	r := radius
	c := r * k
	b.path.MoveTo(b.point(x+r, y))
	b.path.LineTo(b.point(x+w-r, y))
	b.cube(x+w-r+c, y, x+w, y+r-c, x+w, y+r)
	b.path.LineTo(b.point(x+w, y+h-r))
	b.cube(x+w, y+h-r+c, x+w-r+c, y+h, x+w-r, y+h)
	b.path.LineTo(b.point(x+r, y+h))
	b.cube(x+r-c, y+h, x, y+h-r+c, x, y+h-r)
	b.path.LineTo(b.point(x, y+r))
	b.cube(x, y+r-c, x+r-c, y, x+r, y)
	b.path.Close()
}

func (b *builder) cube(x1, y1, x2, y2, x, y float32) {
	b.path.CubeTo(b.point(x1, y1), b.point(x2, y2), b.point(x, y))
}

// Path draws an SVG path data string. It carries the commands the icons
// actually use, so their `d` attributes can be copied across verbatim.
func (b *builder) Path(data string) {
	p := pathReader{data: data}
	var current, start, control f32.Point
	var previous byte
	for {
		command, ok := p.command()
		if !ok {
			return
		}
		relative := command >= 'a' && command <= 'z'
		switch upper(command) {
		case 'M':
			for {
				x, y, ok := p.pair()
				if !ok {
					break
				}
				if relative {
					x, y = current.X+x, current.Y+y
				}
				current = f32.Pt(x, y)
				if p.first {
					start = current
					b.path.MoveTo(b.point(x, y))
					p.first = false
				} else {
					b.path.LineTo(b.point(x, y))
				}
				if !p.moreNumbers() {
					break
				}
			}
		case 'L':
			for {
				x, y, ok := p.pair()
				if !ok {
					break
				}
				if relative {
					x, y = current.X+x, current.Y+y
				}
				current = f32.Pt(x, y)
				b.path.LineTo(b.point(x, y))
				if !p.moreNumbers() {
					break
				}
			}
		case 'H':
			for {
				x, ok := p.number()
				if !ok {
					break
				}
				if relative {
					x += current.X
				}
				current.X = x
				b.path.LineTo(b.point(current.X, current.Y))
				if !p.moreNumbers() {
					break
				}
			}
		case 'V':
			for {
				y, ok := p.number()
				if !ok {
					break
				}
				if relative {
					y += current.Y
				}
				current.Y = y
				b.path.LineTo(b.point(current.X, current.Y))
				if !p.moreNumbers() {
					break
				}
			}
		case 'C':
			for {
				x1, y1, ok := p.pair()
				if !ok {
					break
				}
				x2, y2, _ := p.pair()
				x, y, _ := p.pair()
				if relative {
					x1, y1 = current.X+x1, current.Y+y1
					x2, y2 = current.X+x2, current.Y+y2
					x, y = current.X+x, current.Y+y
				}
				b.cube(x1, y1, x2, y2, x, y)
				control = f32.Pt(x2, y2)
				current = f32.Pt(x, y)
				if !p.moreNumbers() {
					break
				}
			}
		case 'S':
			for {
				x2, y2, ok := p.pair()
				if !ok {
					break
				}
				x, y, _ := p.pair()
				if relative {
					x2, y2 = current.X+x2, current.Y+y2
					x, y = current.X+x, current.Y+y
				}
				x1, y1 := current.X, current.Y
				if upper(previous) == 'C' || upper(previous) == 'S' {
					x1, y1 = 2*current.X-control.X, 2*current.Y-control.Y
				}
				b.cube(x1, y1, x2, y2, x, y)
				control = f32.Pt(x2, y2)
				current = f32.Pt(x, y)
				if !p.moreNumbers() {
					break
				}
			}
		case 'Q':
			for {
				qx, qy, ok := p.pair()
				if !ok {
					break
				}
				x, y, _ := p.pair()
				if relative {
					qx, qy = current.X+qx, current.Y+qy
					x, y = current.X+x, current.Y+y
				}
				b.cube(
					current.X+2.0/3.0*(qx-current.X), current.Y+2.0/3.0*(qy-current.Y),
					x+2.0/3.0*(qx-x), y+2.0/3.0*(qy-y),
					x, y,
				)
				control = f32.Pt(qx, qy)
				current = f32.Pt(x, y)
				if !p.moreNumbers() {
					break
				}
			}
		case 'A':
			for {
				rx, ry, ok := p.pair()
				if !ok {
					break
				}
				rotation, _ := p.number()
				large, _ := p.flag()
				sweep, _ := p.flag()
				x, y, _ := p.pair()
				if relative {
					x, y = current.X+x, current.Y+y
				}
				b.arc(current, f32.Pt(x, y), rx, ry, rotation, large, sweep)
				current = f32.Pt(x, y)
				if !p.moreNumbers() {
					break
				}
			}
		case 'Z':
			b.path.Close()
			current = start
			p.first = true
		}
		previous = command
	}
}

// arc converts an SVG elliptical arc to cubic segments, following the endpoint
// to centre parameterisation in the SVG specification.
func (b *builder) arc(from, to f32.Point, rx, ry, rotation float32, large, sweep bool) {
	if rx == 0 || ry == 0 || (from.X == to.X && from.Y == to.Y) {
		b.path.LineTo(b.point(to.X, to.Y))
		return
	}
	rx, ry = float32(math.Abs(float64(rx))), float32(math.Abs(float64(ry)))
	phi := float64(rotation) * math.Pi / 180
	cosPhi, sinPhi := math.Cos(phi), math.Sin(phi)

	dx, dy := float64(from.X-to.X)/2, float64(from.Y-to.Y)/2
	x1 := cosPhi*dx + sinPhi*dy
	y1 := -sinPhi*dx + cosPhi*dy

	rxf, ryf := float64(rx), float64(ry)
	if lambda := x1*x1/(rxf*rxf) + y1*y1/(ryf*ryf); lambda > 1 {
		scale := math.Sqrt(lambda)
		rxf, ryf = rxf*scale, ryf*scale
	}

	numerator := rxf*rxf*ryf*ryf - rxf*rxf*y1*y1 - ryf*ryf*x1*x1
	denominator := rxf*rxf*y1*y1 + ryf*ryf*x1*x1
	factor := 0.0
	if denominator != 0 && numerator > 0 {
		factor = math.Sqrt(numerator / denominator)
	}
	if large == sweep {
		factor = -factor
	}
	cx1 := factor * rxf * y1 / ryf
	cy1 := -factor * ryf * x1 / rxf

	cx := cosPhi*cx1 - sinPhi*cy1 + float64(from.X+to.X)/2
	cy := sinPhi*cx1 + cosPhi*cy1 + float64(from.Y+to.Y)/2

	theta := angle(1, 0, (x1-cx1)/rxf, (y1-cy1)/ryf)
	delta := angle((x1-cx1)/rxf, (y1-cy1)/ryf, (-x1-cx1)/rxf, (-y1-cy1)/ryf)
	if !sweep && delta > 0 {
		delta -= 2 * math.Pi
	} else if sweep && delta < 0 {
		delta += 2 * math.Pi
	}

	segments := int(math.Ceil(math.Abs(delta) / (math.Pi / 2)))
	if segments == 0 {
		segments = 1
	}
	step := delta / float64(segments)
	k := 4.0 / 3.0 * math.Tan(step/4)
	for i := 0; i < segments; i++ {
		a1 := theta + float64(i)*step
		a2 := a1 + step
		p1x, p1y := ellipsePoint(cx, cy, rxf, ryf, cosPhi, sinPhi, a1)
		p2x, p2y := ellipsePoint(cx, cy, rxf, ryf, cosPhi, sinPhi, a2)
		d1x, d1y := derivative(rxf, ryf, cosPhi, sinPhi, a1)
		d2x, d2y := derivative(rxf, ryf, cosPhi, sinPhi, a2)
		b.cube(
			float32(p1x+k*d1x), float32(p1y+k*d1y),
			float32(p2x-k*d2x), float32(p2y-k*d2y),
			float32(p2x), float32(p2y),
		)
	}
}

func ellipsePoint(cx, cy, rx, ry, cosPhi, sinPhi, angle float64) (float64, float64) {
	x, y := rx*math.Cos(angle), ry*math.Sin(angle)
	return cx + cosPhi*x - sinPhi*y, cy + sinPhi*x + cosPhi*y
}

func derivative(rx, ry, cosPhi, sinPhi, angle float64) (float64, float64) {
	x, y := -rx*math.Sin(angle), ry*math.Cos(angle)
	return cosPhi*x - sinPhi*y, sinPhi*x + cosPhi*y
}

func angle(ux, uy, vx, vy float64) float64 {
	dot := ux*vx + uy*vy
	length := math.Sqrt((ux*ux + uy*uy) * (vx*vx + vy*vy))
	if length == 0 {
		return 0
	}
	value := math.Acos(math.Max(-1, math.Min(1, dot/length)))
	if ux*vy-uy*vx < 0 {
		return -value
	}
	return value
}

type pathReader struct {
	data  string
	at    int
	first bool
}

func upper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	return c
}

func (p *pathReader) skip() {
	for p.at < len(p.data) {
		switch p.data[p.at] {
		case ' ', ',', '\t', '\n', '\r':
			p.at++
		default:
			return
		}
	}
}

func (p *pathReader) command() (byte, bool) {
	p.skip()
	if p.at >= len(p.data) {
		return 0, false
	}
	c := p.data[p.at]
	if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
		p.at++
		if upper(c) == 'M' {
			p.first = true
		}
		return c, true
	}
	return 0, false
}

func (p *pathReader) moreNumbers() bool {
	p.skip()
	if p.at >= len(p.data) {
		return false
	}
	c := p.data[p.at]
	return c == '-' || c == '+' || c == '.' || (c >= '0' && c <= '9')
}

func (p *pathReader) number() (float32, bool) {
	p.skip()
	start := p.at
	if p.at < len(p.data) && (p.data[p.at] == '-' || p.data[p.at] == '+') {
		p.at++
	}
	for p.at < len(p.data) {
		c := p.data[p.at]
		if (c >= '0' && c <= '9') || c == '.' {
			p.at++
			continue
		}
		if c == 'e' || c == 'E' {
			p.at++
			if p.at < len(p.data) && (p.data[p.at] == '-' || p.data[p.at] == '+') {
				p.at++
			}
			continue
		}
		break
	}
	if start == p.at {
		return 0, false
	}
	value, err := strconv.ParseFloat(p.data[start:p.at], 32)
	if err != nil {
		return 0, false
	}
	return float32(value), true
}

func (p *pathReader) flag() (bool, bool) {
	p.skip()
	if p.at >= len(p.data) {
		return false, false
	}
	c := p.data[p.at]
	p.at++
	return c == '1', true
}

func (p *pathReader) pair() (float32, float32, bool) {
	x, ok := p.number()
	if !ok {
		return 0, 0, false
	}
	y, ok := p.number()
	return x, y, ok
}
