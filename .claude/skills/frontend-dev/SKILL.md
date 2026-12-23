---
name: frontend-dev
description: Rules for any work on the web frontend (web/). Use before adding or changing a page, component, layout, style or visible text, including the frontend half of a full-stack feature. The owner reviews screenshots before anything is implemented.
---

# Frontend dev

The owner approves what a screen looks like before it is built.

## Flow

1. Read `docs/design/DESIGN.md`, the task file and `web/public/prototype.html`.
2. Make a throwaway mock of each new or changed screen, using the real styles and sample data. Keep it uncommitted: a static page in the scratchpad, or local edits in `web/` that you do not commit.
3. Screenshot it with Playwright at desktop size (1280x760, `deviceScaleFactor: 2`), including the states that look different (empty, error, host and member).
4. Send the screenshots in the chat and ask the owner to approve them. **Stop and wait.** No frontend implementation before they say yes; backend work may continue if it does not depend on the answer.
5. If they ask for changes, update the mock and send new screenshots.
6. After approval, implement, run `npm run lint` and `npm run build` in `web/`, and screenshot the real pages with a mocked API.
7. Send those screenshots and point out any difference from the approved mock. Open a PR only after the owner approves.

Notify the owner as `CLAUDE.md` says if they seem to be away.
