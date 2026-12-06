# Experiment: frontend-design skill vs. no skill

Question: does the `frontend-design` skill (anthropics/skills) improve the jukebox page design?

## Protocol
- Same brief for every agent: `docs/tasks/01_design_jukebox_page.md`, `docs/design/design-principles.md` (palette), `docs/design/jukebox_sample_1.jpeg` (must be viewed), `docs/spec-v1.md`.
- Output: one static `index.html` per agent (inline CSS/JS, mock data).
- Each agent writes only to its own folder and does not read other runs' folders.
- `with-skill`: must invoke the `frontend-design` skill first.
- `without-skill`: must not use or read any skill.

## Layout
```
experiment/
  run-1/{with-skill,without-skill}/index.html
  run-2/{with-skill,without-skill}/index.html
  run-3/{with-skill,without-skill}/index.html
```

## Results
- Run 1: owner preferred without-skill.
- Run 2: pending
- Run 3: pending
