package core

import (
	"reflect"
	"testing"
)

func TestTypingAPlaceholderAddsAVariableInFirstAppearanceOrder(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "Hi {{name}}, about {{topic}}.")

	if got := variableNamesOf(prompt); !reflect.DeepEqual(got, []string{"name", "topic"}) {
		t.Fatalf("variables %v", got)
	}

	updated, err := store.SetPromptText(prompt.ID, "{{topic}} then {{name}} then {{extra}}")
	if err != nil {
		t.Fatal(err)
	}
	if got := variableNamesOf(updated); !reflect.DeepEqual(got, []string{"topic", "name", "extra"}) {
		t.Fatalf("variables after edit %v", got)
	}
}

func TestRemovingAPlaceholderRemovesItsSettings(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}} {{audience}}")

	if _, err := store.SetVariableKind(prompt.ID, "audience", VariableChoice); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetVariableOptions(prompt.ID, "audience", []string{"client", "team"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetVariableDefault(prompt.ID, "audience", "client"); err != nil {
		t.Fatal(err)
	}

	updated, err := store.SetPromptText(prompt.ID, "{{tone}}")
	if err != nil {
		t.Fatal(err)
	}
	if got := variableNamesOf(updated); !reflect.DeepEqual(got, []string{"tone"}) {
		t.Fatalf("variables %v", got)
	}
	reloaded, err := store.GetPrompt(prompt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Variables) != 1 || reloaded.Variables[0].Kind != VariableText {
		t.Fatalf("leftover settings %+v", reloaded.Variables)
	}
	var options int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM prompt_variable_options`).Scan(&options); err != nil {
		t.Fatal(err)
	}
	if options != 0 {
		t.Errorf("%d option rows survived the variable", options)
	}
}

func TestAVariableKeepsItsSettingsWhenItKeepsItsPlaceholder(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")

	if _, err := store.SetVariableKind(prompt.ID, "tone", VariableChoice); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetVariableOptions(prompt.ID, "tone", []string{"brief", "warm", "formal"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SetVariableDefault(prompt.ID, "tone", "warm"); err != nil {
		t.Fatal(err)
	}

	updated, err := store.SetPromptText(prompt.ID, "Reply {{tone}} and keep it short.")
	if err != nil {
		t.Fatal(err)
	}
	variable := updated.Variables[0]
	if variable.Kind != VariableChoice || variable.Default != "warm" {
		t.Fatalf("settings lost: %+v", variable)
	}
	if !reflect.DeepEqual(variable.Options, []string{"brief", "warm", "formal"}) {
		t.Fatalf("options lost: %v", variable.Options)
	}
}

func TestChoiceOptionsAreTrimmedDedupedAndOrdered(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	if _, err := store.SetVariableKind(prompt.ID, "tone", VariableChoice); err != nil {
		t.Fatal(err)
	}
	updated, err := store.SetVariableOptions(prompt.ID, "tone", []string{" warm ", "", "brief", "warm"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(updated.Variables[0].Options, []string{"warm", "brief"}) {
		t.Fatalf("options %v", updated.Variables[0].Options)
	}
	kept, err := store.SetVariableOptions(prompt.ID, "tone", []string{"  "})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(kept.Variables[0].Options, []string{"warm", "brief"}) {
		t.Fatalf("an empty list replaced the options: %v", kept.Variables[0].Options)
	}
}

func TestChangingTheOptionsClearsADefaultThatLeft(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	mustVariableKind(t, store, prompt.ID, "tone", VariableChoice)
	mustVariableOptions(t, store, prompt.ID, "tone", []string{"brief", "warm"})
	if _, err := store.SetVariableDefault(prompt.ID, "tone", "warm"); err != nil {
		t.Fatal(err)
	}
	updated, err := store.SetVariableOptions(prompt.ID, "tone", []string{"brief", "formal"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Variables[0].Default != "" {
		t.Errorf("default %q survived its option", updated.Variables[0].Default)
	}
}

func TestADefaultMustFitItsVariable(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{pick}} {{on}}")
	mustVariableKind(t, store, prompt.ID, "pick", VariableChoice)
	mustVariableOptions(t, store, prompt.ID, "pick", []string{"a"})
	mustVariableKind(t, store, prompt.ID, "on", VariableBoolean)

	if _, err := store.SetVariableDefault(prompt.ID, "pick", "b"); !isExpected(err, ErrInvalidDefault) {
		t.Errorf("a choice default outside its options gave %v", err)
	}
	if _, err := store.SetVariableDefault(prompt.ID, "on", "yes"); !isExpected(err, ErrInvalidDefault) {
		t.Errorf("a boolean default of yes gave %v", err)
	}
	updated, err := store.SetVariableDefault(prompt.ID, "on", "true")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Variables[1].Default != "true" {
		t.Errorf("boolean default %q", updated.Variables[1].Default)
	}
}

func TestSwitchingToChoiceStartsWithNoOptions(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	mustVariableDefault(t, store, prompt.ID, "tone", "warm")
	updated, err := store.SetVariableKind(prompt.ID, "tone", VariableChoice)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Variables[0].Options) != 0 || updated.Variables[0].Default != "" {
		t.Fatalf("choice started with %+v", updated.Variables[0])
	}
}

func TestSwitchingAwayFromChoiceClearsItsOptionsAndDefault(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	mustVariableKind(t, store, prompt.ID, "tone", VariableChoice)
	mustVariableOptions(t, store, prompt.ID, "tone", []string{"warm", "brief"})
	mustVariableDefault(t, store, prompt.ID, "tone", "warm")

	updated, err := store.SetVariableKind(prompt.ID, "tone", VariableText)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Variables[0].Options) != 0 || updated.Variables[0].Default != "" {
		t.Fatalf("text kept %+v", updated.Variables[0])
	}
}

func TestVariableOperationsRefuseANameThatIsNotInTheText(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	if _, err := store.SetVariableKind(prompt.ID, "absent", VariableBoolean); !isExpected(err, ErrUnknownVariable) {
		t.Errorf("unknown name gave %v", err)
	}
	if _, err := store.SetVariableKind(prompt.ID, "tone", VariableKind("date")); !isExpected(err, ErrInvalidKind) {
		t.Errorf("invalid kind gave %v", err)
	}
	if _, err := store.SetVariableOptions(prompt.ID, "tone", []string{"a"}); !isExpected(err, ErrInvalidKind) {
		t.Errorf("options on a text variable gave %v", err)
	}
}

func TestDeletingAPromptRemovesItsVariablesAndOptions(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	mustVariableKind(t, store, prompt.ID, "tone", VariableChoice)
	mustVariableOptions(t, store, prompt.ID, "tone", []string{"brief", "warm"})
	if _, err := store.TrashPrompt(prompt.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.PermanentlyDelete([]RecordRef{{Type: TypePrompt, ID: prompt.ID}}); err != nil {
		t.Fatal(err)
	}
	variables := mustCount(t, store, `SELECT COUNT(*) FROM prompt_variables`)
	options := mustCount(t, store, `SELECT COUNT(*) FROM prompt_variable_options`)
	if variables != 0 || options != 0 {
		t.Errorf("%d variables and %d options survived", variables, options)
	}
}
