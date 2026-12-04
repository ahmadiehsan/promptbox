package cli

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"promptbox/core"
)

type library struct {
	databasePath string
}

func newLibrary(t *testing.T) *library {
	t.Helper()
	return &library{databasePath: filepath.Join(t.TempDir(), "promptbox.db")}
}

func (l *library) open(t *testing.T) *core.Store {
	t.Helper()
	store, err := core.Open(l.databasePath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

type result struct {
	code   int
	stdout string
	stderr string
}

func (l *library) run(t *testing.T, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, l.databasePath, &stdout, &stderr)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func (l *library) category(t *testing.T, name string) core.Category {
	t.Helper()
	category, err := l.open(t).CreateCategory(name)
	if err != nil {
		t.Fatalf("create category %q: %v", name, err)
	}
	return category
}

func (l *library) prompt(t *testing.T, categoryID int64, title, text string) core.Prompt {
	t.Helper()
	store := l.open(t)
	created, err := store.CreatePrompt(categoryID, title)
	if err != nil {
		t.Fatalf("create prompt %q: %v", title, err)
	}
	prompt, err := store.SetPromptText(created.ID, text)
	if err != nil {
		t.Fatalf("set prompt text %q: %v", title, err)
	}
	return prompt
}

func (l *library) variable(t *testing.T, promptID int64, name string, kind core.VariableKind, options []string, defaultValue string) {
	t.Helper()
	store := l.open(t)
	if _, err := store.SetVariableKind(promptID, name, kind); err != nil {
		t.Fatalf("set kind of %q: %v", name, err)
	}
	if len(options) > 0 {
		if _, err := store.SetVariableOptions(promptID, name, options); err != nil {
			t.Fatalf("set options of %q: %v", name, err)
		}
	}
	if defaultValue != "" {
		if _, err := store.SetVariableDefault(promptID, name, defaultValue); err != nil {
			t.Fatalf("set default of %q: %v", name, err)
		}
	}
}

func useStdin(t *testing.T, content string) {
	t.Helper()
	previous := stdin
	stdin = strings.NewReader(content)
	t.Cleanup(func() { stdin = previous })
}

func countRows(t *testing.T, databasePath, query string, args ...any) int {
	t.Helper()
	db, err := sql.Open("sqlite3", databasePath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer func() { _ = db.Close() }()

	var count int
	if err := db.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}

	return count
}

func promptTitled(t *testing.T, store *core.Store, categoryID int64, title string) core.Prompt {
	t.Helper()
	prompts, err := store.ListPrompts(categoryID)
	if err != nil {
		t.Fatalf("list prompts: %v", err)
	}
	for _, prompt := range prompts {
		if prompt.Title == title {
			return prompt
		}
	}
	t.Fatalf("no prompt titled %q", title)
	return core.Prompt{}
}

func TestFillWritesTheResolvedTextExactly(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "prod deploy", "Write a {{tone}} email about {{topic}}.")
	library.prompt(t, category.ID, "plain", "Ship it.")

	got := library.run(t, "prompt", "fill", "deploy", "prod deploy",
		"--variable", "tone=formal", "--variable", "topic=the release")
	if got.code != 0 {
		t.Fatalf("code %d, stderr %q", got.code, got.stderr)
	}
	if got.stdout != "Write a formal email about the release." {
		t.Errorf("stdout %q", got.stdout)
	}
	if got.stderr != "" {
		t.Errorf("stderr %q", got.stderr)
	}

	plain := library.run(t, "prompt", "fill", "DEPLOY", "plain")
	if plain.code != 0 || plain.stdout != "Ship it." || plain.stderr != "" {
		t.Errorf("plain fill %+v", plain)
	}
}

func TestFillFailsWhenAValueIsMissing(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "greeting", "Hello {{name}}")

	got := library.run(t, "prompt", "fill", "deploy", "greeting")
	if got.code != 1 {
		t.Fatalf("code %d, stderr %q", got.code, got.stderr)
	}
	if got.stdout != "" {
		t.Errorf("stdout %q", got.stdout)
	}
	if got.stderr != "promptbox: missing variables: name\n" {
		t.Errorf("stderr %q", got.stderr)
	}
}

