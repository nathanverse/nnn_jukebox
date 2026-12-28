# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack
Existing codebase: React + Vite (TypeScript) frontend in `web/`, static build deployed to Cloudflare Pages. Go backend (not started). Desktop browsers only for the jukebox page.

## Users
Band members (roughly 5–15, invited one by one) who meet weekly. They use the app on desktop browsers, during the meetup and between meetups, to add songs to the week's playlist and to play the shared jukebox. One host (admin) owns the Spotify Premium account, starts each week, and controls the jukebox on/off switch and invites.

## Product Purpose
A small private web app for one band's weekly meetup. Each week the host starts a new week with a title, a short description and optional small images. Members search Spotify and add songs to the current week's playlist. Any member can start the jukebox at any time; it plays the latest week's picks through the host's Spotify account, starting from any song a member chooses and continuing in the order songs were added. Success: members add songs easily, the music keeps playing, and everyone can see what is playing and who picked it. Setup and running cost stay close to zero (domain only).

## Positioning
One shared "aux" for the whole band. Only one member is the active listener at a time, and any other member can steal the aux with a confirmation prompt, while the previous listener cannot refuse. Weekly themed playlists with history. Members never sign in to Spotify; the app plays through the host's account.

## Operating Context
- Playback uses the host's Spotify Premium account, authorized once; the browser page registers as a Spotify playback device (Web Playback SDK) and needs a user click before audio starts.
- Spotify Development Mode limits apply (about 10 search results per request; shared API quota).
- Members join through one-time invite links, then log in with their own username and password.
- Personal, non-commercial use for private meetups.
- Spotify attribution (logo or link) is shown next to Spotify content.

## Capabilities and Constraints
- Search Spotify, add to the current week only; remove own picks (host can remove any).
- Weeks: current week plus history of past weeks (read-only). Only the host starts or edits weeks.
- Jukebox: Play for any member while enabled, any song from the latest week, then the next one in the order added, takeover prompt, recovery after an outside takeover of the Spotify account, host Enable/Disable switch.
- Terminology: "aux", "steal the aux", "week", "pick", "current week".
- Voice: playful copy is already defined in the spec (e.g. "Steal it 😈", "Nobody's on the aux. Hit play and it's yours.").
- Undecided product facts (spec §10): week image storage and limits, pick limits, backend hosting and database, invite expiry, password reset, member removal.
- Full detail: `docs/spec-v1.md`.

## Brand Commitments
The owner has set two visual constraints, recorded in `docs/design/design-principles.md`: a minimalist style and a fixed color palette. The mood reference is `docs/design/jukebox_sample_1.jpeg`, with the jukebox on the left of the page. No name or logo beyond "Jukebox" has been decided.

## Evidence on Hand
- Product spec: `docs/spec-v1.md`.
- Page brief: `docs/tasks/01_design_jukebox_page.md`.
- Design principles and palette: `docs/design/design-principles.md`.
- Mood reference image: `docs/design/jukebox_sample_1.jpeg`.
- Six experimental static pages (with and without the frontend-design skill): `docs/design/experiment/`. These are experiments, not shipped design.
- No real song data, member data, week images, testimonials or usage metrics exist yet; do not fabricate them.

## Product Principles
- Show only what a member needs right now: search, add, play, see what is playing and who picked it.
- The weekly meetup is the unit of the app; the current week is always the default and the only place songs are added.
- Be honest about the shared stream: one active listener at a time, and takeovers and disabled states are always visible and explained.
- Members are trusted friends; keep joining and playing friction low, while the backend enforces every role and takeover rule.
- Stay close to zero cost and zero maintenance.

## Accessibility & Inclusion
No product-specific requirement beyond the palette contrast rules in `docs/design/design-principles.md`.
