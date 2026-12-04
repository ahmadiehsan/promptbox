package ui

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
)

type EditKind string

const (
	EditNone            EditKind = ""
	EditNewCategory     EditKind = "new category"
	EditCategoryTitle   EditKind = "category title"
	EditNewPrompt       EditKind = "new prompt"
	EditPromptTitle     EditKind = "prompt title"
	EditVariableDefault EditKind = "variable default"
	EditVariableOptions EditKind = "variable options"
)

type EditKey struct {
	Kind EditKind
	ID   int64
}

func (k EditKey) active() bool { return k.Kind != EditNone }

type editSession struct {
	key      EditKey
	editor   widget.Editor
	original string
	armed    bool
}

func (s *editSession) editing(target EditKey) bool { return s.key == target && target.active() }

func (s *editSession) value() string { return s.editor.Text() }

func (s *editSession) start(gtx layout.Context, target EditKey, value string) {
	s.key = target
	s.original = value
	s.editor.SingleLine = true
	s.editor.Submit = true
	s.editor.SetText(value)
	s.editor.SetCaret(s.editor.Len(), s.editor.Len())
	s.armed = false
	gtx.Execute(key.FocusCmd{Tag: &s.editor})
}

func (s *editSession) stop() {
	s.key = EditKey{}
	s.armed = false
	s.editor.SetText("")
}

type editOutcome int

const (
	editIdle editOutcome = iota
	editCommitted
	editCancelled
	editSubmitted
)

func (s *editSession) poll(gtx layout.Context) editOutcome {
	if !s.key.active() {
		return editIdle
	}
	for {
		event, ok := s.editor.Update(gtx)
		if !ok {
			break
		}
		if _, submitted := event.(widget.SubmitEvent); submitted {
			return editSubmitted
		}
	}
	for {
		event, ok := gtx.Event(key.Filter{Focus: &s.editor, Name: key.NameEscape})
		if !ok {
			break
		}
		pressed, ok := event.(key.Event)
		if !ok || pressed.State != key.Press {
			continue
		}
		if pressed.Name == key.NameEscape {
			return editCancelled
		}
	}
	if gtx.Focused(&s.editor) {
		s.armed = true
	} else if s.armed {
		return editCommitted
	}
	return editIdle
}
