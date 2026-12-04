package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"promptbox/core"
)

const promptColumnWidth = unit.Dp(348)

func (w *Workspace) promptColumn(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	width := gtx.Dp(promptColumnWidth)
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width

	edge := op.Offset(image.Pt(width-gtx.Dp(1), 0)).Push(gtx.Ops)
	fill(gtx, image.Pt(gtx.Dp(1), gtx.Constraints.Max.Y), p.Border, 0)
	edge.Pop()
	// The border is part of the column's width, so the content stops short of it.
	gtx.Constraints.Min.X = width - gtx.Dp(1)
	gtx.Constraints.Max.X = width - gtx.Dp(1)

	category, ok := w.openedCategory()
	if !ok {
		return layout.Dimensions{Size: image.Pt(width, gtx.Constraints.Max.Y)}
	}
	inset{top: 20, right: 18, left: 18}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return w.categoryHeader(gtx, category)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return inset{top: 16}.layout(gtx, w.promptRows)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return w.promptColumnFooter(gtx, category)
			}),
		)
	})
	return layout.Dimensions{Size: image.Pt(width, gtx.Constraints.Max.Y)}
}

// categoryHeader is the compact strip above the prompt list: the category's
// name, editable in place, its prompt count, Add Prompt, and Close.
func (w *Workspace) categoryHeader(gtx layout.Context, category core.Category) layout.Dimensions {
	t := w.theme
	p := t.Palette
	add := w.clicks.at("add-prompt")
	closeCategory := w.clicks.at("close-category")
	if add.Clicked(gtx) {
		w.startNewPrompt()
	}
	if closeCategory.Clicked(gtx) {
		w.commitEdit()
		w.closeCategory()
	}
	key := EditKey{Kind: EditCategoryTitle, ID: category.ID}
	return gapFlex{axis: layout.Horizontal, gap: 8, alignment: layout.Start}.layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return column(0,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return w.headingValue(gtx, key, category.Name, 20)
				}),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return inset{top: 5}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return t.Layout(gtx, t.text(13, p.Muted), promptCountLabel(category.PromptCount))
					})
				}),
			)(gtx)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Button(gtx, Button{Icon: &iconPlus16, IconOnly: true, Click: add})
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Button(gtx, Button{Icon: &iconClose, IconOnly: true, Click: closeCategory})
		}),
	)
}

var iconPlus16 = iconPlus.sized(16)

func promptCountLabel(count int) string {
	if count == 1 {
		return "1 prompt"
	}
	return fmt.Sprintf("%d prompts", count)
}

// promptRows is the `.promptlist`: the category's prompts, oldest first, and
// the row a new prompt is typed into.
func (w *Workspace) promptRows(gtx layout.Context) layout.Dimensions {
	rows := make([]layout.Widget, 0, len(w.prompts)+2)
	if len(w.prompts) == 0 && !w.newPrompt {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return inset{top: 2, right: 12, bottom: 10, left: 12}.layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					return w.theme.Layout(gtx, w.theme.text(14, w.theme.Palette.Muted2), "No prompts yet")
				})
		})
	}
	for i, prompt := range w.prompts {
		top := unit.Dp(0)
		if i > 0 {
			top = 2
		}
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return inset{top: top}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return w.promptRow(gtx, prompt)
			})
		})
	}
	if w.newPrompt {
		rows = append(rows, w.newPromptRow)
	}
	return w.promptList.Layout(gtx, len(rows), func(gtx layout.Context, index int) layout.Dimensions {
		return rows[index](gtx)
	})
}

func (w *Workspace) promptRow(gtx layout.Context, prompt core.Prompt) layout.Dimensions {
	t := w.theme
	p := t.Palette
	click := w.clicks.at("prompt-%d", prompt.ID)
	if click.Clicked(gtx) {
		w.openPrompt(prompt.ID)
	}
	selected := prompt.ID == w.promptID

	background, label, marker := color.NRGBA{}, p.Text2, p.Muted
	if click.Hovered() {
		background = p.Hover
	}
	if selected {
		background, label, marker = p.AccentSoft, p.Accent2, p.Accent
	}
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return surface{
			background: background,
			radius:     8,
			padding:    inset{top: 9, right: 12, bottom: 9, left: 12},
		}.layout(gtx, row(11,
			rigid(iconWidget(iconPrompt, marker)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(14, label).bold(selected).clipped(), prompt.Title)
			}),
		))
	})
}

// newPromptRow is the inline input appended to the list for a new prompt.
func (w *Workspace) newPromptRow(gtx layout.Context) layout.Dimensions {
	p := w.theme.Palette
	return inset{top: 4, right: 12, bottom: 8, left: 12}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return w.textField(gtx, textFieldSpec{
			editor:      &w.edit.editor,
			anchor:      "focus-new-prompt",
			hint:        "Prompt",
			size:        14,
			metrics:     fieldControl,
			background:  p.Surface,
			border:      p.AccentBorder,
			borderWidth: 1,
		})
	})
}

func (w *Workspace) promptColumnFooter(gtx layout.Context, category core.Category) layout.Dimensions {
	t := w.theme
	p := t.Palette
	click := w.clicks.at("trash-category")
	if click.Clicked(gtx) {
		w.commitEdit()
		if !w.fail(ignoreValue(w.store.TrashCategory(category.ID))) {
			w.closeCategory()
			w.reload()
		}
	}
	return column(0,
		rigid(hline(p.Border3)),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return inset{top: 12, bottom: 14}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return row(0,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Button(gtx, Button{
							Kind:  buttonDanger,
							Icon:  &iconTrash,
							Label: "Trash category",
							Click: click,
						})
					}),
					grow(),
				)(gtx)
			})
		}),
	)(gtx)
}
