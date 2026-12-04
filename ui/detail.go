package ui

import (
	"image/color"
	"io"
	"strings"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	"promptbox/core"
)

const copyConfirmation = 1400 * time.Millisecond

func (w *Workspace) copyText(gtx layout.Context, text string) {
	gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
	w.copied = true
	w.copiedUntil = gtx.Now.Add(copyConfirmation)
	gtx.Execute(op.InvalidateCmd{At: w.copiedUntil})
}

// value draws text that becomes an input in the space it already occupied.
func (w *Workspace) value(gtx layout.Context, key EditKey, text, blank string) layout.Dimensions {
	p := w.theme.Palette
	background := p.Surface
	click := w.clicks.at("edit-%s-%d", key.Kind, key.ID)
	if click.Hovered() {
		background = p.Hover2
	}
	return w.shownField(gtx, shownFieldSpec{
		key:         key,
		text:        text,
		blank:       blank,
		size:        13,
		metrics:     fieldCompact,
		background:  background,
		border:      p.Border2,
		borderWidth: 1,
	})
}

// headingValue is an `h1` that turns into a `.titleinput` of the same type.
func (w *Workspace) headingValue(gtx layout.Context, key EditKey, title string, size unit.Sp) layout.Dimensions {
	p := w.theme.Palette
	background := color.NRGBA{}
	click := w.clicks.at("edit-%s-%d", key.Kind, key.ID)
	if click.Hovered() {
		background = p.Hover
	}
	if w.matchHighlighted(gtx, key) {
		background = p.Mark
	}
	return w.shownField(gtx, shownFieldSpec{
		key:        key,
		text:       title,
		size:       size,
		bold:       true,
		flush:      true,
		metrics:    fieldTitle,
		background: background,
	})
}

func (w *Workspace) matchHighlighted(gtx layout.Context, key EditKey) bool {
	switch key.Kind {
	case EditCategoryTitle:
		return w.highlight.on(gtx.Now, core.MatchCategory, 0)
	case EditPromptTitle:
		return w.highlight.on(gtx.Now, core.MatchTitle, 0)
	}
	return false
}

func (w *Workspace) layoutDetail(gtx layout.Context) layout.Dimensions {
	if w.detail == nil {
		return layout.Dimensions{}
	}
	prompt := *w.detail
	w.ensureFills(gtx)
	fold := w.clicks.at("toggle-variables")
	if len(prompt.Variables) > 0 && fold.Clicked(gtx) {
		w.toggleVariables()
	}
	variablesOpen := w.variablesOpen
	height := w.textHeight(gtx, prompt, variablesOpen)
	blocks := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions { return w.detailHeader(gtx, prompt) },
		func(gtx layout.Context) layout.Dimensions {
			return inset{top: 18}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return w.textBlock(gtx, prompt, height)
			})
		},
	}
	if len(prompt.Variables) > 0 {
		blocks = append(blocks,
			func(gtx layout.Context) layout.Dimensions {
				return inset{top: 18}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return w.variablesBlock(gtx, prompt, variablesOpen, fold)
				})
			},
			func(gtx layout.Context) layout.Dimensions {
				return inset{top: 18}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return w.fillBlock(gtx, prompt)
				})
			},
		)
	}
	blocks = append(blocks, func(gtx layout.Context) layout.Dimensions {
		return inset{top: 12}.layout(gtx, w.copyRow)
	})
	return inset{top: 20, right: 26, left: 26}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return w.detailList.Layout(gtx, len(blocks), func(gtx layout.Context, index int) layout.Dimensions {
					return blocks[index](gtx)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return w.detailFooter(gtx, prompt)
			}),
		)
	})
}

func (w *Workspace) detailHeader(gtx layout.Context, prompt core.Prompt) layout.Dimensions {
	t := w.theme
	closePrompt := w.clicks.at("close-prompt")
	if closePrompt.Clicked(gtx) {
		w.commitEdit()
		w.closePrompt()
	}
	return gapFlex{axis: layout.Horizontal, gap: 10, alignment: layout.Start}.layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return w.headingValue(gtx, EditKey{Kind: EditPromptTitle, ID: prompt.ID}, prompt.Title, 22)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Button(gtx, Button{Icon: &iconClose, IconOnly: true, Click: closePrompt})
		}),
	)
}

