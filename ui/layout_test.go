package ui

import (
	"image"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"promptbox/core"
)

type testFrame struct {
	ops    op.Ops
	router input.Router
}

func (f *testFrame) layout(w *Workspace) {
	f.ops.Reset()
	gtx := layout.Context{
		Ops:         &f.ops,
		Source:      f.router.Source(),
		Constraints: layout.Exact(image.Pt(1280, 800)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         time.Now(),
	}
	w.layout(gtx)
	f.router.Frame(&f.ops)
}

func (f *testFrame) widget(size image.Point, widget func(layout.Context) bool) bool {
	f.ops.Reset()
	gtx := layout.Context{
		Ops:         &f.ops,
		Source:      f.router.Source(),
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         time.Now(),
	}
	focused := widget(gtx)
	f.router.Frame(&f.ops)
	return focused
}

func (f *testFrame) press(at image.Point) {
	f.router.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Position: f32.Pt(float32(at.X), float32(at.Y)),
		Buttons:  pointer.ButtonPrimary,
	})
}

func (f *testFrame) click(at image.Point) {
	f.press(at)
	f.router.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: f32.Pt(float32(at.X), float32(at.Y)),
	})
}

func (f *testFrame) focus(tag event.Tag) {
	f.router.Source().Execute(key.FocusCmd{Tag: tag})
}

func (f *testFrame) focused(tag event.Tag) bool {
	return f.widget(image.Pt(1, 1), func(gtx layout.Context) bool {
		return gtx.Focused(tag)
	})
}

func workspaceWithOpenPrompt(t *testing.T) *Workspace {
	t.Helper()
	store, err := core.Open(filepath.Join(t.TempDir(), "promptbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	w := newWorkspace(store, new(app.Window), filepath.Join(t.TempDir(), "config.json"))
	category, err := store.CreateCategory("Work")
	if err != nil {
		t.Fatal(err)
	}
	prompt, err := store.CreatePrompt(category.ID, "Decline a meeting")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetPromptText(prompt.ID, "Dear {{person}}, about the call."); err != nil {
		t.Fatal(err)
	}
	w.openCategory(category.ID)
	w.openPrompt(prompt.ID)
	return w
}

func TestClosingTheCategoryUnderAnOpenPrompt(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	f := new(testFrame)
	f.layout(w)
	w.clicks.at("close-category").Click()
	f.layout(w)
	if w.categoryID != 0 {
		t.Errorf("category %d is still open", w.categoryID)
	}
	if w.detail != nil {
		t.Error("the detail panel still holds a prompt")
	}
}

func TestClosingThePromptKeepsTheCategory(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	f := new(testFrame)
	f.layout(w)
	w.clicks.at("close-prompt").Click()
	f.layout(w)
	if w.promptID != 0 || w.detail != nil {
		t.Error("the prompt is still open")
	}
	if w.categoryID == 0 {
		t.Error("the category closed with the prompt")
	}
}

func TestASavedPromptOpensWithTheVariablesSectionClosed(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	if w.variablesOpen {
		t.Error("the variables section opened with the prompt")
	}
}

func TestANewPromptOpensWithTheVariablesSectionOpen(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	f := new(testFrame)
	w.startNewPrompt()
	f.layout(w)
	w.edit.editor.SetText("Follow up")
	w.commitEdit()
	if w.promptID == 0 {
		t.Fatal("no prompt was created")
	}
	if !w.variablesOpen {
		t.Error("the new prompt did not open the variables section")
	}
}

func TestTheVariablesHeadingFoldsTheSection(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	f := new(testFrame)
	f.layout(w)
	w.clicks.at("toggle-variables").Click()
	f.layout(w)
	if !w.variablesOpen {
		t.Error("the heading did not open the section")
	}
	w.clicks.at("toggle-variables").Click()
	f.layout(w)
	if w.variablesOpen {
		t.Error("the heading did not close the section")
	}
}

func TestAnInPlaceFieldKeepsItsHeightBetweenStates(t *testing.T) {
	for _, tc := range []struct {
		name string
		size unit.Sp
	}{{"20", 20}, {"22", 22}} {
		t.Run(tc.name, func(t *testing.T) {
			w := workspaceWithOpenPrompt(t)
			f := new(testFrame)
			field := EditKey{Kind: EditPromptTitle, ID: w.detail.ID}
			var dims layout.Dimensions
			box := func(gtx layout.Context) bool {
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(420, 200)
				dims = w.headingValue(gtx, field, w.detail.Title, tc.size)
				return false
			}
			f.widget(image.Pt(420, 200), box)
			display := dims.Size
			w.edit.key = field
			w.edit.editor.SetText(w.detail.Title)
			f.widget(image.Pt(420, 200), box)
			if dims.Size.Y != display.Y {
				t.Errorf("the field is %d tall while editing and %d while shown", dims.Size.Y, display.Y)
			}
		})
	}
}

func TestEveryInputTakesAPressOnItsPadding(t *testing.T) {
	type site struct {
		name   string
		size   image.Point
		box    func(*Workspace, layout.Context) layout.Dimensions
		editor func(*Workspace) event.Tag
		at     func(image.Point) image.Point
	}
	right := func(dims image.Point) image.Point { return image.Pt(dims.X-2, dims.Y/2) }
	insetRight := func(dims image.Point) image.Point { return image.Pt(dims.X-14, dims.Y/2) }
	nearLeft := func(dims image.Point) image.Point { return image.Pt(14, dims.Y/2) }
	sites := []site{
		{
			name: "compact value",
			size: image.Pt(170, 100),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				w.applyPendingFocus(gtx)
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(170, 100)
				return w.defaultControl(gtx, w.detail.Variables[0])
			},
			editor: func(w *Workspace) event.Tag { return &w.edit.editor },
			at:     right,
		},
		{
			name: "fill text",
			size: image.Pt(400, 100),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(400, 100)
				return w.fillRow(gtx, w.detail.Variables[0])
			},
			editor: func(w *Workspace) event.Tag { return w.fills.editor(w.detail.Variables[0].Name) },
			at:     right,
		},
		{
			name: "import path",
			size: image.Pt(400, 100),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(400, 100)
				return w.importPathField(gtx)
			},
			editor: func(w *Workspace) event.Tag { return &w.settings.importPath },
			at:     right,
		},
		{
			name: "new prompt row",
			size: image.Pt(400, 100),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(400, 100)
				return w.newPromptRow(gtx)
			},
			editor: func(w *Workspace) event.Tag { return &w.edit.editor },
			at:     insetRight,
		},
		{
			name: "new category row",
			size: image.Pt(400, 100),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(400, 100)
				return w.newCategoryRow(gtx)
			},
			editor: func(w *Workspace) event.Tag { return &w.edit.editor },
			at:     insetRight,
		},
		{
			name: "search",
			size: image.Pt(400, 100),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(400, 100)
				return w.searchArea(gtx)
			},
			editor: func(w *Workspace) event.Tag { return &w.search.editor },
			at:     right,
		},
		{
			name: "prompt text",
			size: image.Pt(400, 400),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(400, 400)
				return w.textBlock(gtx, *w.detail, 200)
			},
			editor: func(w *Workspace) event.Tag { return &w.text },
			at:     nearLeft,
		},
		{
			name: "heading",
			size: image.Pt(420, 200),
			box: func(w *Workspace, gtx layout.Context) layout.Dimensions {
				w.applyPendingFocus(gtx)
				gtx.Constraints.Min = image.Point{}
				gtx.Constraints.Max = image.Pt(420, 200)
				return w.headingValue(gtx, EditKey{Kind: EditPromptTitle, ID: w.detail.ID}, w.detail.Title, 22)
			},
			editor: func(w *Workspace) event.Tag { return &w.edit.editor },
			at:     right,
		},
	}
	for _, tc := range sites {
		t.Run(tc.name, func(t *testing.T) {
			w := workspaceWithOpenPrompt(t)
			f := new(testFrame)
			var dims layout.Dimensions
			editor := tc.editor(w)
			box := func(gtx layout.Context) bool {
				dims = tc.box(w, gtx)
				return gtx.Focused(editor)
			}
			f.widget(tc.size, box)
			f.click(tc.at(dims.Size))
			f.widget(tc.size, box)
			if !f.widget(tc.size, box) {
				t.Error("a press on the input's padding did not focus it")
			}
		})
	}
}