func TestFillFailsWhenAValueIsUnknown(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "greeting", "Hello {{name}}")

	got := library.run(t, "prompt", "fill", "deploy", "greeting",
		"--variable", "name=Ada", "--variable", "tnoe=x")
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}
	if got.stderr != "promptbox: unknown variables: tnoe\n" {
		t.Errorf("stderr %q", got.stderr)
	}
}

func TestFillFailsWhenAValueIsInvalid(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "greeting", "{{draft}}")
	library.variable(t, prompt.ID, "draft", core.VariableBoolean, nil, "")

	got := library.run(t, "prompt", "fill", "deploy", "greeting", "--variable", "draft=yes")
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}
	if got.stderr != "promptbox: invalid values: draft\n" {
		t.Errorf("stderr %q", got.stderr)
	}
}

func TestFillNamesEveryProblemInOrder(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "greeting", "{{draft}} {{tone}}")
	library.variable(t, prompt.ID, "draft", core.VariableBoolean, nil, "")

	got := library.run(t, "prompt", "fill", "deploy", "greeting",
		"--variable", "draft=yes", "--variable", "tnoe=x")
	want := "promptbox: unknown variables: tnoe\n" +
		"promptbox: invalid values: draft\n" +
		"promptbox: missing variables: tone\n"
	if got.code != 1 || got.stdout != "" || got.stderr != want {
		t.Errorf("result %+v, want stderr %q", got, want)
	}
}

func TestFillReportsAnEmptyText(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "blank", "   ")

	got := library.run(t, "prompt", "fill", "deploy", "blank")
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}
	if got.stderr != "promptbox: prompt text is empty\n" {
		t.Errorf("stderr %q", got.stderr)
	}
}

func TestFillSplitsTheFirstEqualsAndTreatsEmptyAsMissing(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "pair", "{{name}}={{x}}")

	empty := library.run(t, "prompt", "fill", "deploy", "pair",
		"--variable", "name=", "--variable", "x=ok")
	if empty.code != 1 || empty.stdout != "" {
		t.Fatalf("result %+v", empty)
	}
	if empty.stderr != "promptbox: missing variables: name\n" {
		t.Errorf("stderr %q", empty.stderr)
	}

	splits := library.run(t, "prompt", "fill", "deploy", "pair",
		"--variable", "name=Ada", "--variable", "x=a=b")
	if splits.code != 0 || splits.stdout != "Ada=a=b" {
		t.Errorf("result %+v", splits)
	}
}

func TestFillUsesABooleanDefaultAndAcceptsAnOverride(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "greeting", "{{draft}}")
	library.variable(t, prompt.ID, "draft", core.VariableBoolean, nil, "true")

	byDefault := library.run(t, "prompt", "fill", "deploy", "greeting")
	if byDefault.code != 0 || byDefault.stdout != "true" {
		t.Errorf("default %+v", byDefault)
	}

	overridden := library.run(t, "prompt", "fill", "deploy", "greeting", "--variable", "draft=false")
	if overridden.code != 0 || overridden.stdout != "false" {
		t.Errorf("override %+v", overridden)
	}
}

func TestPromptAddressingByTitleAndIDAgree(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "prod deploy", "Ship {{env}}.")

	byTitle := library.run(t, "prompt", "show", "deploy", "prod deploy")
	byID := library.run(t, "prompt", "show", strconv.FormatInt(prompt.ID, 10))
	if byTitle.code != 0 || byTitle.stdout != byID.stdout {
		t.Errorf("by title %+v, by id %+v", byTitle, byID)
	}
}

func TestTwoPromptsWithOneTitleListBothIDs(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	first := library.prompt(t, category.ID, "same", "one")
	second := library.prompt(t, category.ID, "same", "two")

	got := library.run(t, "prompt", "trash", "deploy", "same")
	want := fmt.Sprintf("promptbox: 2 prompts are titled \"same\" in category \"deploy\": %d, %d\n",
		first.ID, second.ID)
	if got.code != 1 || got.stdout != "" || got.stderr != want {
		t.Errorf("result %+v, want stderr %q", got, want)
	}
}