// block is a section of the detail panel with a heading on a rule.
func (w *Workspace) block(gtx layout.Context, head string, body layout.Widget) layout.Dimensions {
	return w.blockFrame(gtx, func(gtx layout.Context) layout.Dimensions {
		return w.sectionHead(gtx, head, "", spacerWidget())
	}, body)
}

func (w *Workspace) blockFrame(gtx layout.Context, head, body layout.Widget) layout.Dimensions {
	p := w.theme.Palette
	return surface{
		background:  p.Surface,
		border:      p.Border3,
		borderWidth: 1,
		radius:      10,
		padding:     inset{top: 10 - 1, right: 12 - 1, bottom: 12 - 1, left: 12 - 1},
	}.layout(gtx, column(0,
		rigid(head),
		rigid(body),
	))
}

// foldFrame is a block with no body: the heading alone, centred in the box.
func (w *Workspace) foldFrame(gtx layout.Context, head layout.Widget) layout.Dimensions {
	p := w.theme.Palette
	return surface{
		background:  p.Surface,
		border:      p.Border3,
		borderWidth: 1,
		radius:      10,
		padding:     inset{top: 10 - 1, right: 12 - 1, bottom: 10 - 1, left: 12 - 1},
	}.layout(gtx, head)
}

// textHeight is the share of the panel the text gets: everything the title,
// the variable blocks, Copy and the trash footer do not use, with a floor so a
// crowded panel scrolls instead of squeezing the text away.
const (
	detailHeadHeight  = 32
	detailBlockGap    = 18
	detailBlockEdge   = 22
	detailBlockHead   = 34
	detailFoldEdge    = 20
	detailFoldHead    = 21
	detailCopyGap     = 12
	detailCopyHeight  = 32
	detailFooter      = 59
	detailTop         = 20
	textEditorEdge    = 18
	variableRowHeight = 28
	variableRowGap    = 8
	fillRowHeight     = 32
	fillRowGap        = 8
	textFloor         = 180
)

func (w *Workspace) textHeight(gtx layout.Context, prompt core.Prompt, variablesOpen bool) int {
	list := gtx.Constraints.Max.Y - gtx.Dp(detailTop) - gtx.Dp(detailFooter)
	used := detailHeadHeight + detailBlockGap + detailBlockEdge + detailBlockHead +
		textEditorEdge + detailCopyGap + detailCopyHeight
	if count := len(prompt.Variables); count > 0 {
		used += detailBlockGap
		if variablesOpen {
			used += detailBlockEdge + detailBlockHead +
				count*variableRowHeight + (count-1)*variableRowGap
		} else {
			used += detailFoldEdge + detailFoldHead
		}
		rows := w.fillRows(gtx, count)
		used += detailBlockGap + detailBlockEdge + detailBlockHead +
			rows*fillRowHeight + (rows-1)*fillRowGap
	}
	return max(gtx.Dp(textFloor), list-used)
}

// fillRows is how many lines the fill grid takes at the current width, the
// same division autoFit makes.
func (w *Workspace) fillRows(gtx layout.Context, count int) int {
	track, gap := gtx.Dp(unit.Dp(280)), gtx.Dp(unit.Dp(18))
	content := gtx.Constraints.Max.X - gtx.Dp(2*26) - gtx.Dp(2*11) - gtx.Dp(2)
	columns := (content + gap) / (track + gap)
	columns = max(1, min(columns, count))
	return (count + columns - 1) / columns
}

