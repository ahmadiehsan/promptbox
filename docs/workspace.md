# Workspace Guide

Rules for how the user moves through the product.

- One persistent workspace. Normal prompt work never navigates to a new page.
- Draw only what has content: with no category open the sidebar stands alone; with no prompt open the detail panel is absent. Selecting a category never selects a prompt.
- Lists select; detail areas edit. A click in a list never becomes an input. The only input in a list is a temporary creation row, and only after an explicit create action.
- The sidebar separates creation actions at its top from destinations at its bottom. A destination never sits among the actions.
- Esc is a way home, not a step back. It dismisses the transient interaction first — a popover, an inline editor, the search results — then returns to the default view in one press, closing the prompt and category together. A close control in the detail panel and one in the category header do the same at their level, and closing never deletes.
- An editor occupies exactly the space of the value it replaces. The layout never reflows while the user types.
- An input takes a press anywhere in its box, padding included, not only on its text.
- A press outside an input takes the keyboard focus away from it, so the in-place edit commits.
- A control the pointer can press shows the hand cursor. A text input keeps the text cursor.
- Enter, Tab and a click outside commit an inline edit. Esc is the only way to leave one without committing: it puts the previous value back and saves nothing. The prompt text saves as it is typed, so Esc does nothing there and must not close the prompt.
- Wording: one word when one word carries the meaning, no redundant explanation, and no notice for a successful save. Copy confirms in place, never as a toast or a banner.
- The layout stays usable on a 16-inch monitor, and the detail panel keeps the majority of the width, because it is where the work happens.
