# Jukebox — Design Principles

Applies to all UI work. Task briefs in `docs/tasks/` refer to this doc for visual style.

## 1. Style: minimalist

- Show only what the member needs right now. Remove anything that does not help them search, add, play or see what is playing.
- Few elements per screen. One clear primary action per area.
- Generous whitespace. Let spacing group content instead of borders, boxes and shadows.
- Restrained palette: neutral base, at most one accent color, used for the primary action and the selected state.
- Typography does the work: size and weight set hierarchy, not decoration. Few font sizes and weights.
- Flat surfaces. No gradients, heavy shadows or ornamental graphics. Album covers and week images are the main imagery.
- Quiet motion: short, subtle transitions only where they explain a change (prompt opens, progress moves, week switches).
- Playful copy from the spec ("Steal it 😈", "Nobody's on the aux") is allowed. The visuals around it stay calm.

## 2. Applied to the jukebox page

- The week header is the one big, loud element. Everything else is smaller and quieter.
- History list: plain text rows (week number, date and time, title). The selected row is marked with the accent color or weight, not a heavy box.
- Song rows: cover, title, artist, album, picked by. No card chrome.
- Controls: Play/Pause/Skip as simple icon or text buttons. Disabled controls fade out instead of disappearing.
- State messages (disabled, stolen, outside takeover) are one line of text plus one button.

## 3. Color palette

Dark theme. `aa2f13` is the only accent.

| Role | Hex | Use |
|---|---|---|
| Background | `#22140b` | Page background |
| Surface | `#531e08` | Selected week row, now-playing panel, hover, takeover prompt |
| Text, primary | `#b99b81` | Titles, artists, body copy |
| Primary / accent | `#aa2f13` | Play and Add buttons, selected-state marker |
| Secondary / muted | `#4c4622` | Dividers, disabled controls, input borders, progress track |
| Text on accent, headings | `#f1e6d8` | Button labels on the accent, the big week header |

Contrast rules:
- `#b99b81` on `#22140b` is about 6.8:1: fine for body text.
- `#aa2f13` on the background is about 2.6:1: use it for fills, icons and markers, never for small text.
- `#4c4622` on the background is about 1.9:1: lines, disabled states and the progress track only, never text.
- Labels on the accent use `#f1e6d8`, not `#b99b81`.

## 4. Reference sample

`docs/design/jukebox_sample_1.jpeg` is the mood reference. Take from it:
- Large, tight grotesk headline with lots of empty space around it.
- A small pixel or monospace face for secondary headings and labels.
- Pill-shaped buttons, small icon row, thin hairline details.
- One strong image (the turntable) as the visual anchor.

Do not copy from it:
- **Placement.** The sample puts the jukebox on the right. In our page the jukebox is on the **left** and the search + history component is on the right (see task 01).
- **Colors.** The sample is black on off-white. Use the palette in section 3.

## 5. Still to define

- Typeface(s) and size scale (the sample suggests a grotesk plus a pixel/mono face)
- Spacing scale and corner radius
- Icon set