func TestAddressingMessages(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "prod deploy", "text")

	noCategory := library.run(t, "prompt", "list", "missing")
	if noCategory.code != 1 || noCategory.stdout != "" {
		t.Fatalf("no category %+v", noCategory)
	}
	if noCategory.stderr != "promptbox: no category named \"missing\"\n" {
		t.Errorf("stderr %q", noCategory.stderr)
	}

	noTitle := library.run(t, "prompt", "show", "deploy", "absent")
	if noTitle.code != 1 || noTitle.stdout != "" {
		t.Fatalf("no title %+v", noTitle)
	}
	if noTitle.stderr != "promptbox: no prompt titled \"absent\" in category \"deploy\"\n" {
		t.Errorf("stderr %q", noTitle.stderr)
	}

	noID := library.run(t, "prompt", "show", "999")
	if noID.code != 1 || noID.stdout != "" {
		t.Fatalf("no ID %+v", noID)
	}
	if noID.stderr != "promptbox: no prompt with ID 999\n" {
		t.Errorf("stderr %q", noID.stderr)
	}
}

func TestANonNumericSingleArgumentIsAUsageError(t *testing.T) {
	library := newLibrary(t)
	library.category(t, "deploy")

	got := library.run(t, "prompt", "show", "deploy")
	if got.code != 2 || got.stdout != "" {
		t.Errorf("result %+v", got)
	}
}

func TestCategoryCreateRenameAndTrash(t *testing.T) {
	library := newLibrary(t)

	created := library.run(t, "category", "create", "Work")
	if created.code != 0 || created.stdout != "" {
		t.Fatalf("create %+v", created)
	}

	renamed := library.run(t, "category", "rename", "work", "Office")
	if renamed.code != 0 {
		t.Fatalf("rename %+v", renamed)
	}

	categories, err := library.open(t).ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	if len(categories) != 1 || categories[0].Name != "Office" {
		t.Fatalf("categories %+v", categories)
	}

	trashed := library.run(t, "category", "trash", "office")
	if trashed.code != 0 {
		t.Fatalf("trash %+v", trashed)
	}
	categories, err = library.open(t).ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	if len(categories) != 0 {
		t.Fatalf("categories after trash %+v", categories)
	}
}

func TestCategoryLookupFollowsTheStoreCollation(t *testing.T) {
	library := newLibrary(t)
	upper := library.category(t, "É")
	lower := library.category(t, "é")

	if got := library.run(t, "category", "trash", "é"); got.code != 0 {
		t.Fatalf("trash %+v", got)
	}

	items, err := library.open(t).ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != lower.ID || items[0].Label != "é" {
		t.Fatalf("Trash %+v", items)
	}
	if _, err := library.open(t).GetCategory(upper.ID); err != nil {
		t.Errorf("É was trashed: %v", err)
	}
}

func TestPromptCreateRenameAndEditText(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "Office")

	created := library.run(t, "prompt", "create", "Office", "Notes")
	if created.code != 0 || created.stdout != "" {
		t.Fatalf("create %+v", created)
	}

	useStdin(t, "Hello {{name}}")
	edited := library.run(t, "prompt", "edit", "office", "Notes", "--text", "-")
	if edited.code != 0 {
		t.Fatalf("edit %+v", edited)
	}

	store := library.open(t)
	prompt := promptTitled(t, store, category.ID, "Notes")
	if prompt.Text != "Hello {{name}}" {
		t.Errorf("text %q", prompt.Text)
	}
	loaded, err := store.GetPrompt(prompt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Variables) != 1 || loaded.Variables[0].Name != "name" {
		t.Errorf("variables %+v", loaded.Variables)
	}

	renamed := library.run(t, "prompt", "rename", strconv.FormatInt(prompt.ID, 10), "Agenda")
	if renamed.code != 0 {
		t.Fatalf("rename %+v", renamed)
	}
	loaded, err = store.GetPrompt(prompt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Title != "Agenda" {
		t.Errorf("title %q", loaded.Title)
	}

	byTitle := library.run(t, "prompt", "rename", "office", "Agenda", "Minutes")
	if byTitle.code != 0 {
		t.Fatalf("rename by title %+v", byTitle)
	}
	loaded, err = store.GetPrompt(prompt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Title != "Minutes" {
		t.Errorf("title %q", loaded.Title)
	}

	textPath := filepath.Join(t.TempDir(), "body.txt")
	if err := os.WriteFile(textPath, []byte("From a file"), 0o644); err != nil {
		t.Fatal(err)
	}
	fromFile := library.run(t, "prompt", "create", "Office", "Memo", "--text", textPath)
	if fromFile.code != 0 {
		t.Fatalf("create from file %+v", fromFile)
	}
	loaded = promptTitled(t, store, category.ID, "Memo")
	memo, err := store.GetPrompt(loaded.ID)
	if err != nil {
		t.Fatal(err)
	}
	if memo.Text != "From a file" {
		t.Errorf("memo text %q", memo.Text)
	}
}

func TestAMissingTextFileLeavesTheLibraryUntouched(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "Office")
	library.prompt(t, category.ID, "Notes", "original")

	missingPath := filepath.Join(t.TempDir(), "absent.txt")
	got := library.run(t, "prompt", "edit", "Office", "Notes", "--text", missingPath)
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}
	store := library.open(t)
	prompt := promptTitled(t, store, category.ID, "Notes")
	if prompt.Text != "original" {
		t.Errorf("text %q", prompt.Text)
	}
}

