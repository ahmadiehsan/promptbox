package ui

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"time"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"promptbox/core"
)

func timeNow() time.Time { return time.Now() }

func Run(databasePath string) {
	if databasePath == "" {
		path, err := core.DatabasePath()
		if err != nil {
			fatal(err)
			return
		}
		databasePath = path
	}
	store, err := core.Open(databasePath)
	if err != nil {
		fatal(err)
		return
	}
	configPath, err := core.ConfigPath()
	if err != nil {
		fatal(errors.Join(err, store.Close()))
		return
	}

	go func() {
		window := new(app.Window)
		window.Option(
			app.Title("Promptbox"),
			app.Size(unit.Dp(1280), unit.Dp(800)),
			app.MinSize(unit.Dp(720), unit.Dp(480)),
			app.Decorated(false),
		)
		err := loop(window, store, configPath)
		if _, cleanupErr := store.CleanupTrash(core.TrashLifetime); err == nil {
			err = cleanupErr
		}
		if closeErr := store.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "promptbox:", err)
	os.Exit(1)
}

func loop(window *app.Window, store *core.Store, configPath string) error {
	w := newWorkspace(store, window, configPath)
	w.watchSystemTheme()
	var ops op.Ops
	for {
		switch event := window.Event().(type) {
		case app.DestroyEvent:
			return event.Err
		case app.ConfigEvent:
			// A window that regains focus re-reads everything, because an agent
			// may have written to the same database in the meantime.
			if event.Config.Focused && !w.isFocused() {
				w.reload()
			}
			w.setFocused(event.Config.Focused)
		case app.FrameEvent:
			gtx := app.NewContext(&ops, event)
			w.layout(gtx)
			event.Frame(gtx.Ops)
		}
	}
}

// layout draws the `.app` element: a column of the title bar over the main row,
// on the surface colour.
func (w *Workspace) layout(gtx layout.Context) layout.Dimensions {
	if w.themeIsStale() {
		w.applyTheme()
	}
	// Every size here is a device-independent pixel, so text scales with the
	// window like everything else rather than with the desktop's font scale.
	gtx.Metric.PxPerSp = gtx.Metric.PxPerDp
	t := w.theme
	paintBackground(gtx, t.Palette.Surface)
	w.shortcuts(gtx)
	w.applyPendingFocus(gtx)
	w.handleEditing(gtx)
	w.handleTabs(gtx)
	w.deferEditCatcher(gtx)
	w.deferCatcher(gtx)

	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(w.titleBar),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(w.sidebar),
				layout.Flexed(1, w.mainArea),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return t.errorBanner(gtx, &w.banner)
		}),
	)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	area := clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops)
	event.Op(gtx.Ops, &w.editCatcher)
	area.Pop()
	pass.Pop()
	if w.dirty || w.interacting() {
		w.dirty = false
		gtx.Execute(op.InvalidateCmd{})
	}
	return dims
}

// mainArea lays out the view by its visibility rules: the prompt column shows
// while a category is open, the detail panel while a prompt is, and the empty
// state stands in for the detail panel whenever no prompt is open.
func (w *Workspace) mainArea(gtx layout.Context) layout.Dimensions {
	switch w.view {
	case viewTrash:
		return w.trashView(gtx)
	case viewSettings:
		return w.settingsView(gtx)
	}
	children := []layout.FlexChild{}
	if w.categoryID != 0 {
		children = append(children, layout.Rigid(w.promptColumn))
	}
	if w.detail != nil {
		children = append(children, layout.Flexed(1, w.layoutDetail))
	} else {
		children = append(children, layout.Flexed(1, w.emptyState))
	}
	return layout.Flex{}.Layout(gtx, children...)
}

// emptyState says what to do next, with the gesture or shortcut that does it.
func (w *Workspace) emptyState(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	title := "No category open"
	hints := [][2]string{
		{"Open a category", "Click a category"},
		{"New category", "+"},
		{"Search", "Ctrl+F"},
	}
	if w.categoryID != 0 {
		title = "No prompt open"
		hints = [][2]string{
			{"Open a prompt", "Click a prompt"},
			{"New prompt", "Ctrl+N"},
			{"Search", "Ctrl+F"},
			{"Close category", "Esc"},
		}
	}
	width := w.hintsWidth(gtx, hints)
	return centre(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
		children := make([]layout.FlexChild, 0, len(hints))
		for _, hint := range hints {
			children = append(children, rigid(func(gtx layout.Context) layout.Dimensions {
				// The row is `justify-content: space-between`, so the label and
				// the chip sit on the two edges with the slack between them.
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
				return gapFlex{axis: layout.Horizontal, alignment: layout.Middle,
					spacing: layout.SpaceBetween}.layout(gtx,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Layout(gtx, t.text(13, p.Muted2), hint[0])
					}),
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Kbd(gtx, hint[1], 11)
					}),
				)
			}))
		}
		return column(16,
			rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
				return centreX(gtx, func(gtx layout.Context) layout.Dimensions {
					return t.Layout(gtx, t.text(15, p.Muted).bold(true), title)
				})
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = width
				return column(8, children...)(gtx)
			}),
		)(gtx)
	})
}

// hintsWidth sizes the hint list to its widest row, the way a shrink-to-fit
// flex column does.
func (w *Workspace) hintsWidth(gtx layout.Context, hints [][2]string) int {
	t := w.theme
	widest := 0
	for _, hint := range hints {
		label := t.measure(gtx, t.text(13, t.Palette.Muted2), hint[0])
		key := t.measureWidget(gtx, func(gtx layout.Context) layout.Dimensions {
			return t.Kbd(gtx, hint[1], 11)
		})
		if total := label + key + gtx.Dp(22); total > widest {
			widest = total
		}
	}
	return widest
}

func (w *Workspace) applyPendingFocus(gtx layout.Context) {
	if !w.pendingFocus.active() {
		return
	}
	key := w.pendingFocus
	w.pendingFocus = EditKey{}
	value := w.valueFor(key)
	if key.Kind == EditNewPrompt || key.Kind == EditNewCategory {
		value = ""
	}
	w.edit.start(gtx, key, value)
}

func (w *Workspace) handleEditing(gtx layout.Context) {
	switch w.edit.poll(gtx) {
	case editCancelled:
		w.cancelEdit()
	case editCommitted:
		w.commitEdit()
	case editSubmitted:
		w.continueList(gtx)
	}
}

func paintBackground(gtx layout.Context, c color.NRGBA) {
	fill(gtx, image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y), c, 0)
}
