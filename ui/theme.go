package ui

import (
	"image/color"

	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"promptbox/core"
)

// Palette holds one field per colour, so each colour can be read here without
// translation.
type Palette struct {
	Text, Text2, Text3, Text4         color.NRGBA
	Muted, Muted2, Faint              color.NRGBA
	Surface, Sidebar                  color.NRGBA
	Border, Border2, Border3, Border4 color.NRGBA
	Hover, Hover2, Hover3             color.NRGBA
	Accent, Accent2, AccentSoft       color.NRGBA
	AccentBorder, OnAccent            color.NRGBA
	Danger, DangerSoft, DangerBorder  color.NRGBA
	OK, Warn, Mark                    color.NRGBA
	Shadow, ShadowStrong              color.NRGBA
}

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

func rgba(v uint32, alpha float64) color.NRGBA {
	c := rgb(v)
	c.A = uint8(alpha*255 + 0.5)
	return c
}

var lightPalette = Palette{
	Text: rgb(0x0f172a), Text2: rgb(0x1e293b), Text3: rgb(0x334155), Text4: rgb(0x475569),
	Muted: rgb(0x64748b), Muted2: rgb(0x94a3b8), Faint: rgb(0xcbd5e1),
	Surface: rgb(0xffffff), Sidebar: rgb(0xfbfcfd),
	Border: rgb(0xe5e7eb), Border2: rgb(0xe2e8f0), Border3: rgb(0xeef1f5), Border4: rgb(0xe9edf2),
	Hover: rgb(0xf1f5f9), Hover2: rgb(0xf8fafc), Hover3: rgb(0xeef2f7),
	Accent: rgb(0x2563eb), Accent2: rgb(0x1d4ed8), AccentSoft: rgb(0xeff4ff),
	AccentBorder: rgb(0x93b4fd), OnAccent: rgb(0xffffff),
	Danger: rgb(0xdc2626), DangerSoft: rgb(0xfef2f2), DangerBorder: rgb(0xfecaca),
	OK: rgb(0x16a34a), Warn: rgb(0xa16207), Mark: rgb(0xfde68a),
	Shadow: rgba(0x0f172a, 0.12), ShadowStrong: rgba(0x0f172a, 0.16),
}

var nightPalette = Palette{
	Text: rgb(0xeef1f6), Text2: rgb(0xe2e7ee), Text3: rgb(0xccd4de), Text4: rgb(0xaab4c1),
	Muted: rgb(0x9aa5b3), Muted2: rgb(0x808b99), Faint: rgb(0x616c7a),
	Surface: rgb(0x262c35), Sidebar: rgb(0x2b323c),
	Border: rgb(0x3b434f), Border2: rgb(0x3b434f), Border3: rgb(0x333b46), Border4: rgb(0x333b46),
	Hover: rgb(0x323a45), Hover2: rgb(0x2e3641), Hover3: rgb(0x3a434f),
	Accent: rgb(0x6ea1f7), Accent2: rgb(0x8ab6ff), AccentSoft: rgb(0x33405a),
	AccentBorder: rgb(0x6ea1f7), OnAccent: rgb(0x1a2030),
	Danger: rgb(0xf79191), DangerSoft: rgb(0x43302f), DangerBorder: rgb(0x8a4a4a),
	OK: rgb(0x6ddb96), Warn: rgb(0xefc267), Mark: rgb(0x7d6a33),
	Shadow: rgba(0x000000, 0.35), ShadowStrong: rgba(0x000000, 0.45),
}

type Theme struct {
	*material.Theme
	Palette Palette
	Mode    core.ThemeMode
	Dark    bool
}

func NewTheme(mode core.ThemeMode, systemDark bool) *Theme {
	dark := mode == core.ThemeNight || (mode == core.ThemeSystem && systemDark)
	palette := lightPalette
	if dark {
		palette = nightPalette
	}
	base := material.NewTheme()
	base.Shaper = text.NewShaper(text.WithCollection(collection()))
	base.Face = faceUI
	base.TextSize = unit.Sp(14)
	base.Bg = palette.Surface
	base.Fg = palette.Text
	base.ContrastBg = palette.Accent
	base.ContrastFg = palette.OnAccent
	return &Theme{Theme: base, Palette: palette, Mode: mode, Dark: dark}
}
