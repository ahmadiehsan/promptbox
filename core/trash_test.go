package core

import (
	"testing"
	"time"
)

func TestTrashListsCategoriesAndPromptsMostRecentFirst(t *testing.T) {
	store := openTest(t)
	first := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, first.ID, "Decline", "")
	second := mustCategory(t, store, "Writing")

	if _, err := store.TrashPrompt(prompt.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.TrashCategory(first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.TrashCategory(second.ID); err != nil {
		t.Fatal(err)
	}
	items, err := store.ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("trash holds %d items", len(items))
	}
	if items[0].Label != "Writing" || items[len(items)-1].Label != "Decline" {
		t.Fatalf("order %+v", items)
	}
	if items[0].Type != TypeCategory || items[1].Type != TypeCategory || items[2].Type != TypePrompt {
		t.Fatalf("types %+v", items)
	}
	count, err := store.TrashCount()
	if err != nil || count != 3 {
		t.Fatalf("count %d (%v)", count, err)
	}
}

func TestAPromptInATrashedCategoryCannotBeRestoredAlone(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	mustTrashPrompt(t, store, prompt.ID)
	mustTrashCategory(t, store, category.ID)

	items, err := store.ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	var entry TrashItem
	for _, item := range items {
		if item.Type == TypePrompt {
			entry = item
		}
	}
	if entry.Restorable {
		t.Fatal("a prompt whose category is trashed was offered for restore")
	}
	if err := store.Restore([]RecordRef{entry.Ref()}); !isExpected(err, ErrCategoryInTrash) {
		t.Fatalf("restore gave %v", err)
	}
}

func TestRestoringTheCategoryLeavesAnIndependentDeletionInTrash(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	mustTrashPrompt(t, store, prompt.ID)
	mustTrashCategory(t, store, category.ID)
	if err := store.Restore([]RecordRef{{Type: TypeCategory, ID: category.ID}}); err != nil {
		t.Fatal(err)
	}

	prompts, err := store.ListPrompts(category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 0 {
		t.Fatalf("a prompt deleted on its own came back with the category: %+v", prompts)
	}
	items, err := store.ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !items[0].Restorable || items[0].Type != TypePrompt {
		t.Fatalf("trash %+v", items)
	}
	if err := store.Restore([]RecordRef{items[0].Ref()}); err != nil {
		t.Fatal(err)
	}
	prompts, err = store.ListPrompts(category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 1 || prompts[0].Title != "Decline" {
		t.Fatalf("restored prompts %+v", prompts)
	}
	if len(prompts[0].Variables) != 0 {
		t.Fatalf("list included variables: %+v", prompts[0].Variables)
	}
	detail, err := store.GetPrompt(prompts[0].ID)
	if err != nil || len(detail.Variables) != 1 {
		t.Fatalf("settings not restored: %+v (%v)", detail.Variables, err)
	}
}

func TestPermanentlyDeletingACategoryRemovesItsWholeTree(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	prompt := mustPrompt(t, store, category.ID, "Decline", "{{tone}}")
	mustVariableKind(t, store, prompt.ID, "tone", VariableChoice)
	mustVariableOptions(t, store, prompt.ID, "tone", []string{"brief", "warm"})
	trashed := mustPrompt(t, store, category.ID, "Follow up", "{{topic}}")
	mustTrashPrompt(t, store, trashed.ID)
	if _, err := store.TrashCategory(category.ID); err != nil {
		t.Fatal(err)
	}

	items, err := store.ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	selection := []RecordRef{}
	for _, item := range items {
		selection = append(selection, item.Ref())
	}
	if err := store.PermanentlyDelete(selection); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"categories", "prompts", "prompt_variables", "prompt_variable_options"} {
		var count int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Errorf("%s kept %d rows", table, count)
		}
	}
}

func TestRestoreIsRefusedWhenAnySelectedItemIsBlocked(t *testing.T) {
	store := openTest(t)
	free := mustCategory(t, store, "Email")
	taken := mustCategory(t, store, "Writing")
	mustTrashCategory(t, store, taken.ID)
	mustCategory(t, store, "Writing")
	mustTrashCategory(t, store, free.ID)

	selection := []RecordRef{
		{Type: TypeCategory, ID: free.ID},
		{Type: TypeCategory, ID: taken.ID},
	}
	if err := store.Restore(selection); err == nil {
		t.Fatal("a selection holding a blocked row was restored")
	}
	items, err := store.ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("a refused restore restored the rest: %+v", items)
	}
}

func TestCleanupRemovesOnlyOldTrash(t *testing.T) {
	store := openTest(t)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }
	old := mustCategory(t, store, "Old")
	recent := mustCategory(t, store, "Recent")
	mustTrashCategory(t, store, old.ID)

	now = now.Add(40 * 24 * time.Hour)
	mustTrashCategory(t, store, recent.ID)

	removed, err := store.CleanupTrash(TrashLifetime)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Errorf("removed %d", removed)
	}
	items, err := store.ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Label != "Recent" {
		t.Fatalf("trash %+v", items)
	}
}