func TestACreateWithAMissingTextFileLeavesTheCategoryEmpty(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")

	missingPath := filepath.Join(t.TempDir(), "absent.txt")
	got := library.run(t, "prompt", "create", "deploy", "notes", "--text", missingPath)
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}

	prompts, err := library.open(t).ListPrompts(category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 0 {
		t.Errorf("prompts %+v", prompts)
	}
}

func promptHandle(id int64) string {
	return "prompt:" + strconv.FormatInt(id, 10)
}

func categoryHandle(id int64) string {
	return "category:" + strconv.FormatInt(id, 10)
}

func TestTrashListRestorePermanentDeleteAndEmpty(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "prod deploy", "Ship it.")

	if got := library.run(t, "prompt", "trash", "deploy", "prod deploy"); got.code != 0 {
		t.Fatalf("trash %+v", got)
	}

	listed := library.run(t, "trash", "list")
	want := "ID\tTYPE\tLABEL\tCATEGORY\tNOTE\n" +
		fmt.Sprintf("%d\tprompt\tprod deploy\tdeploy\n", prompt.ID)
	if listed.code != 0 || listed.stdout != want {
		t.Errorf("list %+v, want stdout %q", listed, want)
	}

	if got := library.run(t, "trash", "restore", promptHandle(prompt.ID)); got.code != 0 {
		t.Fatalf("restore %+v", got)
	}
	if _, err := library.open(t).GetPrompt(prompt.ID); err != nil {
		t.Errorf("prompt was not restored: %v", err)
	}

	if got := library.run(t, "prompt", "trash", "deploy", "prod deploy"); got.code != 0 {
		t.Fatalf("second trash %+v", got)
	}
	if got := library.run(t, "trash", "permanent-delete", promptHandle(prompt.ID)); got.code != 0 {
		t.Fatalf("permanent delete %+v", got)
	}
	if _, err := library.open(t).GetPrompt(prompt.ID); err == nil {
		t.Error("prompt survived permanent deletion")
	}

	if got := library.run(t, "category", "trash", "deploy"); got.code != 0 {
		t.Fatalf("category trash %+v", got)
	}
	if got := library.run(t, "trash", "empty"); got.code != 0 || got.stdout != "" {
		t.Fatalf("empty %+v", got)
	}
	items, err := library.open(t).ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Errorf("Trash after empty %+v", items)
	}
}

func TestTrashRefusesAnUnknownHandle(t *testing.T) {
	library := newLibrary(t)

	got := library.run(t, "trash", "restore", "prompt:999")
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}
	if got.stderr != "promptbox: no Trash item with handle \"prompt:999\"\n" {
		t.Errorf("stderr %q", got.stderr)
	}
}

func TestTrashRefusesABlockedRestore(t *testing.T) {
	library := newLibrary(t)
	old := library.category(t, "Old")
	library.category(t, "New")

	if got := library.run(t, "category", "trash", "Old"); got.code != 0 {
		t.Fatalf("trash %+v", got)
	}
	library.category(t, "Old")

	got := library.run(t, "trash", "restore", categoryHandle(old.ID))
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}
	if got.stderr != "promptbox: Another category holds this name.\n" {
		t.Errorf("stderr %q", got.stderr)
	}
}

