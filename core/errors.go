package core

import (
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
)

var (
	ErrNotFound        = errors.New("record not found")
	ErrNameTaken       = errors.New("name already taken")
	ErrEmptyName       = errors.New("name is empty")
	ErrEmptyTitle      = errors.New("title is empty")
	ErrCategoryInTrash = errors.New("category is in Trash")
	ErrNotInTrash      = errors.New("record is not in Trash")
	ErrUnknownVariable = errors.New("variable not found")
	ErrInvalidKind     = errors.New("invalid variable kind")
	ErrInvalidDefault  = errors.New("invalid variable default")
	ErrBadSnapshot     = errors.New("not a Promptbox export")
)

type RecordType string

const (
	TypeCategory RecordType = "category"
	TypePrompt   RecordType = "prompt"
	TypeVariable RecordType = "variable"
	TypeOption   RecordType = "option"
)

type RecordRef struct {
	Type RecordType `json:"type"`
	ID   int64      `json:"id"`
}

func (r RecordRef) String() string { return fmt.Sprintf("%s %d", r.Type, r.ID) }

type Error struct {
	Op      string      `json:"operation"`
	Message string      `json:"message"`
	Records []RecordRef `json:"records,omitempty"`
	Err     error       `json:"-"`
	Stack   string      `json:"stack,omitempty"`
}

func (e *Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Op, e.Message)
	}
	return fmt.Sprintf("%s: %v", e.Op, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

func (e *Error) Detail() string {
	var b strings.Builder
	if e.Err != nil {
		fmt.Fprintf(&b, "error: %v\n", e.Err)
	}
	fmt.Fprintf(&b, "operation: %s\n", e.Op)
	for _, r := range e.Records {
		fmt.Fprintf(&b, "record: %s\n", r)
	}
	if e.Stack != "" {
		fmt.Fprintf(&b, "\n%s", e.Stack)
	}
	return b.String()
}

func expected(err error) bool {
	for _, s := range []error{ErrNotFound, ErrNameTaken, ErrEmptyName, ErrEmptyTitle, ErrCategoryInTrash,
		ErrNotInTrash, ErrUnknownVariable, ErrInvalidKind, ErrInvalidDefault, ErrBadSnapshot} {
		if errors.Is(err, s) {
			return true
		}
	}
	return false
}

func fail(op, message string, err error, records ...RecordRef) *Error {
	e := &Error{Op: op, Message: message, Records: records, Err: err}
	if err != nil && !expected(err) {
		e.Stack = string(debug.Stack())
	}
	return e
}
