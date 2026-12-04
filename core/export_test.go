package core

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestExportFilenameSortsByDate(t *testing.T) {
	at := time.Date(2026, 12, 4, 9, 5, 0, 0, time.UTC)
	if got := ExportFileName(at); got != "promptbox-2026-12-04-0905.json" {
		t.Errorf("filename %q", got)
	}
}

func TestExportAndImportRoundTripIncludingTrash(t *testing.T) {
	store := openTest(t)
	kept := mustCategory(t, store, "Code Review")
	prompt := mustPrompt(t, store, kept.ID, "Review", "Check {{language}} for {{style}}.")
	mustVariableKind(t, store, prompt.ID, "style", VariableChoice)
	mustVariableOptions(t, store, prompt.ID, "style", []string{"strict", "lenient"})
	mustVariableDefault(t, store, prompt.ID, "style", "strict")
	gone := mustCategory(t, store, "Old")
	mustPrompt(t, store, gone.ID, "Retired", "")
	mustTrashCategory(t, store, gone.ID)

	var file bytes.Buffer
	if err := store.Export(&file); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(file.String(), `"promptbox"`) {
		t.Errorf("export marker missing: %s", file.String())
	}
	if !strings.Contains(file.String(), `"text"`) || !strings.Contains(file.String(), `"trashed_at"`) {
		t.Errorf("export keys missing: %s", file.String())
	}
	if strings.Contains(file.String(), `"body"`) {
		t.Errorf("export still carries a body key: %s", file.String())
	}

	restored := openTest(t)
	if err := restored.Import(bytes.NewReader(file.Bytes())); err != nil {
		t.Fatal(err)
	}
	original, err := snapshotInto(t, store)
	if err != nil {
		t.Fatal(err)
	}
	copied, err := snapshotInto(t, restored)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, copied) {
		t.Fatalf("round trip differs\noriginal %+v\ncopied   %+v", original, copied)
	}

	reloaded, err := restored.GetPrompt(prompt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Variables[1].Default != "strict" ||
		!reflect.DeepEqual(reloaded.Variables[1].Options, []string{"strict", "lenient"}) {
		t.Errorf("variable settings lost: %+v", reloaded.Variables[1])
	}
}

func TestImportReplacesEverythingInOneTransaction(t *testing.T) {
	source := openTest(t)
	category := mustCategory(t, source, "Source")
	mustPrompt(t, source, category.ID, "One", "")
	var file bytes.Buffer
	if err := source.Export(&file); err != nil {
		t.Fatal(err)
	}

	target := openTest(t)
	existing := mustCategory(t, target, "Existing")
	mustPrompt(t, target, existing.ID, "Old", "")
	if err := target.Import(bytes.NewReader(file.Bytes())); err != nil {
		t.Fatal(err)
	}
	categories, err := target.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	if len(categories) != 1 || categories[0].Name != "Source" {
		t.Fatalf("categories after import %+v", categories)
	}
}

func TestImportRefusesAFileThatIsNotAnExport(t *testing.T) {
	store := openTest(t)
	for _, body := range []string{
		"not json",
		`{"app":"other"}`,
		`{"promptbox":"promptbox","schema_version":99,"data":{}}`,
	} {
		if err := store.Import(strings.NewReader(body)); !isExpected(err, ErrBadSnapshot) {
			t.Errorf("%q gave %v", body, err)
		}
	}
	if count := mustCount(t, store, `SELECT COUNT(*) FROM categories`); count != 0 {
		t.Errorf("a refused import wrote %d categories", count)
	}
}

func TestImportFailingMidwayLeavesTheDatabaseAsItWas(t *testing.T) {
	store := openTest(t)
	kept := mustCategory(t, store, "Kept")
	mustPrompt(t, store, kept.ID, "One", "")

	snapshot := Snapshot{
		Promptbox:     snapshotMarker,
		SchemaVersion: len(migrations),
		ExportedAt:    time.Now().UTC(),
		Data: SnapshotData{
			Categories: []SnapshotCategory{{ID: 5, Name: "New", CreatedAt: "x", UpdatedAt: "x"}},
			Prompts: []SnapshotPrompt{
				{ID: 6, CategoryID: 5, Title: "Fine", CreatedAt: "x", UpdatedAt: "x"},
				{ID: 7, CategoryID: 404, Title: "Orphan", CreatedAt: "x", UpdatedAt: "x"},
			},
		},
	}
	body, _ := json.Marshal(snapshot)
	if err := store.Import(bytes.NewReader(body)); err == nil {
		t.Fatal("an orphan prompt was imported")
	}
	categories, err := store.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	if len(categories) != 1 || categories[0].Name != "Kept" {
		t.Fatalf("a failed import changed the data: %+v", categories)
	}
}

func snapshotInto(t *testing.T, store *Store) (SnapshotData, error) {
	t.Helper()
	return store.snapshotData("test")
}

func TestCountsCoverEverythingStored(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	mustPrompt(t, store, category.ID, "One", "")
	mustPrompt(t, store, category.ID, "Two", "")
	gone := mustCategory(t, store, "Old")
	mustPrompt(t, store, gone.ID, "Three", "")
	mustTrashCategory(t, store, gone.ID)

	counts, err := store.Counts()
	if err != nil {
		t.Fatal(err)
	}
	if counts.Categories != 2 || counts.Prompts != 3 || counts.Empty() {
		t.Fatalf("counts %+v", counts)
	}
	if !(Counts{}).Empty() {
		t.Error("an empty store does not read as empty")
	}
}

func TestTheDatabasePathUsesThePromptboxDirectory(t *testing.T) {
	dir := t.TempDir()
	env := environment{
		getenv: func(name string) string {
			if name == "XDG_DATA_HOME" {
				return dir
			}
			return ""
		},
		home: func() (string, error) { return dir, nil },
	}
	path, err := resolvePath(env, "XDG_DATA_HOME", ".local/share", "promptbox.db")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "promptbox", "promptbox.db"); path != want {
		t.Errorf("path %q, want %q", path, want)
	}
}