func TestEveryInputLosesFocusOnAnOutsidePress(t *testing.T) {
	cases := []struct {
		name    string
		editor  func(*Workspace) event.Tag
		prepare func(*Workspace)
	}{
		{"fill editor", func(w *Workspace) event.Tag { return w.fills.editor(w.detail.Variables[0].Name) }, nil},
		{"prompt text", func(w *Workspace) event.Tag { return &w.text }, nil},
		{"search field", func(w *Workspace) event.Tag { return &w.search.editor }, nil},
		{"import path", func(w *Workspace) event.Tag { return &w.settings.importPath },
			func(w *Workspace) { w.view = viewSettings }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := workspaceWithOpenPrompt(t)
			if tc.prepare != nil {
				tc.prepare(w)
			}
			f := new(testFrame)
			f.layout(w)
			editor := tc.editor(w)
			f.focus(editor)
			f.layout(w)
			f.click(image.Pt(1270, 790))
			f.layout(w)
			if f.focused(editor) {
				t.Error("a press outside the input left it focused")
			}
		})
	}
}

func TestClickingAwayCommitsAnInPlaceEditOnce(t *testing.T) {
	field := func(w *Workspace) EditKey { return EditKey{Kind: EditPromptTitle, ID: w.detail.ID} }

	t.Run("a press outside commits once", func(t *testing.T) {
		w := workspaceWithOpenPrompt(t)
		f := new(testFrame)
		w.startEdit(layout.Context{}, field(w), w.detail.Title)
		f.layout(w)
		f.layout(w)
		w.edit.editor.SetText("Changed once")
		f.click(image.Pt(1260, 780))
		f.layout(w)
		f.layout(w)
		if w.detail == nil {
			t.Fatal("the prompt closed when the edit committed")
		}
		if w.detail.Title != "Changed once" {
			t.Fatalf("the stored title is %q, not the typed one", w.detail.Title)
		}
		if w.edit.key.active() {
			t.Error("the edit session is still active after a press outside")
		}
	})

	t.Run("a press inside keeps the edit", func(t *testing.T) {
		w := workspaceWithOpenPrompt(t)
		f := new(testFrame)
		w.startEdit(layout.Context{}, field(w), w.detail.Title)
		f.layout(w)
		f.layout(w)
		w.edit.editor.SetText("Changed twice")
		f.click(image.Pt(650, 80))
		f.layout(w)
		f.layout(w)
		if !w.edit.key.active() {
			t.Error("a press inside the box ended the edit")
		}
	})
}

