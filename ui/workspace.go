package ui

import (
	"fmt"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"

	"promptbox/core"
)

type view int

const (
	viewWorkspace view = iota
	viewTrash
	viewSettings
)

const highlightLife = 3 * time.Second

type highlight struct {
	field core.MatchField
	id    int64
	until time.Time
}

func (h highlight) live(now time.Time) bool { return h.field != "" && now.Before(h.until) }

func (h highlight) on(now time.Time, field core.MatchField, id int64) bool {
	return h.live(now) && h.field == field && h.id == id
}

// fillState is what the user has typed into the fill fields. It is UI state:
// it is never stored, exported or searched, and it resets when another prompt
// or category is opened.
type fillState struct {
	values  map[string]string
	editors map[string]*widget.Editor
}

func (f *fillState) reset() {
	f.values = map[string]string{}
	f.editors = map[string]*widget.Editor{}
}

func (f *fillState) editor(name string) *widget.Editor {
	if f.editors == nil {
		f.editors = map[string]*widget.Editor{}
	}
	editor, ok := f.editors[name]
	if !ok {
		editor = new(widget.Editor)
		editor.SingleLine = true
		editor.Submit = true
		f.editors[name] = editor
	}
	return editor
}

// The two tags are distinct types because zero-size fields can share an
// address, and two equal event tags would read each other's presses.
type editCatcherTag struct{}
type editBoxTag struct{}

type Workspace struct {
	store      *core.Store
	window     *app.Window
	theme      *Theme
	configPath string
	config     core.Config
	fullscreen bool

	categories []core.Category
	prompts    []core.Prompt
	detail     *core.Prompt
	trash      []core.TrashItem
	trashCount int

	view       view
	categoryID int64
	promptID   int64

	edit         editSession
	pendingFocus EditKey
	editCatcher  editCatcherTag
	editBox      editBoxTag
	newCategory  bool
	newPrompt    bool

	text         widget.Editor
	textFocused  bool
	textPromptID int64

	variablesOpen bool

	fills fillState

	copied      bool
	copiedUntil time.Time

	dirty bool

	mu         sync.Mutex
	focused    bool
	systemDark bool
	themeMode  core.ThemeMode

	search    searchState
	popover   popoverState
	banner    errorBanner
	highlight highlight

	trashSelection map[core.RecordRef]bool
	settings       settingsState

	clicks       clicks
	menus        map[string]*menuState
	categoryList List
	promptList   List
	detailList   List
	trashList    List
}

// clicks hands out one persistent click target per identified control, because
// an immediate-mode frame rebuilds its widgets but not their state.
type clicks struct {
	targets map[string]*widget.Clickable
}

func (c *clicks) at(format string, args ...any) *widget.Clickable {
	if c.targets == nil {
		c.targets = map[string]*widget.Clickable{}
	}
	key := fmt.Sprintf(format, args...)
	click, ok := c.targets[key]
	if !ok {
		click = new(widget.Clickable)
		c.targets[key] = click
	}
	return click
}

func newWorkspace(store *core.Store, window *app.Window, configPath string) *Workspace {
	config := core.LoadConfig(configPath)
	w := &Workspace{
		store:          store,
		window:         window,
		configPath:     configPath,
		config:         config,
		trashSelection: map[core.RecordRef]bool{},
	}
	w.fills.reset()
	w.text.SingleLine = false
	w.text.Submit = false
	w.systemDark = systemPrefersDark()
	w.themeMode = config.Theme
	w.theme = NewTheme(config.Theme, w.systemDark)
	w.search.editor.SingleLine = true
	w.reload()
	return w
}

// touch asks for one more frame. A click is a single frame, and state it
// changes would otherwise sit unrendered until the next unrelated event.
func (w *Workspace) touch() { w.dirty = true }

// interacting reports whether the pointer is on a control. While it is, the
// window keeps drawing, so the frame that follows a click is never the last one.
func (w *Workspace) interacting() bool {
	for _, click := range w.clicks.targets {
		if click.Hovered() || click.Pressed() {
			return true
		}
	}
	for _, click := range w.search.rows.targets {
		if click.Hovered() || click.Pressed() {
			return true
		}
	}
	return w.search.field.Hovered() ||
		w.popover.accept.Hovered() || w.popover.cancel.Hovered()
}

func (w *Workspace) applyTheme() {
	w.theme = NewTheme(w.config.Theme, w.systemIsDark())
}

func (w *Workspace) themeIsStale() bool {
	return w.theme.Mode != w.config.Theme || w.theme.Dark != NewTheme(w.config.Theme, w.systemIsDark()).Dark
}

func (w *Workspace) fail(err error) bool {
	if err == nil {
		w.banner.clear()
		return false
	}
	w.banner.show(err)
	return true
}