func TestTrashListShowsTheBlockedReason(t *testing.T) {
	library := newLibrary(t)
	old := library.category(t, "Old")

	if got := library.run(t, "category", "trash", "Old"); got.code != 0 {
		t.Fatalf("trash %+v", got)
	}
	library.category(t, "Old")

	listed := library.run(t, "trash", "list")
	want := "ID\tTYPE\tLABEL\tCATEGORY\tNOTE\n" +
		fmt.Sprintf("%d\tcategory\tOld\t\tAnother category holds this name.\n", old.ID)
	if listed.code != 0 || listed.stdout != want {
		t.Errorf("list %+v, want stdout %q", listed, want)
	}
}

func TestTrashHandlesSeparateACategoryAndAPromptWithOneID(t *testing.T) {
	library := newLibrary(t)
	alpha := library.category(t, "Alpha")
	library.category(t, "Beta")
	library.category(t, "Gamma")
	library.category(t, "Trashed")
	for _, title := range []string{"p1", "p2", "p3", "p4"} {
		library.prompt(t, alpha.ID, title, "text")
	}

	if got := library.run(t, "prompt", "trash", "4"); got.code != 0 {
		t.Fatalf("trash prompt %+v", got)
	}
	if got := library.run(t, "category", "trash", "Trashed"); got.code != 0 {
		t.Fatalf("trash category %+v", got)
	}

	items, err := library.open(t).ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	withID := 0
	for _, item := range items {
		if item.ID == 4 {
			withID++
		}
	}
	if withID != 2 {
		t.Fatalf("Trash rows with ID 4: %+v", items)
	}

	if got := library.run(t, "trash", "restore", "prompt:4"); got.code != 0 {
		t.Fatalf("restore prompt %+v", got)
	}
	if _, err := library.open(t).GetPrompt(4); err != nil {
		t.Errorf("prompt 4 was not restored: %v", err)
	}
	items, err = library.open(t).ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Type != core.TypeCategory || items[0].ID != 4 {
		t.Errorf("prompt handle reached the category: %+v", items)
	}

	if got := library.run(t, "trash", "restore", "category:4"); got.code != 0 {
		t.Fatalf("restore category %+v", got)
	}
	if _, err := library.open(t).GetCategory(4); err != nil {
		t.Errorf("category 4 was not restored: %v", err)
	}
	items, err = library.open(t).ListTrash()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Errorf("Trash after both restores %+v", items)
	}
}

func TestPermanentDeleteOfACategoryRemovesItsPromptsAndVariables(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "prod deploy", "Hi {{name}} {{topic}}")

	if got := library.run(t, "category", "trash", "deploy"); got.code != 0 {
		t.Fatalf("trash %+v", got)
	}
	if got := library.run(t, "trash", "permanent-delete", categoryHandle(category.ID)); got.code != 0 {
		t.Fatalf("permanent delete %+v", got)
	}

	if _, err := library.open(t).GetPrompt(prompt.ID); err == nil {
		t.Error("the prompt survived its category")
	}
	if rows := countRows(t, library.databasePath, `SELECT COUNT(*) FROM prompts WHERE id = ?`, prompt.ID); rows != 0 {
		t.Errorf("%d prompt rows survived", rows)
	}
	if rows := countRows(t, library.databasePath, `SELECT COUNT(*) FROM prompt_variables WHERE prompt_id = ?`, prompt.ID); rows != 0 {
		t.Errorf("%d variable rows survived", rows)
	}
	if rows := countRows(t, library.databasePath, `SELECT COUNT(*) FROM categories WHERE id = ?`, category.ID); rows != 0 {
		t.Errorf("%d category rows survived", rows)
	}
}

func TestVariableEditSetsKindOptionsAndDefaultTogether(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "email", "{{audience}}")

	got := library.run(t, "variable", "edit", "deploy", "email", "audience",
		"--default", "client", "--kind", "choice", "--options", "team, client")
	if got.code != 0 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}

	loaded, err := library.open(t).GetPrompt(prompt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Variables) != 1 {
		t.Fatalf("variables %+v", loaded.Variables)
	}
	variable := loaded.Variables[0]
	if variable.Kind != core.VariableChoice {
		t.Errorf("kind %q", variable.Kind)
	}
	if !reflect.DeepEqual(variable.Options, []string{"team", "client"}) {
		t.Errorf("options %v", variable.Options)
	}
	if variable.Default != "client" {
		t.Errorf("default %q", variable.Default)
	}
}

