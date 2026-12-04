package ui

import (
	"image"
	"image/color"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// menuState is one control's list of choices. A frame rebuilds the options but
// keeps the open state and the rows' click targets, so a menu survives the
// frames between opening it and picking from it.
type menuState struct {
	open     bool
	options  []selectOption
	selected string
	onPick   func(string)
	rows     clicks
	list     List
}

type selectOption struct {
	Value string
	Label string
}

type selectStyle struct {
	anchor   string
	options  []selectOption
	selected string
	onPick   func(string)
	metrics  fieldMetrics
	size     unit.Sp
	stretch  bool
}

func (w *Workspace) menu(anchor string) *menuState {
	if w.menus == nil {
		w.menus = map[string]*menuState{}
	}
	menu, ok := w.menus[anchor]
	if !ok {
		menu = &menuState{}
		w.menus[anchor] = menu
	}
	return menu
}

func (w *Workspace) menusOpen() bool {
	for _, menu := range w.menus {
		if menu.open {
			return true
		}
	}
	return false
}

func (w *Workspace) closeMenus() {
	for _, menu := range w.menus {
		menu.open = false
	}
}

func (w *Workspace) openMenu(anchor string) {
	for name, menu := range w.menus {
		menu.open = name == anchor
	}
	w.touch()
}

// selectControl draws a closed select and, once opened, its list. Tab reaches
// it like any other control; Enter or Space opens the list, and the arrow keys
// pick the neighbouring option without it.
func (w *Workspace) selectControl(gtx layout.Context, style selectStyle) layout.Dimensions {
	t := w.theme
	p := t.Palette
	menu := w.menu(style.anchor)
	menu.options, menu.selected, menu.onPick = style.options, style.selected, style.onPick
	tag := w.clicks.at("select-%s", style.anchor)

	label, muted := style.selected, false
	for _, option := range style.options {
		if option.Value == style.selected {
			label = option.Label
			break
		}
	}
	if label == "" {
		label, muted = "Choose", true
	}

	if tag.Clicked(gtx) {
		gtx.Execute(key.FocusCmd{Tag: tag})
		if !menu.open {
			w.openMenu(style.anchor)
		}
	}
	if gtx.Focused(tag) && w.selectKey(gtx, tag, menu) {
		w.touch()
	}

	width := gtx.Constraints.Max.X
	if !style.stretch {
		width = t.measure(gtx, t.text(style.size, p.Text2), label) + gtx.Dp(unit.Dp(32))
		width = max(width, gtx.Dp(unit.Dp(64)))
	}
	foreground := p.Text2
	if muted {
		foreground = p.Muted2
	}
	border := p.Border2
	if menu.open {
		border = p.AccentBorder
	} else if gtx.Focused(tag) {
		border = p.AccentBorder
	}
	dims := pressArea(gtx, tag, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
		background := p.Surface
		if tag.Hovered() {
			background = p.Hover2
		}
		return surface{
			background:  background,
			border:      border,
			borderWidth: 1,
			radius:      style.metrics.radius,
			height:      style.metrics.height,
			padding:     inset{left: 8 - 1, right: 6 - 1},
		}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return row(4,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return t.Layout(gtx, t.text(style.size, foreground).clipped(), label)
				}),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return centreY(gtx, gtx.Dp(style.metrics.height)-gtx.Dp(2),
						iconWidget(iconChevronDown.sized(11), p.Muted2))
				}),
			)(gtx)
		})
	})
	if menu.open {
		w.deferMenu(gtx, menu, dims.Size.X, gtx.Dp(style.metrics.height))
	}
	return dims
}