func (w *Workspace) textBlock(gtx layout.Context, prompt core.Prompt, height int) layout.Dimensions {
	t := w.theme
	p := t.Palette
	for {
		event, ok := w.text.Update(gtx)
		if !ok {
			break
		}
		if _, changed := event.(widget.ChangeEvent); changed {
			w.textFocused = gtx.Focused(&w.text)
			w.textPromptID = prompt.ID
			if w.text.Text() != prompt.Text {
				w.fail(ignoreValue(w.store.SetPromptText(prompt.ID, w.text.Text())))
				w.reload()
			}
		}
	}
	focused := gtx.Focused(&w.text)
	w.textFocused = focused
	w.textPromptID = prompt.ID

	background := color.NRGBA{}
	if !focused && w.highlight.on(gtx.Now, core.MatchText, 0) {
		background = p.Mark
	}
	return w.block(gtx, "Prompt", func(gtx layout.Context) layout.Dimensions {
		return w.fieldBox(gtx, fieldSpec{
			metrics:     fieldArea,
			editor:      &w.text,
			anchor:      "focus-prompt-text",
			live:        true,
			background:  background,
			border:      p.Border2,
			borderWidth: 1,
		}, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = height
			style := t.editorStyle(&w.text, 13)
			style.Font.Typeface = faceMono
			style.Hint = "Write the prompt. Use {{name}} for a variable."
			style.LineHeight = unit.Sp(13 * 1.6)
			return style.Layout(gtx)
		})
	})
}

// sectionHead is the `.sh` and `.k` rule: a small uppercase label on a rule,
// with an optional count and control on the right.
func (w *Workspace) sectionHead(gtx layout.Context, label, count string, trailing layout.Widget) layout.Dimensions {
	t := w.theme
	return column(0,
		rigid(func(gtx layout.Context) layout.Dimensions {
			return w.sectionLabel(gtx, label, count, trailing)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return inset{top: 8}.layout(gtx, hline(t.Palette.Border3))
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Spacer{Height: 4}.Layout(gtx)
		}),
	)(gtx)
}

func (w *Workspace) sectionLabel(gtx layout.Context, label, count string, trailing layout.Widget) layout.Dimensions {
	t := w.theme
	p := t.Palette
	// The label's own box is 30 tall, of which 8 is padding under the text and 1
	// is the rule beneath it.
	return centreY(gtx, gtx.Dp(unit.Dp(30-8-1)), row(8,
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Layout(gtx, t.text(12, p.Text4).bold(true).tracking(0.05), strings.ToUpper(label))
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			if count == "" {
				return layout.Dimensions{}
			}
			return t.Layout(gtx, t.text(12, p.Faint).tracking(0.05), count)
		}),
		grow(),
		rigid(trailing),
	))
}

// autoFit lays cells out the way `repeat(auto-fit, minmax(track, 1fr))` does:
// as many equal columns as fit at the minimum track width.
func autoFit(gtx layout.Context, track, columnGap, rowGap unit.Dp, cells []layout.Widget) layout.Dimensions {
	if len(cells) == 0 {
		return layout.Dimensions{}
	}
	gapPx := gtx.Dp(columnGap)
	columns := (gtx.Constraints.Max.X + gapPx) / (gtx.Dp(track) + gapPx)
	if columns < 1 {
		columns = 1
	}
	if columns > len(cells) {
		columns = len(cells)
	}
	rows := make([]layout.FlexChild, 0, (len(cells)+columns-1)/columns)
	for start := 0; start < len(cells); start += columns {
		end := min(start+columns, len(cells))
		line := cells[start:end]
		rows = append(rows, rigid(func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, 0, columns)
			for _, cell := range line {
				children = append(children, layout.Flexed(1, cell))
			}
			for i := len(line); i < columns; i++ {
				children = append(children, layout.Flexed(1, spacerWidget()))
			}
			return gapFlex{axis: layout.Horizontal, gap: columnGap, alignment: layout.Start}.layout(gtx, children...)
		}))
	}
	return column(rowGap, rows...)(gtx)
}

func (w *Workspace) detailFooter(gtx layout.Context, prompt core.Prompt) layout.Dimensions {
	t := w.theme
	p := t.Palette
	trash := w.clicks.at("trash-prompt")
	if trash.Clicked(gtx) {
		w.commitEdit()
		if !w.fail(ignoreValue(w.store.TrashPrompt(prompt.ID))) {
			w.closePrompt()
			w.reload()
		}
	}
	return column(0,
		rigid(hline(p.Border3)),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return inset{top: 12, bottom: 14}.layout(gtx, row(10,
				rigid(func(gtx layout.Context) layout.Dimensions {
					return t.Button(gtx, Button{
						Kind:  buttonDanger,
						Icon:  &iconTrash,
						Label: "Trash prompt",
						Click: trash,
					})
				}),
				grow(),
			))
		}),
	)(gtx)
}