func TestVariableEditSetsOnlyTheDefault(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "email", "{{tone}}")

	got := library.run(t, "variable", "edit", "deploy", "email", "tone", "--default", "formal")
	if got.code != 0 {
		t.Fatalf("result %+v", got)
	}

	loaded, err := library.open(t).GetPrompt(prompt.ID)
	if err != nil {
		t.Fatal(err)
	}
	variable := loaded.Variables[0]
	if variable.Default != "formal" {
		t.Errorf("default %q", variable.Default)
	}
	if variable.Kind != core.VariableText {
		t.Errorf("kind %q", variable.Kind)
	}
}

func TestVariableEditNeedsAFlag(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "email", "{{tone}}")

	got := library.run(t, "variable", "edit", "deploy", "email", "tone")
	if got.code != 2 || got.stdout != "" {
		t.Fatalf("result %+v", got)
	}
	if got.stderr != "promptbox: variable edit needs --kind, --default or --options\n" {
		t.Errorf("stderr %q", got.stderr)
	}
}

func TestVariableFlagNeedsNameAndValue(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "greeting", "Hello {{name}}")

	repeated := library.run(t, "prompt", "fill", "deploy", "greeting",
		"--variable", "name=Ada", "--variable", "name=Grace")
	if repeated.code != 2 || repeated.stdout != "" {
		t.Errorf("repeated %+v", repeated)
	}

	unpaired := library.run(t, "prompt", "fill", "deploy", "greeting", "--variable", "name")
	if unpaired.code != 2 || unpaired.stdout != "" {
		t.Errorf("unpaired %+v", unpaired)
	}
}

type categoryRow struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Prompts int    `json:"prompts"`
}

type promptRow struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type variableRow struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Default string   `json:"default"`
	Options []string `json:"options"`
}

type promptDetail struct {
	ID        int64         `json:"id"`
	Category  string        `json:"category"`
	Title     string        `json:"title"`
	Text      string        `json:"text"`
	Variables []variableRow `json:"variables"`
}

type searchRow struct {
	PromptID     int64  `json:"prompt_id"`
	Title        string `json:"title"`
	Category     string `json:"category"`
	CategoryID   int64  `json:"category_id"`
	MatchedField string `json:"matched_field"`
	MatchedValue string `json:"matched_value"`
}

func decodeJSON(t *testing.T, text string, value any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), value); err != nil {
		t.Fatalf("decode %q: %v", text, err)
	}
}

func TestCategoryListTextAndJSON(t *testing.T) {
	library := newLibrary(t)
	deploy := library.category(t, "deploy")
	archive := library.category(t, "archive")
	library.prompt(t, deploy.ID, "one", "text")

	text := library.run(t, "category", "list")
	want := "ID\tNAME\tPROMPTS\n" +
		fmt.Sprintf("%d\tarchive\t0\n", archive.ID) +
		fmt.Sprintf("%d\tdeploy\t1\n", deploy.ID)
	if text.code != 0 || text.stdout != want {
		t.Errorf("text %+v, want stdout %q", text, want)
	}

	encoded := library.run(t, "category", "list", "--json")
	var rows []categoryRow
	decodeJSON(t, encoded.stdout, &rows)
	wantRows := []categoryRow{
		{ID: archive.ID, Name: "archive", Prompts: 0},
		{ID: deploy.ID, Name: "deploy", Prompts: 1},
	}
	if encoded.code != 0 || !reflect.DeepEqual(rows, wantRows) {
		t.Errorf("json %+v, want %+v", rows, wantRows)
	}
}

func TestPromptListTextAndJSON(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	first := library.prompt(t, category.ID, "one", "text")
	second := library.prompt(t, category.ID, "two", "text")

	text := library.run(t, "prompt", "list", "deploy")
	want := "ID\tTITLE\n" +
		fmt.Sprintf("%d\tone\n", first.ID) +
		fmt.Sprintf("%d\ttwo\n", second.ID)
	if text.code != 0 || text.stdout != want {
		t.Errorf("text %+v, want stdout %q", text, want)
	}

	encoded := library.run(t, "prompt", "list", "deploy", "--json")
	var rows []promptRow
	decodeJSON(t, encoded.stdout, &rows)
	wantRows := []promptRow{{ID: first.ID, Title: "one"}, {ID: second.ID, Title: "two"}}
	if encoded.code != 0 || !reflect.DeepEqual(rows, wantRows) {
		t.Errorf("json %+v, want %+v", rows, wantRows)
	}
}

