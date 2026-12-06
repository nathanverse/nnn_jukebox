---
name: Jukebox
description: A dark, flat, quiet shared-aux page for one band's weekly meetup, with one loud week headline and everything else small.
colors:
  night-room: "#22140b"
  rehearsal-brown: "#531e08"
  worn-tan: "#b99b81"
  amp-red: "#aa2f13"
  amp-red-hover: "#bd3517"
  dim-olive: "#4c4622"
  warm-paper: "#f1e6d8"
typography:
  display:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "clamp(48px, min(5.4vw, 8.2vh), 92px)"
    fontWeight: 500
    lineHeight: 0.95
    letterSpacing: "-0.04em"
  title:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "24px"
    fontWeight: 500
    lineHeight: 1.15
    letterSpacing: "-0.02em"
  lead:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "16px"
    fontWeight: 500
    lineHeight: 1.4
  body:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.4
  meta:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 400
    lineHeight: 1.4
  label:
    fontFamily: "Pixelify Sans, ui-monospace, monospace"
    fontSize: "16px"
    fontWeight: 500
    lineHeight: 1.4
    letterSpacing: "0.02em"
rounded:
  xs: "4px"
  sm: "6px"
  md: "8px"
  lg: "14px"
  pill: "999px"
spacing:
  s1: "4px"
  s2: "8px"
  s3: "12px"
  s4: "16px"
  s5: "24px"
  s6: "32px"
  s7: "48px"
components:
  button-primary:
    backgroundColor: "{colors.amp-red}"
    textColor: "{colors.warm-paper}"
    typography: "{typography.body}"
    rounded: "{rounded.pill}"
    padding: "0 24px"
    height: "36px"
  button-primary-hover:
    backgroundColor: "{colors.amp-red-hover}"
  button-ghost:
    backgroundColor: "transparent"
    textColor: "{colors.worn-tan}"
    typography: "{typography.body}"
    rounded: "{rounded.pill}"
    padding: "0 24px"
    height: "36px"
  button-ghost-hover:
    backgroundColor: "{colors.rehearsal-brown}"
    textColor: "{colors.warm-paper}"
  now-playing-panel:
    backgroundColor: "{colors.rehearsal-brown}"
    textColor: "{colors.worn-tan}"
    rounded: "{rounded.lg}"
    padding: "16px 24px 24px"
  search-input:
    backgroundColor: "transparent"
    textColor: "{colors.warm-paper}"
    typography: "{typography.lead}"
    height: "44px"
  song-row:
    backgroundColor: "transparent"
    textColor: "{colors.worn-tan}"
    rounded: "{rounded.md}"
    padding: "12px 8px"
  song-row-hover:
    backgroundColor: "{colors.rehearsal-brown}"
  history-item-selected:
    backgroundColor: "{colors.rehearsal-brown}"
    textColor: "{colors.warm-paper}"
    rounded: "{rounded.md}"
    padding: "12px 8px 12px 24px"
---

# Design System: Jukebox

## Overview

**Creative North Star: "The Rehearsal Room Late at Night"**

A dark brown room with the amps still warm. The page is one shared aux for a small band: lights low, one loud thing on the wall (the week headline), and everything else speaking at conversation volume. Type does the work of hierarchy; fills, hairlines and spacing do the work of grouping. The system is minimalist by the owner's binding rule: show only what a member needs right now, with one accent used for the primary action and the selected state.

Density is calm. The big headline sits in generous empty space, songs and history are plain text rows with no card chrome, and the one tonal panel (now playing) is the only block that reads as an object. Playful copy ("Steal it", "Nobody's on the aux") is allowed to carry the personality; the visuals around it stay still.

**Key Characteristics:**
- Dark, warm, low-contrast-by-design surfaces; one red accent.
- One loud element per page (the week headline); everything else is 12 to 24px.
- Flat: tonal fills and hairlines only, no shadows, no gradients.
- Grotesk for reading, a small pixel face for list headings and labels.
- Pill buttons, soft-cornered rows, thin dividers.
- Album covers and week images are the only imagery, flat generated or supplied art in the palette.

## Colors

A closed six-colour palette set by the owner; a seventh value (amp-red-hover) is a one-step lift of the accent used only for button hover. No other colours are introduced.

