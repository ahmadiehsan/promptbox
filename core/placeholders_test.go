package core

import (
	"reflect"
	"testing"
)

func TestPlaceholdersAreDerivedFromTheText(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"Plain text", []string{}},
		{"{{tone}}", []string{"tone"}},
		{"{{tone}} and {{tone}}", []string{"tone"}},
		{"{{a}} {{b}} {{a}}", []string{"a", "b"}},
		{"{{first_name}} {{v2}} {{a.b}} {{a-b}} {{A}}", []string{"first_name", "v2", "a.b", "a-b", "A"}},
		{"{{ }} {{unclosed", []string{}},
		{"{{two words}}", []string{}},
		{"{{a b}} {{ok}}", []string{"ok"}},
		{"{ {tone} }", []string{}},
		{"{{tone}}}", []string{"tone"}},
		{"{{a{{b}}", []string{"b"}},
	}
	for _, c := range cases {
		if got := ParsePlaceholders(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q gave %v, want %v", c.text, got, c.want)
		}
	}
}

func TestResolutionSubstitutesEveryKindOfVariable(t *testing.T) {
	prompt := Prompt{
		Text: "Write a {{tone}} email about {{topic}}. {{urgent}} {{audience}}",
		Variables: []Variable{
			{Name: "tone", Kind: VariableText},
			{Name: "topic", Kind: VariableText, Default: "the release"},
			{Name: "urgent", Kind: VariableBoolean, Default: "true"},
			{Name: "audience", Kind: VariableChoice, Options: []string{"team", "client"}, Default: "team"},
		},
	}
	resolution := Resolve(prompt, map[string]string{"tone": "brief"})
	want := "Write a brief email about the release. true team"
	if resolution.Text != want {
		t.Errorf("text %q, want %q", resolution.Text, want)
	}
	if !resolution.Ready() {
		t.Errorf("defaults did not fill the prompt: %+v", resolution)
	}

	unready := Resolve(prompt, map[string]string{"topic": "", "audience": "client"})
	if unready.Ready() {
		t.Fatal("an empty text field counted as filled")
	}
	if !reflect.DeepEqual(unready.Missing, []string{"tone", "topic"}) {
		t.Errorf("missing %v", unready.Missing)
	}
	if unready.Text != "Write a  email about . true client" {
		t.Errorf("text with gaps %q", unready.Text)
	}
}

func TestABooleanIsAlwaysFilledAndChoiceNeedsOne(t *testing.T) {
	prompt := Prompt{Text: "{{on}} {{pick}}", Variables: []Variable{
		{Name: "on", Kind: VariableBoolean},
		{Name: "pick", Kind: VariableChoice, Options: []string{"a", "b"}},
	}}
	resolution := Resolve(prompt, map[string]string{})
	if !reflect.DeepEqual(resolution.Missing, []string{"pick"}) {
		t.Errorf("missing %v", resolution.Missing)
	}
	if resolution.Text != "false " {
		t.Errorf("text %q", resolution.Text)
	}
	off := Resolve(prompt, map[string]string{"pick": "b"})
	if off.Text != "false b" || !off.Ready() {
		t.Errorf("off %+v", off)
	}
}

func TestAnUndeclaredValueIsUnknownAndStaysOutOfTheText(t *testing.T) {
	prompt := Prompt{Text: "Hi {{name}}", Variables: []Variable{{Name: "name", Kind: VariableText}}}
	resolution := Resolve(prompt, map[string]string{"name": "Ada", "zulu": "1", "mike": "2", "alpha": "3"})
	if !reflect.DeepEqual(resolution.Unknown, []string{"alpha", "mike", "zulu"}) {
		t.Errorf("unknown %v", resolution.Unknown)
	}
	if resolution.Text != "Hi Ada" {
		t.Errorf("text %q", resolution.Text)
	}
	if resolution.Ready() {
		t.Error("an undeclared value left the prompt ready")
	}
}

func TestABooleanAcceptsOnlyTrueOrFalse(t *testing.T) {
	prompt := Prompt{Text: "{{on}}", Variables: []Variable{{Name: "on", Kind: VariableBoolean}}}
	for _, value := range []string{"true", "false"} {
		resolution := Resolve(prompt, map[string]string{"on": value})
		if resolution.Text != value || !resolution.Ready() {
			t.Errorf("%q gave %+v", value, resolution)
		}
	}
	for _, value := range []string{"yes", "1", "TRUE"} {
		resolution := Resolve(prompt, map[string]string{"on": value})
		if !reflect.DeepEqual(resolution.Invalid, []string{"on"}) {
			t.Errorf("%q gave invalid %v", value, resolution.Invalid)
		}
		if resolution.Text != "" || resolution.Ready() {
			t.Errorf("%q gave %+v", value, resolution)
		}
	}
}