func TestPromptShowPrintsFieldsVariablesAndText(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "prod deploy", "Write a {{tone}} email for {{audience}}.")
	library.variable(t, prompt.ID, "tone", core.VariableText, nil, "brief")
	library.variable(t, prompt.ID, "audience", core.VariableChoice, []string{"team", "client"}, "team")

	text := library.run(t, "prompt", "show", "deploy", "prod deploy")
	want := fmt.Sprintf("id: %d\ncategory: deploy\ntitle: prod deploy\nvariables:\n"+
		"  tone (text, default brief)\n"+
		"  audience (choice, default team, options team, client)\n\n"+
		"Write a {{tone}} email for {{audience}}.\n", prompt.ID)
	if text.code != 0 || text.stdout != want {
		t.Errorf("text %+v, want stdout %q", text, want)
	}

	encoded := library.run(t, "prompt", "show", strconv.FormatInt(prompt.ID, 10), "--json")
	var detail promptDetail
	decodeJSON(t, encoded.stdout, &detail)
	wantDetail := promptDetail{
		ID:       prompt.ID,
		Category: "deploy",
		Title:    "prod deploy",
		Text:     "Write a {{tone}} email for {{audience}}.",
		Variables: []variableRow{
			{Name: "tone", Kind: "text", Default: "brief"},
			{Name: "audience", Kind: "choice", Default: "team", Options: []string{"team", "client"}},
		},
	}
	if encoded.code != 0 || !reflect.DeepEqual(detail, wantDetail) {
		t.Errorf("json %+v, want %+v", detail, wantDetail)
	}
}

func TestTrashListJSON(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "prod deploy", "Ship it.")
	if got := library.run(t, "prompt", "trash", "deploy", "prod deploy"); got.code != 0 {
		t.Fatalf("trash %+v", got)
	}

	encoded := library.run(t, "trash", "list", "--json")
	var items []core.TrashItem
	decodeJSON(t, encoded.stdout, &items)
	if encoded.code != 0 || len(items) != 1 {
		t.Fatalf("json %+v", encoded)
	}
	item := items[0]
	if item.ID != prompt.ID || item.Type != core.TypePrompt || item.Label != "prod deploy" ||
		item.CategoryName != "deploy" || !item.Restorable {
		t.Errorf("item %+v", item)
	}
}

func TestSearchTextAndJSON(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "prod deploy", "Ship {{env}}.")

	text := library.run(t, "search", "deploy")
	want := "ID\tCATEGORY\tTITLE\tFIELD\n" +
		fmt.Sprintf("%d\tdeploy\tprod deploy\ttitle\n", prompt.ID)
	if text.code != 0 || text.stdout != want {
		t.Errorf("text %+v, want stdout %q", text, want)
	}

	encoded := library.run(t, "search", "--json", "deploy")
	var rows []searchRow
	decodeJSON(t, encoded.stdout, &rows)
	wantRows := []searchRow{{
		PromptID:     prompt.ID,
		Title:        "prod deploy",
		Category:     "deploy",
		CategoryID:   category.ID,
		MatchedField: "title",
		MatchedValue: "prod deploy",
	}}
	if encoded.code != 0 || !reflect.DeepEqual(rows, wantRows) {
		t.Errorf("json %+v, want %+v", rows, wantRows)
	}
}

func TestUsageErrorsExitTwo(t *testing.T) {
	library := newLibrary(t)
	library.category(t, "deploy")

	cases := [][]string{
		{"nonsense", "list"},
		{"category", "nonsense"},
		{"category", "create"},
		{"category", "list", "--bogus"},
		{"prompt", "fill"},
		{"prompt", "create", "deploy"},
		{"variable", "edit", "deploy", "title"},
		{"trash", "restore"},
		{"trash", "restore", "4"},
		{"trash", "restore", "folder:4"},
		{"trash", "permanent-delete", "prompt:x"},
		{"search"},
	}
	for _, args := range cases {
		got := library.run(t, args...)
		if got.code != 2 {
			t.Errorf("%v: code %d, stderr %q", args, got.code, got.stderr)
		}
		if got.stdout != "" {
			t.Errorf("%v: stdout %q", args, got.stdout)
		}
	}
}

