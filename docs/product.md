# Product Guide

Promptbox is a single-user, local-first application for storing prompts and turning one into the text the user needs, filled in. The resolved text is the product's only output.

- No account, no network call, no model call, no synchronization.
- The desktop UI and a command line are the two interfaces. The core is interface-neutral, so another one is an adapter and never a rework.
- The single user is technically proficient: technical detail is welcome behind a control, never first.

## Goals

- Make storing a prompt and getting its filled text fast and low-friction.
- Keep the interface clean and compact on a 16-inch monitor.
- Avoid unnecessary pages, modals, confirmations, navigation and settings.
- Edit in place in detail areas, and create inline in list areas.
- Auto-save with no Save button.
- Support typed variables — text, boolean, choice — with an optional default.
- Keep Copy one click away, and unavailable until the result is complete.
- Group prompts into categories.
- Provide a Trash with restore and permanent deletion, and never leave an orphan record.
- Search globally across prompt titles, prompt text, variable names and category names.
- Ship as a lightweight standalone binary over a local SQLite database.
- Keep every rule in the core, so a second interface costs an adapter and no rework.

## Non-goals

A change that adds one of these is a change of product:

- Multi-user collaboration, cloud sync, accounts or authentication.
- A preferences system. Settings holds the theme, Export and Import, and nothing else.
- Custom themes or font configuration.
- Complex permissions, notifications or reminders.
- Sending a prompt to a model, executing it, or calling any API.
- Prompt version history, A/B variants or diffing.
- Tags, priorities, favourites, or grouping deeper than category and prompt.
- A configurable dashboard or a general-purpose prompt-management suite.
- Git integration or any other development-tool integration.
- Remote or networked access of any kind.
- A third interface: no MCP server, HTTP endpoint or other surface.

## Principles

Each principle settles a choice the guides leave open:

- Simple beats feature-rich.
- Fast beats configurable.
- Inline beats navigational.
- Local beats remote.
- Automatic beats manual saving.
- Recoverable trashing beats confirmation-heavy deletion.
- Permanent deletion is safe and atomic.
- The resolved text is the product's output; everything else exists to produce it.
- A prompt's text is its identity, and its variables live in that text.
- Lists are for choosing; detail areas are for changing.
- Errors are readable first and diagnosable second, never hidden.
- Search finds information wherever it lives in the application's data.
- The UI never makes the user leave the current context unnecessarily.
- The product should feel like a fast personal tool, not an enterprise prompt library.

## UX principles

- Minimize clicks and redundant explanation.
- Use one word when one word carries the meaning.
- Use no unnecessary animation and no unnecessary confirmation.
- Stay comfortable on a 16-inch monitor.
- Feel closer to a simple file manager than to a prompt marketplace.
