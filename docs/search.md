# Search Guide

- Search is global, never category-scoped, and has no scope switch. Nothing is hidden from the result list, so a search that left something out would have no rule to explain it.
- It covers prompt title, category name, prompt text and variable names. Filled values are never searched, because they are not stored; a search that found them would claim data the product deliberately forgets.
- A match on a category name returns that category's prompts, because the category is part of what a prompt is.
- Rank by field: prompt title, then category name, then prompt text, then variable name. Exact and stronger matches outrank partial ones.
- A prompt appears at most once, under its strongest matching field. Equal ranks are ordered by title so identical searches give the same list, and the list stops at 20 results; a broader query should be narrowed rather than scrolled.
- A result opens the exact category and prompt, and never starts an edit.
- The field that matched is highlighted for a few seconds: the prompt text, the variable's row, the title, or the category header strip. It never defaults to the title when the match was elsewhere, because a highlight on the wrong field tells the user something untrue about why the result appeared.
- Selecting a result clears the query, so the user arrives at a clean prompt.
