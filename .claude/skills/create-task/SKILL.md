---
name: create-task
description: Create a task file under docs/tasks/ following the project naming and section convention. Use whenever the user asks to create, add, write, or draft a task (e.g. "create a task for...", "add a backend task", "make a task").
---

# Create task

Every task lives in `docs/tasks/` as one markdown file. Always follow this convention.

## File name

`[index]_[area]_[description].md`

- **index**: two-digit, zero-padded, next number after the highest existing index in `docs/tasks/` (top level only; ignore `backlog/`). Example: highest is `01` → use `02`. Never reuse or skip.
- **area**: exactly one of `design`, `frontend`, `backend`.
- **description**: short snake_case summary, lowercase, no spaces (e.g. `jukebox_page`, `spotify_oauth`).

Example: `docs/tasks/02_backend_spotify_oauth.md`

If the work spans several areas, split into one task per area. If the area is unclear, ask the user.

## File content

Start with a title line: `# Task [index] — [Area]: [Short title]`

Then these sections, in order, all required:

1. `## Overview` — context (why this exists, related spec/docs/tasks, constraints) and a description of what the task is.
2. `## What to do` — concrete steps or checklist (`- [ ]`) an agent can execute. Include out-of-scope items when useful.
3. `## Outcomes` — observable results that mean the task is done (acceptance criteria). Verifiable, not vague.

Extra sections (e.g. Out of scope, References, Open questions) are allowed after `Outcomes` only if needed. Keep it short; do not pad.

## Steps

1. List `docs/tasks/` to find the next index.
2. Pick area and description; build the file name.
3. Write the file with the three required sections.
4. Tell the user the path created. Do not start doing the task.

## Template

```markdown
# Task NN — Area: Short title

## Overview
Context: ...
Description: ...

## What to do
- [ ] ...

## Outcomes
- ...
```