func TestAPressOnASecondFieldCommitsTheFirst(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	f := new(testFrame)
	f.layout(w)
	field := EditKey{Kind: EditPromptTitle, ID: w.detail.ID}
	w.startEdit(layout.Context{}, field, w.detail.Title)
	f.layout(w)
	f.layout(w)
	w.edit.editor.SetText("Renamed")
	fill := w.fills.editor(w.detail.Variables[0].Name)

	f.click(image.Pt(1240, 665))
	f.layout(w)
	f.layout(w)

	if w.detail == nil {
		t.Fatal("the prompt closed when the edit committed")
	}
	if w.detail.Title != "Renamed" {
		t.Fatalf("the stored title is %q, not the typed one", w.detail.Title)
	}
	if w.edit.key.active() {
		t.Error("the first edit session is still active")
	}
	if !f.focused(fill) {
		t.Error("the second field did not take the keyboard focus")
	}
}

func (f *testFrame) cursorAt(body layout.Widget) pointer.Cursor {
	render := func() layout.Dimensions {
		f.ops.Reset()
		gtx := layout.Context{
			Ops:         &f.ops,
			Source:      f.router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(400, 200)},
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Now:         time.Now(),
		}
		return body(gtx)
	}
	dims := render()
	f.router.Frame(&f.ops)
	at := dims.Size.Div(2)
	f.router.Queue(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: f32.Pt(float32(at.X), float32(at.Y)),
	})
	render()
	f.router.Frame(&f.ops)
	return f.router.Cursor()
}

func TestAClickShowsTheHandCursor(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	f := new(testFrame)
	controls := map[string]layout.Widget{
		"a button": func(gtx layout.Context) layout.Dimensions {
			return w.theme.Button(gtx, Button{Label: "Copy", Click: w.clicks.at("copy")})
		},
		"an icon button": func(gtx layout.Context) layout.Dimensions {
			return w.theme.IconButton(gtx, w.clicks.at("icon"), iconClose, false)
		},
		"a checkbox": func(gtx layout.Context) layout.Dimensions {
			return w.theme.Checkbox(gtx, w.clicks.at("fill-%d", 22), true)
		},
		"a destination": func(gtx layout.Context) layout.Dimensions {
			return w.sideRow(gtx, w.clicks.at("open-trash"), "Trash", "", false)
		},
		"a category": func(gtx layout.Context) layout.Dimensions {
			return w.categoryRow(gtx, 0)
		},
		"a prompt": func(gtx layout.Context) layout.Dimensions {
			return w.promptRow(gtx, *w.detail)
		},
		"a select": func(gtx layout.Context) layout.Dimensions {
			return w.selectControl(gtx, selectStyle{
				anchor:   "kind",
				selected: "text",
				metrics:  fieldControl,
				size:     13,
				options:  []selectOption{{Value: "text", Label: "text"}},
			})
		},
	}
	for name, control := range controls {
		t.Run(name, func(t *testing.T) {
			if got := f.cursorAt(control); got != pointer.CursorPointer {
				t.Errorf("cursor %v, want the hand", got)
			}
		})
	}
}

func TestATextInputKeepsTheTextCursor(t *testing.T) {
	w := workspaceWithOpenPrompt(t)
	f := new(testFrame)
	inputs := map[string]layout.Widget{
		"a fill input": func(gtx layout.Context) layout.Dimensions {
			return w.textField(gtx, textFieldSpec{
				editor:  w.fills.editor("person"),
				hint:    "Value",
				size:    13,
				metrics: fieldControl,
			})
		},
		"the search input": func(gtx layout.Context) layout.Dimensions {
			return w.searchField(gtx)
		},
		"the prompt text": func(gtx layout.Context) layout.Dimensions {
			return w.textBlock(gtx, *w.detail, 120)
		},
		"an in-place value": func(gtx layout.Context) layout.Dimensions {
			return w.value(gtx, EditKey{Kind: EditVariableDefault, ID: 21}, "Alex", "")
		},
	}
	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			if got := f.cursorAt(input); got != pointer.CursorText {
				t.Errorf("cursor %v, want the text cursor", got)
			}
		})
	}
}