// selectKey lets a focused select be operated without the mouse: Enter or
// Space opens the list and the arrows move the value directly.
func (w *Workspace) selectKey(gtx layout.Context, tag event.Tag, menu *menuState) bool {
	handled := false
	for {
		event, ok := gtx.Event(
			key.Filter{Focus: tag, Name: key.NameEnter},
			key.Filter{Focus: tag, Name: key.NameSpace},
			key.Filter{Focus: tag, Name: key.NameDownArrow},
			key.Filter{Focus: tag, Name: key.NameUpArrow},
		)
		if !ok {
			break
		}
		pressed, ok := event.(key.Event)
		if !ok || pressed.State != key.Press {
			continue
		}
		switch pressed.Name {
		case key.NameEnter, key.NameSpace:
			menu.open = !menu.open
			handled = true
		case key.NameDownArrow, key.NameUpArrow:
			step := 1
			if pressed.Name == key.NameUpArrow {
				step = -1
			}
			if len(menu.options) > 0 {
				w.pickOption(menu, (menu.index()+step+len(menu.options))%len(menu.options))
				handled = true
			}
		}
	}
	return handled
}

func (m *menuState) index() int {
	for i, option := range m.options {
		if option.Value == m.selected {
			return i
		}
	}
	return 0
}

func (w *Workspace) pickOption(menu *menuState, at int) {
	if at < 0 || at >= len(menu.options) {
		return
	}
	pick := menu.onPick
	menu.open = false
	if pick != nil {
		pick(menu.options[at].Value)
	}
}

const (
	menuRowHeight = unit.Dp(30)
	menuMaxRows   = 8
)

// deferMenu draws the open list under its control, above the rest of the
// window. The list is recorded where the control sits, so the deferred frame
// keeps the anchor's position.
func (w *Workspace) deferMenu(gtx layout.Context, menu *menuState, width, controlHeight int) {
	if len(menu.options) == 0 {
		return
	}
	rows := min(len(menu.options), menuMaxRows)
	height := gtx.Dp(unit.Dp(6)) + rows*gtx.Dp(menuRowHeight) + gtx.Dp(unit.Dp(6))
	for _, option := range menu.options {
		width = max(width, w.theme.measure(gtx, w.theme.text(13, w.theme.Palette.Text2), option.Label)+gtx.Dp(unit.Dp(36)))
	}

	macro := op.Record(gtx.Ops)
	stack := op.Offset(image.Pt(0, controlHeight+gtx.Dp(4))).Push(gtx.Ops)
	shadow(gtx, image.Pt(width, height), 10, 8, 24, w.theme.Palette.ShadowStrong)
	w.menuSurface(gtx, width, height, func(gtx layout.Context) layout.Dimensions {
		return menu.list.Layout(gtx, min(len(menu.options), rows), func(gtx layout.Context, index int) layout.Dimensions {
			return w.menuRow(gtx, menu, index)
		})
	})
	stack.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}

func (w *Workspace) menuSurface(gtx layout.Context, width, height int, body layout.Widget) layout.Dimensions {
	p := w.theme.Palette
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = height, height
	return surface{
		background:  p.Surface,
		border:      p.Border2,
		borderWidth: 1,
		radius:      9,
		padding:     inset{top: 6 - 1, right: 6 - 1, bottom: 6 - 1, left: 6 - 1},
	}.layout(gtx, body)
}

func (w *Workspace) menuRow(gtx layout.Context, menu *menuState, index int) layout.Dimensions {
	t := w.theme
	p := t.Palette
	option := menu.options[index]
	click := menu.rows.at("option-%d", index)
	on := option.Value == menu.selected
	clicked := click.Clicked(gtx)
	background := color.NRGBA{}
	if click.Hovered() {
		background = p.Hover
	}
	if on {
		background = p.AccentSoft
	}
	dims := pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		colour := p.Text2
		if on {
			colour = p.Accent2
		}
		return surface{
			background: background,
			radius:     6,
			height:     menuRowHeight,
			padding:    inset{left: 8, right: 8},
		}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return t.Layout(gtx, t.text(13, colour).bold(on).clipped(), option.Label)
		})
	})
	if clicked {
		w.pickOption(menu, index)
	}
	return dims
}
