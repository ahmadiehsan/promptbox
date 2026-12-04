package ui

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	"promptbox/core"
)

const (
	titleBarHeight = unit.Dp(52)
	brandWidth     = unit.Dp(210)
	searchWidth    = unit.Dp(620)
)

func (w *Workspace) titleBar(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	height := gtx.Dp(titleBarHeight)
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = height, height
	fill(gtx, image.Pt(gtx.Constraints.Max.X, height), p.Surface, 0)

	// Each child is centred in the bar independently. Centring over the whole
	// height rather than the content box lands on the same pixel the browser
	// picks, because it rounds a half pixel down and this rounds it up.
	inset{left: 18, right: 16}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return row(16,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return centreY(gtx, height, w.brand)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return centreY(gtx, height, w.searchArea)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return centreY(gtx, height, w.windowControls)
			}),
		)(gtx)
	})
	bottom := op.Offset(image.Pt(0, height-gtx.Dp(1))).Push(gtx.Ops)
	fill(gtx, image.Pt(gtx.Constraints.Max.X, gtx.Dp(1)), p.Border, 0)
	bottom.Pop()
	return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, height)}
}

// brand is the mark and name, which together are the control that returns to
// the default view.
func (w *Workspace) brand(gtx layout.Context) (dims layout.Dimensions) {
	t := w.theme
	p := t.Palette
	home := w.clicks.at("home")
	if home.Clicked(gtx) {
		w.goHome()
	}
	// The control is pulled four pixels left of the bar's padding, so it takes
	// four pixels less of the row than its own width.
	width := gtx.Dp(brandWidth)
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
	offset := op.Offset(image.Pt(-gtx.Dp(4), 0)).Push(gtx.Ops)
	defer offset.Pop()
	defer func() { dims.Size.X = width - gtx.Dp(4) }()
	dims = pressArea(gtx, home, func(gtx layout.Context) layout.Dimensions {
		background := color.NRGBA{}
		if home.Hovered() {
			background = p.Hover
		}
		return surface{
			background: background,
			radius:     9,
			padding:    inset{top: 5, right: 8, bottom: 5, left: 4},
		}.layout(gtx, row(11,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return surface{background: p.Accent, radius: 7, width: 25, height: 25, centred: true}.layout(gtx,
					iconWidget(iconMark, p.OnAccent))
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(17, p.Text).bold(true).tracking(-0.015), "Promptbox")
			}),
		))
	})
	return dims
}

func (w *Workspace) windowControls(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	minimize := w.clicks.at("window-minimize")
	fullscreen := w.clicks.at("window-fullscreen")
	closeWindow := w.clicks.at("window-close")
	if minimize.Clicked(gtx) {
		w.window.Perform(system.ActionMinimize)
	}
	if fullscreen.Clicked(gtx) {
		w.toggleFullscreen()
	}
	if closeWindow.Clicked(gtx) {
		w.window.Perform(system.ActionClose)
	}
	icon := iconFullscreenEnter
	if w.fullscreen {
		icon = iconFullscreenExit
	}
	width := gtx.Dp(brandWidth)
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width

	button := func(click *widget.Clickable, icon Icon, danger bool) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			background, foreground := color.NRGBA{}, p.Text4
			if click.Hovered() {
				background, foreground = p.Hover, p.Text
				if danger {
					background, foreground = p.DangerSoft, p.Danger
				}
			}
			return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
				return surface{background: background, radius: 8, width: 30, height: 30, centred: true}.layout(gtx,
					iconWidget(icon, foreground))
			})
		}
	}
	return gapFlex{axis: layout.Horizontal, gap: 6, alignment: layout.Middle, spacing: layout.SpaceStart}.layout(gtx,
		rigid(button(minimize, iconMinimize, false)),
		rigid(button(fullscreen, icon, false)),
		rigid(button(closeWindow, iconClose, true)),
	)
}

