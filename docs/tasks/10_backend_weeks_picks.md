# Task 10 — Backend: Weeks and picks

## Overview
Context: search works (task 08); songs now need a week to go into (`docs/spec-v1.md` 5.3). The `weeks` and `picks` tables exist (migration 00002), so no migration is expected.

Description: the host starts and edits weeks, members add and remove songs, everyone reads past and current weeks.

## What to do
- [ ] **Weeks:** `GET /weeks` (newest first), `GET /weeks/{id}` with its picks, `POST /weeks` (host, starts a new current week), `POST /weeks/current` (host, edits title and description)
- [ ] **Add:** `POST /picks {uri}` adds to the current week, once per week. Track details come from what search returned, never from the browser
- [ ] **Remove:** `POST /picks/{id}/remove`, current week only; a member removes their own picks, a host removes any
- [ ] **Tests** for roles, duplicates, unknown tracks and past weeks

Out of scope: week images (storage undecided, spec open question 1a), pick limits, playback.

## Outcomes
- A host starts a week; it becomes current and the previous one stays readable
- A member adds a searched song and sees their name on it; adding it twice is refused
- A member cannot remove another member's pick or change a week
