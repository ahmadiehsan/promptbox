package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

const sidebarWidth = unit.Dp(268)

func (w *Workspace) sidebar(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	width := gtx.Dp(sidebarWidth)
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
	fill(gtx, image.Pt(width, gtx.Constraints.Max.Y), p.Sidebar, 0)

	edge := op.Offset(image.Pt(width-gtx.Dp(1), 0)).Push(gtx.Ops)
	fill(gtx, image.Pt(gtx.Dp(1), gtx.Constraints.Max.Y), p.Border, 0)
	edge.Pop()
	// The border is part of the column's width, so the content stops short of it.
	gtx.Constraints.Min.X = width - gtx.Dp(1)
	gtx.Constraints.Max.X = width - gtx.Dp(1)

	newCategory := w.clicks.at("new-category")
	if newCategory.Clicked(gtx) {
		w.startNewCategory(gtx)
	}
	inset{top: 20, right: 16, left: 16}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return inset{bottom: 12, left: 4, right: 4}.layout(gtx, row(4,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return t.Layout(gtx, t.text(16, p.Text).bold(true).tracking(-0.01), "Categories")
					}),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.IconButton(gtx, newCategory, iconPlus.sized(18), false)
					}),
				))
			}),
			layout.Flexed(1, w.categoryRows),
			layout.Rigid(w.sidebarFooter),
		)
	})
	return layout.Dimensions{Size: image.Pt(width, gtx.Constraints.Max.Y)}
}

func (w *Workspace) categoryRows(gtx layout.Context) layout.Dimensions {
	rows := len(w.categories)
	if w.newCategory {
		rows++
	}
	return inset{bottom: 12}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return w.categoryList.Layout(gtx, rows, func(gtx layout.Context, index int) layout.Dimensions {
			top := unit.Dp(0)
			if index > 0 {
				top = 4
			}
			return inset{top: top}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if w.newCategory && index == 0 {
					return w.newCategoryRow(gtx)
				}
				if w.newCategory {
					index--
				}
				return w.categoryRow(gtx, index)
			})
		})
	})
}

func (w *Workspace) categoryRow(gtx layout.Context, index int) layout.Dimensions {
	t := w.theme
	p := t.Palette
	category := w.categories[index]
	click := w.clicks.at("category-%d", category.ID)
	if click.Clicked(gtx) {
		w.openCategory(category.ID)
	}
	active := category.ID == w.categoryID && w.view == viewWorkspace

	background, label, marker := color.NRGBA{}, p.Text2, p.Muted
	if click.Hovered() {
		background = p.Hover
	}
	if active {
		background, label, marker = p.AccentSoft, p.Accent2, p.Accent
	}
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		dims := surface{
			background: background,
			radius:     8,
			height:     40,
			padding:    inset{left: 12, right: 12},
		}.layout(gtx, row(11,
			rigid(iconWidget(iconFolder, marker)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(14, label).bold(active).clipped(), category.Name)
			}),
		))
		if active {
			w.activeMarker(gtx, dims.Size)
		}
		return dims
	})
}

// activeMarker draws the bar that marks an open category: it sits in the
// sidebar's padding and so falls outside the scrolling list that clips it.
func (w *Workspace) activeMarker(gtx layout.Context, size image.Point) {
	stack := op.Offset(image.Pt(-gtx.Dp(16), gtx.Dp(4))).Push(gtx.Ops)
	shape := clipRight(gtx, image.Pt(gtx.Dp(3), size.Y-gtx.Dp(8)), gtx.Dp(3))
	paintColor(gtx, w.theme.Palette.Accent)
	shape.Pop()
	stack.Pop()
}

func (w *Workspace) newCategoryRow(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	return surface{radius: 8, height: 40, padding: inset{left: 12, right: 12}}.layout(gtx, row(11,
		rigid(iconWidget(iconFolder, p.Muted)),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return w.rowInput(gtx, "Category")
		}),
	))
}

// rowInput is the `.rowinput` a new category is typed into.
func (w *Workspace) rowInput(gtx layout.Context, hint string) layout.Dimensions {
	p := w.theme.Palette
	return w.textField(gtx, textFieldSpec{
		editor:      &w.edit.editor,
		anchor:      "focus-new-category",
		hint:        hint,
		size:        14,
		metrics:     fieldCompact,
		background:  p.Surface,
		border:      p.AccentBorder,
		borderWidth: 1,
	})
}

func (w *Workspace) sidebarFooter(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	trash := w.clicks.at("open-trash")
	settings := w.clicks.at("open-settings")
	if trash.Clicked(gtx) {
		w.toggleView(viewTrash)
	}
	if settings.Clicked(gtx) {
		w.toggleView(viewSettings)
	}
	trashCount := ""
	if w.trashCount > 0 {
		trashCount = fmt.Sprint(w.trashCount)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(hline(p.Border3)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return inset{top: 10, bottom: 14}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				// The footer is a two column grid of equal tracks.
				return gapFlex{axis: layout.Horizontal, gap: 4}.layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return w.sideRow(gtx, trash, "Trash", trashCount, w.view == viewTrash)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return w.sideRow(gtx, settings, "Settings", w.config.Theme.Label(), w.view == viewSettings)
					}),
				)
			})
		}),
	)
}

func (w *Workspace) sideRow(gtx layout.Context, click *widget.Clickable, label, state string, active bool) layout.Dimensions {
	t := w.theme
	p := t.Palette
	background, text := color.NRGBA{}, p.Text2
	stateColor := p.Muted2
	if click.Hovered() {
		background = p.Hover
	}
	if active {
		background, text, stateColor = p.AccentSoft, p.Accent2, p.Accent
	}
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return surface{
			background: background,
			radius:     8,
			height:     36,
			padding:    inset{left: 6, right: 6},
		}.layout(gtx, row(6,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(12.5, text).bold(active).clipped(), label)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				if state == "" {
					return layout.Dimensions{}
				}
				return t.Layout(gtx, t.text(11.5, stateColor), state)
			}),
		))
	})
}