// searchArea centres the search field, and hangs the result panel below it.
func (w *Workspace) searchArea(gtx layout.Context) layout.Dimensions {
	for {
		event, ok := w.search.editor.Update(gtx)
		if !ok {
			break
		}
		if _, changed := event.(widget.ChangeEvent); changed {
			w.runSearch()
		}
	}
	// Result clicks are read before the click-away check, so opening a result is
	// never mistaken for leaving the search.
	for _, result := range w.search.results {
		if w.search.rows.at("result-%d", result.Prompt.ID).Clicked(gtx) {
			w.openResult(gtx, result)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}
	}
	if w.search.field.Clicked(gtx) {
		w.search.focus(gtx)
	}
	focused := gtx.Focused(&w.search.editor)
	if w.search.wasFocused && !focused {
		w.search.end()
	}
	w.search.wasFocused = focused

	full := gtx.Constraints.Max.X
	width := gtx.Dp(searchWidth)
	if width > full {
		width = full
	}
	left := (full - width) / 2

	field := gtx
	field.Constraints.Min.X, field.Constraints.Max.X = width, width
	stack := op.Offset(image.Pt(left, 0)).Push(gtx.Ops)
	w.searchField(field)
	w.deferResults(field)
	stack.Pop()
	return layout.Dimensions{Size: image.Pt(full, gtx.Dp(fieldControl.height))}
}

func (w *Workspace) searchField(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	return w.search.field.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return w.fieldBox(gtx, fieldSpec{
			metrics:     fieldControl,
			editor:      &w.search.editor,
			background:  p.Surface,
			border:      p.Border,
			borderWidth: 1,
		}, func(gtx layout.Context) layout.Dimensions {
			return row(10,
				rigid(iconWidget(iconSearch, p.Muted2)),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					style := t.editorStyle(&w.search.editor, 14)
					style.Hint = "Search"
					return style.Layout(gtx)
				}),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return t.Kbd(gtx, "Ctrl+F", 12)
				}),
			)(gtx)
		})
	})
}

// deferResults draws the result panel over everything else, anchored below the
// field the way an absolutely positioned element is.
func (w *Workspace) deferResults(gtx layout.Context) {
	if !w.search.open {
		return
	}
	t := w.theme
	p := t.Palette
	query := w.search.editor.Text()
	results := w.search.results
	macro := op.Record(gtx.Ops)
	stack := op.Offset(image.Pt(0, gtx.Dp(40))).Push(gtx.Ops)
	gtx.Constraints.Max.Y = gtx.Dp(unit.Dp(420))
	body := func(gtx layout.Context) layout.Dimensions {
		if len(results) == 0 {
			return inset{top: 12, right: 10, bottom: 12, left: 10}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(14, p.Muted2), "No matches")
			})
		}
		return w.search.list.Layout(gtx, len(results), func(gtx layout.Context, index int) layout.Dimensions {
			return w.resultRow(gtx, results[index], query)
		})
	}
	shadow(gtx, image.Pt(gtx.Constraints.Max.X, gtx.Dp(unit.Dp(60))), 10, 12, 32, p.Shadow)
	surface{
		background:  p.Surface,
		border:      p.Border,
		borderWidth: 1,
		radius:      10,
		padding:     inset{top: 6, right: 6, bottom: 6, left: 6},
	}.layout(gtx, body)
	stack.Pop()
	op.Defer(gtx.Ops, macro.Stop())
}

func (w *Workspace) resultRow(gtx layout.Context, result core.SearchResult, query string) layout.Dimensions {
	t := w.theme
	p := t.Palette
	click := w.search.rows.at("result-%d", result.Prompt.ID)
	background := color.NRGBA{}
	if click.Hovered() {
		background = p.AccentSoft
	}
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return surface{
			background: background,
			radius:     8,
			padding:    inset{top: 9, right: 10, bottom: 9, left: 10},
		}.layout(gtx, column(0,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return t.marked(gtx, t.text(14, p.Text).bold(true), result.Prompt.Title, query)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return inset{top: 3}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return t.marked(gtx, t.text(12, p.Muted),
						result.Category.Name+" · "+matchLabel(result.Field)+": "+snippet(result.Value, query), query)
				})
			}),
		))
	})
}

func matchLabel(field core.MatchField) string {
	switch field {
	case core.MatchTitle:
		return "Title"
	case core.MatchCategory:
		return "Category"
	case core.MatchText:
		return "Text"
	case core.MatchVariable:
		return "Variable"
	}
	return ""
}

// snippet is the `.rm` line: forty characters either side of the match, with
// the whitespace between them collapsed.
func snippet(text, query string) string {
	at := strings.Index(strings.ToLower(text), strings.ToLower(query))
	if at < 0 {
		return text
	}
	start := max(0, at-40)
	end := min(len(text), at+len(query)+40)
	middle := strings.Join(strings.Fields(text[start:end]), " ")
	prefix, suffix := "", ""
	if start > 0 {
		prefix = "… "
	}
	if end < len(text) {
		suffix = " …"
	}
	return prefix + middle + suffix
}
