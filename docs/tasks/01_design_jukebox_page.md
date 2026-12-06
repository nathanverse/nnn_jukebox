# Task 01 — Design: Jukebox page

- **Area:** design
- **Spec:** `docs/spec-v1.md` (§4, §5.2–5.6)
- **Status:** layout defined; style direction set (minimalist); palette set; fonts to be added
- **Design principles:** `docs/design/design-principles.md`

## Goal

Design the main member page. Left: the jukebox player. Right: one component that combines song search and the weekly playlist history. Desktop browser only (Chrome, Firefox, Edge); mobile playback is a non-goal for v1.

## Page layout

```
┌───────────────────────────────────┬───────────────────────────────────────────────┐
│ JUKEBOX (left)                    │ SEARCH + HISTORY component (right)            │
│                                   │ ┌───────────────────────────┬───────────────┐ │
│ [Active listener banner]          │ │ [ Search bar            ] │ HISTORY       │ │
│                                   │ │                           │               │ │
│ WEEK 12 — "Title of the week"     │ │ Songs of the selected     │ Current week ◀│ │
│ (big header)                      │ │ week (or search results)  │ Week 11       │ │
│ description, small images         │ │  · cover  title  artist   │  date · time  │ │
│                                   │ │    album  picked by       │  title        │ │
│ [cover] Now playing               │ │  · ...                    │ Week 10       │ │
│  title / artist / picked by       │ │                           │  date · time  │ │
│  progress bar                     │ │                           │  title        │ │
│  [Play/Pause] [Skip]              │ │                           │ ...           │ │
│                                   │ └───────────────────────────┴───────────────┘ │
└───────────────────────────────────┴───────────────────────────────────────────────┘
```

## 1. Jukebox (left side)

### 1.1 Week header
- Big header at the top of the jukebox: **week order + week title** (e.g. "Week 12 — Title").
- Always shows the **current week**, regardless of which week is selected on the right.
- Below the header: the week's short description and optional small images.

### 1.2 Active listener banner (shown on every page, §5.5)
- Someone listening: "🎧 Linh has the aux" + current song.
- Nobody listening: "Nobody's on the aux. Hit play and it's yours."

### 1.3 Now playing (§5.5)
- Cover, title, artist(s), **who picked it**, progress bar.
- Data comes from the app backend, never from Spotify directly.
- Spotify attribution (logo or link) next to Spotify content (§6.4).

### 1.4 Controls (§5.4)
- **Play** is available to any member while the jukebox is enabled.
- **Pause/Stop** and **Skip** only for the active listener; others see them disabled.
- Admin only: **Enable/Disable** jukebox button.

### 1.5 States to design
| State | What the user sees |
|---|---|
| Idle, nobody listening | Banner "Nobody's on the aux…", Play button |
| I am the active listener | Now playing, Pause, Skip, progress |
| Someone else is listening | Banner with their name, now playing (read-only), Play opens takeover prompt |
| Takeover prompt (§5.5.1) | "Linh is vibing to the jukebox right now. Steal the aux?" — **Steal it 😈** / **Nah, let them vibe** |
| I was stolen from | "Minh stole the aux. Your music has left the building." + **Steal it back** |
| Outside takeover (§5.6) | "Someone else took over the Spotify account" + **Take it back**, last song and position kept |
| Disabled by admin | "Jukebox disabled by admin", Play disabled for everyone (admin sees Enable) |
| Spotify disconnected (admin) | Prompt to reconnect, shows connection expiry |
| No picks yet / all picks played | Empty state (end-of-playlist behavior is an open question, §10 Q3) |

## 2. Search + History component (right side)

One component, two columns inside it.

### 2.1 Left column of the component: search bar and song list
- **Search bar** at the top. Debounced input (§5.2).
- Search results: cover, title, artist(s), album, **Add** button. Duplicate recordings are already collapsed. About 10 results per request.
- **Search and add always add the song to the current week**, even when an older week is selected for viewing.
- Under the search bar: the **song list of the selected week** (cover, title, artist, album, picked by).
  - Default: the **current week**.
  - Clicking a past week in the history shows that week's songs here.
  - Past weeks are read-only (no add; remove not offered).
  - Current week: a member can remove own picks; admin can remove any pick.
- Assumption: while the search box has text, results replace the song list (or overlay it). Return to the song list when the box is cleared. To confirm during design.
- Search bar when viewing a past week: still usable, with a hint "Adds to the current week (Week 12)".

### 2.2 Right column of the component: week history
- Vertical list of weeks, newest first.
- **Current week** entry: labeled **"Current week"** (not week number, date and time). Selected by default and visually marked.
- **Past week** entries show only: **week number**, **date and time**, **small title**. No songs listed here.
- Click an entry to load that week's songs in the left column (§2.1). Selected entry is highlighted.
- Long history scrolls inside the column.

## 3. Content and data needed (from spec §8.1)
- Week: order/number, title, description, `started_at`, small images (`week_images`).
- Pick: title, artists, album, cover, `duration_ms`, picked by (member display name), `played_at`.
- Jukebox state: `enabled`, `playback_status`, active listener, current track, position.

## 4. Roles
- Member: search, add, remove own pick, play/pause/skip (as listener), steal.
- Admin: everything above, plus remove any pick, Enable/Disable, edit week.
- Starting a new week, invites and Spotify connect are on other pages (out of scope here).

## 5. Out of scope for this task
- Login, registration and admin pages.
- Backend and playback logic.
- Mobile layout.

## 6. Visual style
- Style direction: **minimalist**, dark palette. See `docs/design/design-principles.md`.
- Mood reference: `docs/design/jukebox_sample_1.jpeg`. Use its feel (big headline, whitespace, pixel/mono labels, pill buttons) but put the jukebox on the **left**.

Still to define (next input from owner):
- Fonts, spacing, icons (tracked in the principles doc).
- Responsive behavior for narrower desktop windows.
- Motion (takeover prompt, now playing progress).

## 7. Experiment note
This task is the shared brief for the design comparison: one agent builds the page **with** the `frontend-design` skill, one **without**. Both get this same file plus the style input from §6.
