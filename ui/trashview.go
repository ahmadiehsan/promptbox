package ui

import (
	"image/color"
	"strings"

	"gioui.org/layout"

	"promptbox/core"
)

// panelView is the shell the Trash and Settings views share: a heading with a
// close control, over the view's own body.
func (w *Workspace) panelView(gtx layout.Context, title string, closeClick string, body layout.Widget) layout.Dimensions {
	t := w.theme
	p := t.Palette
	closeButton := w.clicks.at("%s", closeClick)
	if closeButton.Clicked(gtx) {
		w.openView(viewWorkspace)
	}
	return inset{top: 20, right: 26, left: 26}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return column(0,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return row(10,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return t.Layout(gtx, t.text(20, p.Text).bold(true).tracking(-0.02), title)
					}),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Button(gtx, Button{Icon: &iconClose, IconOnly: true, Click: closeButton})
					}),
				)(gtx)
			}),
			rigid(body),
		)(gtx)
	})
}

func (w *Workspace) trashView(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	selection := w.selectedTrash()
	empty := w.clicks.at("empty-trash")
	restore := w.clicks.at("restore-trash")
	remove := w.clicks.at("delete-trash")

	if empty.Clicked(gtx) {
		w.popover.openConfirm("empty-trash", "Permanently delete everything in Trash?", "Empty Trash", func() {
			if !w.fail(w.store.EmptyTrash()) {
				w.trashSelection = map[core.RecordRef]bool{}
				w.reload()
			}
		})
	}
	if restore.Clicked(gtx) {
		if !w.fail(w.store.Restore(selection)) {
			w.trashSelection = map[core.RecordRef]bool{}
			w.reload()
		}
	}
	if remove.Clicked(gtx) {
		w.popover.openConfirm("delete-trash", "Permanently delete?", "Delete", func() {
			if !w.fail(w.store.PermanentlyDelete(selection)) {
				w.trashSelection = map[core.RecordRef]bool{}
				w.reload()
			}
		})
	}

	return w.panelView(gtx, "Trash", "close-trash", func(gtx layout.Context) layout.Dimensions {
		return column(0,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return inset{top: 14}.layout(gtx, row(8,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Button(gtx, Button{
							Icon:     &iconRestore,
							Label:    "Restore",
							Disabled: !w.canRestore(selection),
							Click:    restore,
						})
					}),
					rigid(func(gtx layout.Context) layout.Dimensions {
						dims := t.Button(gtx, Button{
							Kind:     buttonDanger,
							Icon:     &iconTrash,
							Label:    "Delete",
							Disabled: len(selection) == 0,
							Click:    remove,
						})
						w.deferPopoverAt(gtx, "delete-trash")
						return dims
					}),
					grow(),
					rigid(func(gtx layout.Context) layout.Dimensions {
						dims := t.Button(gtx, Button{
							Kind:     buttonDanger,
							Label:    "Empty Trash",
							Disabled: len(w.trash) == 0,
							Click:    empty,
						})
						w.deferPopoverAt(gtx, "empty-trash")
						return dims
					}),
				))
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return inset{top: 12}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if len(w.trash) == 0 {
						return inset{top: 12, right: 10, bottom: 12, left: 10}.layout(gtx,
							func(gtx layout.Context) layout.Dimensions {
								return t.Layout(gtx, t.text(14, p.Muted2), "Trash is empty")
							})
					}
					return w.trashList.Layout(gtx, len(w.trash), func(gtx layout.Context, index int) layout.Dimensions {
						return w.trashRow(gtx, w.trash[index])
					})
				})
			}),
		)(gtx)
	})
}

func (w *Workspace) trashRow(gtx layout.Context, item core.TrashItem) layout.Dimensions {
	t := w.theme
	p := t.Palette
	click := w.clicks.at("trash-row-%s-%d", item.Type, item.ID)
	box := w.clicks.at("trash-box-%s-%d", item.Type, item.ID)
	if click.Clicked(gtx) || box.Clicked(gtx) {
		w.trashSelection[item.Ref()] = !w.trashSelection[item.Ref()]
	}
	selected := w.trashSelection[item.Ref()]
	icon := iconPrompt
	if item.Type == core.TypeCategory {
		icon = iconFolder
	}
	background := color.NRGBA{}
	switch {
	case selected:
		background = p.AccentSoft
	case click.Hovered():
		background = p.Hover2
	}
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return surface{
			background: background,
			radius:     8,
			padding:    inset{top: 9, right: 12, bottom: 9, left: 12},
		}.layout(gtx, row(11,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return t.Checkbox(gtx, box, selected)
			}),
			rigid(iconWidget(icon, p.Muted2)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(14, p.Text).clipped(), item.Label)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(12, p.Muted2), trashRowContext(item))
			}),
		))
	})
}

// trashRowContext is the `.where` column: where the entry came from, and why it
// cannot go back when it cannot.
func trashRowContext(item core.TrashItem) string {
	parts := []string{"Category"}
	if item.Type != core.TypeCategory {
		parts = []string{"Prompt · " + item.CategoryName}
	}
	if !item.Restorable {
		parts = append(parts, item.Blocked)
	}
	return strings.Join(parts, " · ")
}

func (w *Workspace) selectedTrash() []core.RecordRef {
	selection := []core.RecordRef{}
	for _, item := range w.trash {
		if w.trashSelection[item.Ref()] {
			selection = append(selection, item.Ref())
		}
	}
	return selection
}

func (w *Workspace) canRestore(selection []core.RecordRef) bool {
	if len(selection) == 0 {
		return false
	}
	blocked := map[core.RecordRef]bool{}
	for _, item := range w.trash {
		blocked[item.Ref()] = !item.Restorable
	}
	for _, ref := range selection {
		if blocked[ref] {
			return false
		}
	}
	return true
}
