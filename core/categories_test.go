package core

import (
	"path/filepath"
	"testing"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "promptbox.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func mustCategory(t *testing.T, store *Store, name string) Category {
	t.Helper()
	category, err := store.CreateCategory(name)
	if err != nil {
		t.Fatalf("create category %q: %v", name, err)
	}
	return category
}

func mustTrashCategory(t *testing.T, store *Store, id int64) {
	t.Helper()
	if _, err := store.TrashCategory(id); err != nil {
		t.Fatalf("trash category %d: %v", id, err)
	}
}

func mustTrashPrompt(t *testing.T, store *Store, id int64) {
	t.Helper()
	if _, err := store.TrashPrompt(id); err != nil {
		t.Fatalf("trash prompt %d: %v", id, err)
	}
}

func mustVariableKind(t *testing.T, store *Store, promptID int64, name string, kind VariableKind) {
	t.Helper()
	if _, err := store.SetVariableKind(promptID, name, kind); err != nil {
		t.Fatalf("set kind of %q: %v", name, err)
	}
}

func mustVariableOptions(t *testing.T, store *Store, promptID int64, name string, options []string) {
	t.Helper()
	if _, err := store.SetVariableOptions(promptID, name, options); err != nil {
		t.Fatalf("set options of %q: %v", name, err)
	}
}

func mustVariableDefault(t *testing.T, store *Store, promptID int64, name, value string) {
	t.Helper()
	if _, err := store.SetVariableDefault(promptID, name, value); err != nil {
		t.Fatalf("set default of %q: %v", name, err)
	}
}

func mustCount(t *testing.T, store *Store, query string) int {
	t.Helper()
	var count int
	if err := store.db.QueryRow(query).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return count
}

func mustPrompt(t *testing.T, store *Store, categoryID int64, title, text string) Prompt {
	t.Helper()
	prompt, err := store.CreatePrompt(categoryID, title)
	if err != nil {
		t.Fatalf("create prompt %q: %v", title, err)
	}
	if text != "" {
		prompt, err = store.SetPromptText(prompt.ID, text)
		if err != nil {
			t.Fatalf("set text: %v", err)
		}
	}
	return prompt
}

func variableNamesOf(prompt Prompt) []string {
	names := []string{}
	for _, variable := range prompt.Variables {
		names = append(names, variable.Name)
	}
	return names
}

func TestCategoriesAreOrderedByNameAndUniqueWhileLive(t *testing.T) {
	store := openTest(t)
	mustCategory(t, store, "Writing")
	mustCategory(t, store, "email")
	mustCategory(t, store, "Code")

	categories, err := store.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, category := range categories {
		got = append(got, category.Name)
	}
	want := []string{"Code", "email", "Writing"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order %v, want %v", got, want)
		}
	}

	if _, err := store.CreateCategory("EMAIL"); err == nil {
		t.Fatal("a duplicate name differing only in case was accepted")
	} else if !isExpected(err, ErrNameTaken) {
		t.Fatalf("wrong error: %v", err)
	}
	if _, err := store.CreateCategory("  "); !isExpected(err, ErrEmptyName) {
		t.Fatalf("empty name gave %v", err)
	}
}

func TestACategoryInTrashFreesItsName(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	if _, err := store.TrashCategory(category.ID); err != nil {
		t.Fatal(err)
	}
	again := mustCategory(t, store, "Email")
	trash, err := store.ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(trash) != 1 || trash[0].Restorable {
		t.Fatalf("a trashed category whose name is taken stays restorable: %+v", trash)
	}
	if trash[0].Blocked != "Another category holds this name." {
		t.Errorf("blocked reason %q", trash[0].Blocked)
	}
	_ = again
}

func TestACategoryIsFoundByTheStoresCollation(t *testing.T) {
	store := openTest(t)
	deploy := mustCategory(t, store, "Deploy")
	upper := mustCategory(t, store, "É")
	lower := mustCategory(t, store, "é")

	found, err := store.GetCategoryByName("deploy")
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != deploy.ID {
		t.Errorf("deploy found %+v, want %+v", found, deploy)
	}

	upperFound, err := store.GetCategoryByName("É")
	if err != nil {
		t.Fatal(err)
	}
	if upperFound.ID != upper.ID {
		t.Errorf("É found %+v, want %+v", upperFound, upper)
	}

	lowerFound, err := store.GetCategoryByName("é")
	if err != nil {
		t.Fatal(err)
	}
	if lowerFound.ID != lower.ID {
		t.Errorf("é found %+v, want %+v", lowerFound, lower)
	}

	if _, err := store.TrashCategory(deploy.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetCategoryByName("deploy"); !isExpected(err, ErrNotFound) {
		t.Errorf("a trashed category was found: %v", err)
	}
}

func TestPromptsAreListedOldestFirst(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	mustPrompt(t, store, category.ID, "One", "")
	mustPrompt(t, store, category.ID, "Two", "")
	mustPrompt(t, store, category.ID, "Three", "")

	prompts, err := store.ListPrompts(category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 3 || prompts[0].Title != "One" || prompts[2].Title != "Three" {
		t.Fatalf("prompts %+v", prompts)
	}
	if _, err := store.CreatePrompt(category.ID, " "); !isExpected(err, ErrEmptyTitle) {
		t.Errorf("empty title gave %v", err)
	}
}

func isExpected(err error, target error) bool {
	for err != nil {
		if err == target {
			return true
		}
		unwrapped, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = unwrapped.Unwrap()
	}
	return false
}