func (w *Workspace) reload() {
	w.touch()
	w.closeMenus()
	categories, err := w.store.ListCategories()
	if w.fail(err) {
		return
	}
	w.categories = categories

	count, err := w.store.TrashCount()
	if w.fail(err) {
		return
	}
	w.trashCount = count

	if w.categoryID != 0 {
		if _, err := w.store.GetCategory(w.categoryID); err != nil {
			w.closeCategory()
			w.fail(err)
			return
		}
		prompts, err := w.store.ListPrompts(w.categoryID)
		if err != nil {
			w.closeCategory()
			w.fail(err)
			return
		}
		w.prompts = prompts
	} else {
		w.prompts = nil
	}

	if w.promptID != 0 {
		detail, err := w.store.GetPrompt(w.promptID)
		if err != nil {
			w.closePrompt()
			w.fail(err)
			return
		}
		w.detail = &detail
		if w.textPromptID != detail.ID || (!w.textFocused && w.text.Text() != detail.Text) {
			w.text.SetText(detail.Text)
			w.textPromptID = detail.ID
		}
	} else {
		w.detail = nil
		w.textPromptID = 0
		w.textFocused = false
	}

	if w.view == viewTrash {
		items, err := w.store.ListTrash()
		if w.fail(err) {
			return
		}
		w.trash = items
		for ref := range w.trashSelection {
			if !containsRef(items, ref) {
				delete(w.trashSelection, ref)
			}
		}
	}
}

func containsRef(items []core.TrashItem, ref core.RecordRef) bool {
	for _, item := range items {
		if item.Ref() == ref {
			return true
		}
	}
	return false
}

func (w *Workspace) openedCategory() (core.Category, bool) {
	for _, category := range w.categories {
		if category.ID == w.categoryID {
			return category, true
		}
	}
	return core.Category{}, false
}

func (w *Workspace) openCategory(id int64) {
	if w.categoryID == id && w.view == viewWorkspace {
		return
	}
	w.commitEdit()
	if w.categoryID != id {
		w.resetFills()
	}
	w.categoryID = id
	w.promptID = 0
	w.detail = nil
	w.textPromptID = 0
	w.view = viewWorkspace
	w.reload()
}

func (w *Workspace) closeCategory() {
	w.touch()
	w.categoryID = 0
	w.promptID = 0
	w.prompts = nil
	w.detail = nil
	w.textPromptID = 0
	w.resetFills()
}

func (w *Workspace) openPrompt(id int64) {
	if w.promptID == id {
		return
	}
	w.commitEdit()
	w.resetFills()
	w.promptID = id
	w.variablesOpen = false
	w.reload()
}

func (w *Workspace) toggleVariables() {
	w.variablesOpen = !w.variablesOpen
	w.touch()
}

func (w *Workspace) closePrompt() {
	w.touch()
	w.promptID = 0
	w.detail = nil
	w.textPromptID = 0
	w.textFocused = false
	w.resetFills()
}

func (w *Workspace) resetFills() { w.fills.reset() }

func (w *Workspace) goHome() {
	w.cancelEdit()
	w.popover.close()
	w.closeMenus()
	w.search.end()
	w.view = viewWorkspace
	w.newCategory = false
	w.newPrompt = false
	w.closeCategory()
	w.reload()
}

func (w *Workspace) openView(v view) {
	w.commitEdit()
	w.popover.close()
	w.view = v
	w.reload()
}

// toggleView opens a view, or returns to the workspace when it is already
// open: a sidebar menu row toggles its view open and back.
func (w *Workspace) toggleView(v view) {
	if w.view == v {
		w.openView(viewWorkspace)
		return
	}
	w.openView(v)
}

func (w *Workspace) toggleFullscreen() {
	w.touch()
	w.fullscreen = !w.fullscreen
	if w.fullscreen {
		w.window.Perform(system.ActionFullscreen)
		return
	}
	w.window.Option(app.Windowed.Option())
}

func (w *Workspace) shortcuts(gtx layout.Context) {
	for {
		event, ok := gtx.Event(
			key.Filter{Name: "N", Required: key.ModShortcut},
			key.Filter{Name: "F", Required: key.ModShortcut},
			key.Filter{Name: key.NameF11},
			key.Filter{Name: key.NameEscape},
		)
		if !ok {
			break
		}
		pressed, ok := event.(key.Event)
		if !ok || pressed.State != key.Press {
			continue
		}
		switch pressed.Name {
		case "N":
			w.startNewPrompt()
		case "F":
			w.search.focus(gtx)
		case key.NameF11:
			w.toggleFullscreen()
		case key.NameEscape:
			w.escape(gtx)
		}
	}
}

func (w *Workspace) escape(gtx layout.Context) {
	switch {
	case w.textFocused && w.detail != nil:
		return
	case w.popover.open():
		w.popover.close()
	case w.edit.key.active():
		w.cancelEdit()
	case w.search.open:
		w.search.end()
		gtx.Execute(key.FocusCmd{})
	default:
		w.goHome()
	}
	w.touch()
}

func (w *Workspace) beginHighlight(field core.MatchField, id int64, gtx layout.Context) {
	w.highlight = highlight{field: field, id: id, until: gtx.Now.Add(highlightLife)}
	gtx.Execute(op.InvalidateCmd{At: w.highlight.until})
}