### Primary
- **Amp Red** (#aa2f13): the only accent. Fills for Play, Add and other primary pills, the playing-song dot, the selected-history dot, and text selection. Never small text.

### Neutral
- **Night Room** (#22140b): page background.
- **Rehearsal Brown** (#531e08): surface. Now-playing panel, hover and selected row fills, takeover prompt, cover placeholder, ghost-button hover.
- **Worn Tan** (#b99b81): primary text. Body copy, artists, albums, secondary lines, ghost-button label and outline, placeholder text, search icon.
- **Warm Paper** (#f1e6d8): headings and text on accent. The week headline, titles, picker names, button labels on Amp Red, progress fill, focus ring.
- **Dim Olive** (#4c4622): muted. Dividers, input underline, panel hairlines, progress track, disabled outlines, scrollbar thumb. Never text.
- **Amp Red Hover** (#bd3517): hover state of primary pills only.

### Named Rules
**The One Accent Rule.** Amp Red marks the primary action and the selected or playing state, and nothing else. If two things on a screen are red and neither is a button or a state marker, one of them is wrong.

**The Muted Is Not Text Rule.** Dim Olive (about 1.9:1 on Night Room) carries lines, tracks and disabled states only. Amp Red (about 2.6:1) carries fills, icons and markers only. Text is Worn Tan (about 6.8:1) or Warm Paper; labels on Amp Red are Warm Paper, never Worn Tan.

## Typography

**Display / Body Font:** Schibsted Grotesk (with system-ui, sans-serif)
**Label Font:** Pixelify Sans (with ui-monospace, monospace)

**Character:** A tight, confident grotesk for the loud headline and a quiet reading voice, with a small pixel face borrowed from the owner's mood reference for list headings and labels. Size and weight set hierarchy; only weights 400 and 500 are used.

### Hierarchy
- **Display** (500, clamp(48px, min(5.4vw, 8.2vh), 92px), 0.95, -0.04em): the week headline only. The "Week N" line above the title is set in Worn Tan, the title in Warm Paper.
- **Title** (500, 24px, 1.15, -0.02em): the now-playing song title.
- **Lead** (500 for titles, 400 for prose, 16px, 1.4 to 1.5): status notices, song titles in rows, the week description (max 52ch), search input text.
- **Body** (400, 14px, 1.4): artists, albums, picked-by lines, button labels (500), history entries.
- **Meta** (400, 12px, tabular numerals for times): progress times, hints, counts, attribution.
- **Label** (Pixelify Sans 500, 16px, 0.02em): list headings ("This week's picks", "History", search results). Also used at 12px in the prototype-only state switcher.

### Named Rules
**The One Loud Voice Rule.** Display size appears once per page. Nothing else exceeds 24px.

**The Two Weights Rule.** 400 for reading, 500 for emphasis. No bold, no italics, no uppercase labels.

## Layout

A two-column page at full viewport height: jukebox column left (5fr, min 440px) and search plus history right (7fr, min 560px), switching to 6fr / 7fr under 1300px. Desktop only, with a 1000px minimum width and horizontal scroll below it. The jukebox column stacks status notice, week headline and description, flexible space, then the now-playing panel at the bottom. The right column is a single hairline-bordered panel: a song list column (rows capped at 720px) beside a 168px history column.

Spacing is a 4px-based scale: 4, 8, 12, 16, 24, 32, 48. Column padding is 24px top and 48px sides; rows use 12px vertical and 8px horizontal padding with 16px column gaps. Whitespace and hairlines group content; boxes do not. The right column reflows song rows to a two-line layout when its container is narrower than 520px.

**The Jukebox Left Rule.** The jukebox is on the left and search plus history is on the right. This is an owner decision recorded in the design principles, deliberately opposite to the mood reference image.

## Elevation & Depth

Flat. The build uses no box-shadows for elevation and no gradients. Depth is tonal: Rehearsal Brown fills lift a panel, row or selected item off Night Room, and Dim Olive hairlines separate columns and rows. The only inset shadow is a 1px ring used to draw the ghost-button outline, not to lift anything.

### Named Rules
**The Flat Always Rule.** Surfaces do not gain shadows at rest or on hover. State changes by fill (Night Room to Rehearsal Brown) or by a small colour lift, never by a drop shadow.

## Shapes

Soft but not bubbly. Buttons are full pills (999px). The now-playing panel is 14px. Covers are 8px at large sizes (now-playing, week images) and 4px in list rows; rows and history items are 8px; the small Remove control is 6px. The playing and selected markers are 7px round dots. Progress track is 4px tall with 2px ends. Dividers are 1px hairlines in Dim Olive, softened to 55% opacity between song rows. Covers are flat generated art (circles, bars, waves, triangles) built only from the six palette colours.

## Components

### Buttons
- **Shape:** full pill (999px), 36px tall by default, 32px small (16px side padding), 40px large (16px text); 24px side padding at default and large.
- **Primary:** Amp Red fill (#aa2f13), Warm Paper label, 14px weight 500. Hover lifts to #bd3517.
- **Ghost:** transparent with a 1px Worn Tan inset ring and Worn Tan label. Hover fills Rehearsal Brown and turns the label Warm Paper.
- **Press / Disabled:** active scales to 0.97 over 200ms. Disabled drops to a Dim Olive ring, transparent fill, 45% opacity and a not-allowed cursor; disabled controls fade, they do not disappear.
- **Focus:** 2px Warm Paper outline, 2px offset, on every focusable element.

### Now-Playing Panel (signature)
Rehearsal Brown block, 14px corners, padding 16px 24px 24px. An 88px cover, a 24px title, artist and a "Now playing · Picked by" line (name in Warm Paper 500), then a 4px progress bar with 12px tabular times (Warm Paper fill on a Dim Olive track), then pills for Play or Pause and Skip with a Spotify attribution link at the far end. Unavailable states dim the cover and text to 50% and turn the fill Worn Tan.

### Inputs / Fields
- **Style:** no box. Transparent background, a single 1px Dim Olive underline, 44px tall, 16px Warm Paper text, 18px line search icon at the left, Worn Tan placeholder.
- **Focus:** underline shifts to Worn Tan; no glow.

### Song Rows
Plain text rows with no card chrome: a 44px cover (4px corners), title (16px 500, Warm Paper, single-line ellipsis) over artist and album (14px), a "Picked by" column with the name in Warm Paper 500, and an action slot (Add pill, or a quiet text Remove). Rows are separated by a 1px hairline and fill Rehearsal Brown on hover. The currently playing row shows a 7px Amp Red dot before the title, pulsing from 100% to 35% opacity over 1.6s.

### History List
Plain text entries in a 168px column behind a left hairline: week number (Warm Paper 500), date in tabular 12px, title in 14px. The selected entry is a Rehearsal Brown fill with a 7px Amp Red dot at the left; the current week is labelled in Warm Paper 500. No heavy boxes.

### Status Notice
One line of 16px Warm Paper text (max 46ch) with an optional 14px Worn Tan sub-line and at most one or two pills beneath. Enters with a 350ms rise of 6px and fade.

### Motion
Short and quiet: 200ms for colour, background and opacity changes, 300 to 350ms for entering notices and list swaps, easing cubic-bezier(.16,1,.3,1), progress moves linearly at 1s. All animation and transitions are removed under prefers-reduced-motion.

## Do's and Don'ts

### Do:
- **Do** keep to the six owner palette colours (plus the amp-red-hover lift); Night Room is always the page background.
- **Do** use Warm Paper for button labels on Amp Red and for headings; use Worn Tan for body text.
- **Do** keep Amp Red to primary pills, the playing dot and the selected marker.
- **Do** let spacing and 1px Dim Olive hairlines group content instead of boxes or shadows.
- **Do** give every state message one line of text plus at most one or two buttons; fade disabled controls rather than hiding them.
- **Do** keep the jukebox column on the left and search plus history on the right.
- **Do** keep one display-size headline per page and set everything else at 24px or below.

### Don't:
- **Don't** use Amp Red for small text (about 2.6:1 on Night Room); it is for fills, icons and markers.
- **Don't** use Dim Olive for any text (about 1.9:1); it is for lines, tracks and disabled outlines.
- **Don't** add drop shadows, gradients or ornamental graphics; depth is tonal.
- **Don't** wrap song rows or history entries in cards.
- **Don't** introduce a second accent, or additional font weights beyond 400 and 500.
- **Don't** carry the prototype state switcher (the pill bar of mock states at the bottom of the page) into production; it is scaffolding with its own ring and fixed placement.