func TestAChoiceValueOutsideItsOptionsIsInvalid(t *testing.T) {
	prompt := Prompt{Text: "{{pick}}", Variables: []Variable{
		{Name: "pick", Kind: VariableChoice, Options: []string{"a", "b"}},
	}}
	resolution := Resolve(prompt, map[string]string{"pick": "c"})
	if !reflect.DeepEqual(resolution.Invalid, []string{"pick"}) {
		t.Errorf("invalid %v", resolution.Invalid)
	}
	if len(resolution.Missing) != 0 {
		t.Errorf("a value outside the options was also missing: %v", resolution.Missing)
	}
	if resolution.Text != "" || resolution.Ready() {
		t.Errorf("resolution %+v", resolution)
	}
}

func TestAnEmptyChoiceValueIsMissing(t *testing.T) {
	prompt := Prompt{Text: "{{pick}}", Variables: []Variable{
		{Name: "pick", Kind: VariableChoice, Options: []string{"a", "b"}},
	}}
	resolution := Resolve(prompt, map[string]string{"pick": ""})
	if !reflect.DeepEqual(resolution.Missing, []string{"pick"}) {
		t.Errorf("missing %v", resolution.Missing)
	}
	if len(resolution.Invalid) != 0 {
		t.Errorf("an empty choice value was invalid: %v", resolution.Invalid)
	}
	if resolution.Ready() {
		t.Error("an empty choice left the prompt ready")
	}
}

func TestAChoiceDefaultOutsideItsOptionsIsMissing(t *testing.T) {
	prompt := Prompt{Text: "{{pick}}", Variables: []Variable{
		{Name: "pick", Kind: VariableChoice, Options: []string{"a", "b"}, Default: "z"},
	}}
	resolution := Resolve(prompt, nil)
	if !reflect.DeepEqual(resolution.Missing, []string{"pick"}) {
		t.Errorf("missing %v", resolution.Missing)
	}
	if len(resolution.Invalid) != 0 {
		t.Errorf("a stray default was invalid: %v", resolution.Invalid)
	}
}

func TestInvalidNamesKeepVariableOrder(t *testing.T) {
	prompt := Prompt{Text: "{{draft}} {{audience}} {{tone}}", Variables: []Variable{
		{Name: "draft", Kind: VariableBoolean},
		{Name: "audience", Kind: VariableChoice, Options: []string{"team"}},
		{Name: "tone", Kind: VariableText},
	}}
	resolution := Resolve(prompt, map[string]string{"draft": "on", "audience": "client"})
	if !reflect.DeepEqual(resolution.Invalid, []string{"draft", "audience"}) {
		t.Errorf("invalid %v", resolution.Invalid)
	}
	if !reflect.DeepEqual(resolution.Missing, []string{"tone"}) {
		t.Errorf("missing %v", resolution.Missing)
	}
}

func TestValidValuesLeaveEveryProblemListEmpty(t *testing.T) {
	prompt := Prompt{Text: "{{tone}} {{draft}} {{audience}}", Variables: []Variable{
		{Name: "tone", Kind: VariableText},
		{Name: "draft", Kind: VariableBoolean, Default: "true"},
		{Name: "audience", Kind: VariableChoice, Options: []string{"team", "client"}, Default: "team"},
	}}
	resolution := Resolve(prompt, map[string]string{"tone": "brief", "draft": "false", "audience": "client"})
	if !resolution.Ready() {
		t.Errorf("valid values left the prompt unready: %+v", resolution)
	}
	if resolution.Text != "brief false client" {
		t.Errorf("text %q", resolution.Text)
	}
	if resolution.Missing == nil || resolution.Unknown == nil || resolution.Invalid == nil {
		t.Errorf("problem lists are nil: %+v", resolution)
	}
	if len(resolution.Missing)+len(resolution.Unknown)+len(resolution.Invalid) != 0 {
		t.Errorf("problems %+v", resolution)
	}
}

func TestEmptyTextBlocksCopyEvenWithNoVariables(t *testing.T) {
	resolution := Resolve(Prompt{Text: "   "}, nil)
	if resolution.Ready() {
		t.Fatal("whitespace counted as text")
	}
	if !resolution.EmptyText {
		t.Error("empty text not reported")
	}
	plain := Resolve(Prompt{Text: "Just text"}, nil)
	if !plain.Ready() || plain.Text != "Just text" {
		t.Errorf("plain %+v", plain)
	}
}
