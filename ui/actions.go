package ui

import (
	"errors"
	"strings"

	"gioui.org/layout"

	"promptbox/core"
)

// startEdit opens a field's editor on the next frame. The focus command has to
// run before the frame lays its widgets out, or the editor is drawn but never
// receives the keyboard.
func (w *Workspace) startEdit(gtx layout.Context, key EditKey, value string) {
	if w.edit.key.active() && w.edit.key != key {
		w.commitEdit()
	}
	w.pendingFocus = key
}

func (w *Workspace) cancelEdit() {
	if !w.edit.key.active() {
		return
	}
	switch w.edit.key.Kind {
	case EditNewCategory:
		w.newCategory = false
	case EditNewPrompt:
		w.newPrompt = false
	}
	w.edit.stop()
}

func (w *Workspace) commitEdit() {
	if !w.edit.key.active() {
		return
	}
	key, value := w.edit.key, strings.TrimSpace(w.edit.value())
	w.edit.stop()

	switch key.Kind {
	case EditNewCategory:
		w.newCategory = false
		if value == "" {
			break
		}
		category, err := w.store.CreateCategory(value)
		if err != nil {
			if !discardable(err) {
				w.fail(err)
			}
			break
		}
		w.categoryID = category.ID
		w.promptID = 0
		w.detail = nil
		w.resetFills()
	case EditCategoryTitle:
		if _, err := w.store.SetCategoryName(key.ID, value); err != nil && !discardable(err) {
			w.fail(err)
		}
	case EditNewPrompt:
		w.newPrompt = false
		if value == "" {
			break
		}
		prompt, err := w.store.CreatePrompt(w.categoryID, value)
		if err != nil {
			if !discardable(err) {
				w.fail(err)
			}
			break
		}
		w.promptID = prompt.ID
		w.variablesOpen = true
		w.resetFills()
	case EditPromptTitle:
		if _, err := w.store.SetPromptTitle(key.ID, value); err != nil && !discardable(err) {
			w.fail(err)
		}
	case EditVariableDefault:
		if variable, ok := w.variable(key.ID); ok {
			if _, err := w.store.SetVariableDefault(w.promptID, variable.Name, value); err != nil {
				w.fail(err)
			}
		}
	case EditVariableOptions:
		if variable, ok := w.variable(key.ID); ok {
			if _, err := w.store.SetVariableOptions(w.promptID, variable.Name, splitOptions(value)); err != nil {
				w.fail(err)
			}
		}
	}
	w.reload()
}

func ignoreValue[T any](_ T, err error) error { return err }

func splitOptions(text string) []string {
	options := []string{}
	for _, part := range strings.Split(text, ",") {
		option := strings.TrimSpace(part)
		if option == "" {
			continue
		}
		options = append(options, option)
	}
	return options
}

func discardable(err error) bool {
	return errors.Is(err, core.ErrEmptyName) || errors.Is(err, core.ErrEmptyTitle) || errors.Is(err, core.ErrNameTaken)
}

func (w *Workspace) startNewCategory(gtx layout.Context) {
	w.commitEdit()
	w.newCategory = true
	w.edit.start(gtx, EditKey{Kind: EditNewCategory}, "")
}

func (w *Workspace) startNewPrompt() {
	if w.categoryID == 0 || w.view != viewWorkspace {
		return
	}
	w.commitEdit()
	w.newPrompt = true
	w.pendingFocus = EditKey{Kind: EditNewPrompt, ID: w.categoryID}
}

func (w *Workspace) variable(id int64) (core.Variable, bool) {
	if w.detail == nil {
		return core.Variable{}, false
	}
	for _, variable := range w.detail.Variables {
		if variable.ID == id {
			return variable, true
		}
	}
	return core.Variable{}, false
}

func (w *Workspace) valueFor(key EditKey) string {
	switch key.Kind {
	case EditCategoryTitle:
		if category, ok := w.openedCategory(); ok {
			return category.Name
		}
	case EditPromptTitle:
		if w.detail != nil {
			return w.detail.Title
		}
	case EditVariableDefault:
		if variable, ok := w.variable(key.ID); ok {
			return variable.Default
		}
	case EditVariableOptions:
		if variable, ok := w.variable(key.ID); ok {
			return strings.Join(variable.Options, ", ")
		}
	}
	return ""
}

// continueList handles Enter in an inline editor: it commits the value and
// leaves the editor, whatever the field holds.
func (w *Workspace) continueList(_ layout.Context) {
	w.commitEdit()
}
