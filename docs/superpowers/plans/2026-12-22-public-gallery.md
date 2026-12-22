# Public Gallery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Gallery 07 public gallery with report numbers, number / word search, face picker and selfie search.

**Architecture:** Inertia pages whose list state lives in the URL; one server query (`actions.Visits`) feeds the gallery, search results, face results and Previous / Next. Recognition and selfie matching reuse the `faces` package.

**Tech Stack:** Laravel for Go v0.3.0, Inertia + React + TypeScript, Postgres, ONNX Runtime.

**Spec:** `docs/superpowers/specs/2026-12-22-public-gallery-design.md`

## Global Constraints

- Never run git; the user commits. English commit messages, no `Co-Authored-By`.
- Copy and layout follow the handoff prototype (`Gallery.html`) and screens 01–84; mobile first (390, 320 px).
- Hours in `Asia/Tbilisi`. Page size 12. Report numbers shown as `#` + 4 digits.
- Selfie: one face only, `faces.SameGuest`, never stored past its search, never joins a guest.
- `face_search` off by default; off hides selfie and the face picker and their routes answer 404.
- Go tests: `APP_ENV=testing FILESYSTEM_DISK=local go test ./...`, with and without cgo.

## Review Focus

- A list opened before new visits arrive keeps its pages (`until`).
- Previous / Next cross page boundaries and keep hour, view, words and guest.
- `0`, `#`, `12345`, `abc#` in the find field → "Check your Damage Report number" / word search, never a crash.
- Two kiosks completing at once never get the same number.
- A selfie with two faces → `many_faces`, file deleted.

---

### Task 1: Report numbers
- [ ] Test: completing sessions numbers them 1, 2 per event; a retry keeps its number; the complete response has `report_number`; the gallery page shows `report.number` `"0001"`.
- [ ] Migration `report_number` (unique `event_id, report_number`), assign in `CompletePhotoSession` with `pg_advisory_xact_lock(7, event_id)`.
- [ ] Kiosk: `CompleteSession` returns the number, relay answers `{url, number}`, `deliverSession` returns it, receipt prints it (local counter only without one). Vitest + Go tests.
- [ ] Commit `feat: number booth visits on the server`

### Task 2: Public gallery, find, visit navigation
- [ ] Tests: page props (cards, hours, pages, until); hour filter; `until` pins the list; number find redirects; bad number warns; words list; visit permalink; Previous / Next across a page boundary; JSON kept.
- [ ] `actions.Visits`, handlers `publicgallery` (Index, Show, Find), page `PublicGallery.tsx`, Gallery header/back/nav props.
- [ ] Commit `feat: browse the party gallery and find a visit by number`

### Task 3: Faces on visits
- [ ] Tests: photo size stored; people ordered posed left→right then candid-only; solo flag; guest visits endpoint (exclude, limit 3, total); list `guest=` with relative boxes and `candid_only`; `face_search` off → no people, 404.
- [ ] Migration `photos.width/height`, `events.face_search`; admin checkbox; `WhichOneAreYou.tsx`, card marks.
- [ ] Commit `feat: pick your face to see more from your night`

### Task 4: Selfie
- [ ] Tests: event-scoped routes; `many_faces`; disabled event 404; found → guest id.
- [ ] Dialog flow components; navigate to `?guest=&view=coverup&found=selfie`.
- [ ] Remove the `/s/{token}` find-yourself routes and component.
- [ ] Commit `feat: find your visits with a selfie`

### Task 5: Docs and checks
- [ ] README, AGENTS, CLAUDE.md (kiosk receipt number); both apps full checks; browser run at 390 / 320 / 1440.
