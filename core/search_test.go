package core

import (
	"fmt"
	"testing"
)

func TestSearchRanksTheStrongestFieldAndNamesIt(t *testing.T) {
	store := openTest(t)
	code := mustCategory(t, store, "Code Review")
	other := mustCategory(t, store, "Email")
	mustPrompt(t, store, code.ID, "Review this diff", "Check the patch for {{language}} issues.")
	mustPrompt(t, store, other.ID, "Decline a meeting", "Write about code.")

	results, err := store.Search("code")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results %+v", results)
	}
	if results[0].Field != MatchCategory || results[0].Category.Name != "Code Review" {
		t.Errorf("first result %+v", results[0])
	}
	if results[1].Field != MatchText {
		t.Errorf("second result %+v", results[1])
	}
}

func TestSearchReachesAVariableByName(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	mustPrompt(t, store, category.ID, "Decline", "Hi {{name}}, about {{topic}}.")
	results, err := store.Search("topic")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("results %+v", results)
	}
	if results[0].Field != MatchVariable || results[0].Value != "topic" || results[0].MatchID == 0 {
		t.Fatalf("a variable match landed on %+v", results[0])
	}
}

func TestSearchDoesNotMatchAPlaceholderAsText(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Email")
	mustPrompt(t, store, category.ID, "Decline", "Hi {{name}}.")
	results, err := store.Search("name")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Field != MatchVariable {
		t.Fatalf("a placeholder counted as text: %+v", results)
	}
}

func TestSearchSkipsTrashAndCapsTheList(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Ideas")
	for i := 0; i < 25; i++ {
		mustPrompt(t, store, category.ID, fmt.Sprintf("Idea %02d", i), "Write something")
	}
	gone := mustPrompt(t, store, category.ID, "Idea hidden", "Write something")
	mustTrashPrompt(t, store, gone.ID)

	results, err := store.Search("idea")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != SearchLimit {
		t.Fatalf("%d results", len(results))
	}
	for _, result := range results {
		if result.Prompt.ID == gone.ID {
			t.Error("a trashed prompt was found")
		}
	}
	if results[0].Prompt.Title != "Idea 00" {
		t.Errorf("equal scores are not ordered by title: %q", results[0].Prompt.Title)
	}
}

func TestSearchPrefersExactAndPrefixMatches(t *testing.T) {
	store := openTest(t)
	category := mustCategory(t, store, "Ideas")
	mustPrompt(t, store, category.ID, "Weekly planning notes", "")
	mustPrompt(t, store, category.ID, "Plan", "")
	mustPrompt(t, store, category.ID, "A plan for the week", "")

	results, err := store.Search("plan")
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Prompt.Title != "Plan" {
		t.Fatalf("exact title did not rank first: %+v", results)
	}
	if results[1].Prompt.Title != "A plan for the week" {
		t.Fatalf("word match did not outrank a plain substring: %+v", results)
	}
}