func TestHelpExitsZero(t *testing.T) {
	library := newLibrary(t)

	global := library.run(t, "--help")
	if global.code != 0 || !strings.Contains(global.stdout, "category") || global.stderr != "" {
		t.Errorf("global %+v", global)
	}

	object := library.run(t, "prompt", "--help")
	if object.code != 0 || !strings.Contains(object.stdout, "prompt") || object.stderr != "" {
		t.Errorf("object %+v", object)
	}

	missingVerb := library.run(t, "category")
	if missingVerb.code != 2 || missingVerb.stdout != "" || !strings.Contains(missingVerb.stderr, "category") {
		t.Errorf("missing verb %+v", missingVerb)
	}
}

func TestDoubleDashKeepsHelpAsData(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	library.prompt(t, category.ID, "--help", "Ship it.")

	shown := library.run(t, "prompt", "show", "deploy", "--", "--help")
	if shown.code != 0 || shown.stderr != "" {
		t.Fatalf("titled --help %+v", shown)
	}
	if !strings.Contains(shown.stdout, "title: --help") {
		t.Errorf("stdout %q", shown.stdout)
	}

	alone := library.run(t, "prompt", "show", "--", "--help")
	if alone.code != 2 || alone.stdout != "" || strings.Contains(alone.stderr, "Usage") {
		t.Errorf("single --help %+v", alone)
	}
}

func TestPromptShowLeavesOneBlankLineForAnEmptyText(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "blank", "")

	text := library.run(t, "prompt", "show", "deploy", "blank")
	want := fmt.Sprintf("id: %d\ncategory: deploy\ntitle: blank\n\n", prompt.ID)
	if text.code != 0 || text.stdout != want {
		t.Errorf("text %+v, want stdout %q", text, want)
	}
}

func TestPromptShowJSONAlwaysHasVariables(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "plain", "Ship it.")

	encoded := library.run(t, "prompt", "show", strconv.FormatInt(prompt.ID, 10), "--json")
	var detail promptDetail
	decodeJSON(t, encoded.stdout, &detail)
	if detail.Variables == nil {
		t.Fatalf("variables decoded as null: %q", encoded.stdout)
	}
	if len(detail.Variables) != 0 {
		t.Errorf("variables %+v", detail.Variables)
	}
}

func TestReadingCommandsEmitEmptyArrays(t *testing.T) {
	library := newLibrary(t)

	encodedCategories := library.run(t, "category", "list", "--json")
	var categories []categoryRow
	decodeJSON(t, encodedCategories.stdout, &categories)
	if categories == nil {
		t.Errorf("category list emitted null: %q", encodedCategories.stdout)
	}

	encodedTrash := library.run(t, "trash", "list", "--json")
	var items []core.TrashItem
	decodeJSON(t, encodedTrash.stdout, &items)
	if items == nil {
		t.Errorf("trash list emitted null: %q", encodedTrash.stdout)
	}

	encodedSearch := library.run(t, "search", "--json", "nothing")
	var results []searchRow
	decodeJSON(t, encodedSearch.stdout, &results)
	if results == nil {
		t.Errorf("search emitted null: %q", encodedSearch.stdout)
	}

	library.category(t, "deploy")
	encodedPrompts := library.run(t, "prompt", "list", "deploy", "--json")
	var prompts []promptRow
	decodeJSON(t, encodedPrompts.stdout, &prompts)
	if prompts == nil {
		t.Errorf("prompt list emitted null: %q", encodedPrompts.stdout)
	}
}

func TestPromptShowOmitsTheVariableBlockWithoutVariables(t *testing.T) {
	library := newLibrary(t)
	category := library.category(t, "deploy")
	prompt := library.prompt(t, category.ID, "plain", "Ship it.")

	text := library.run(t, "prompt", "show", strconv.FormatInt(prompt.ID, 10))
	want := fmt.Sprintf("id: %d\ncategory: deploy\ntitle: plain\n\nShip it.\n", prompt.ID)
	if text.code != 0 || text.stdout != want {
		t.Errorf("text %+v, want stdout %q", text, want)
	}
}
