# Find Yourself Implementation Plan

> **Superseded** by `docs/superpowers/specs/2026-12-22-public-gallery-design.md` and its plan: the routes below moved to the public gallery and the `/s/{share_token}` find-yourself routes were removed.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the leaderboard with "find yourself": tap a face or upload a selfie on a session gallery to see that guest's photos.

**Architecture:** Recognition (already built) runs on every photo. The session gallery lists the guests in its photos; a guest's photos come from `photo_faces`. A selfie is stored briefly, matched by a queued job against the event's guests, and its result kept in the cache.

**Tech Stack:** Laravel for Go v0.3.0, Inertia + React + TypeScript, Postgres, the `faces` package (ONNX Runtime).

**Spec:** `docs/superpowers/specs/2026-12-22-find-yourself-design.md`

## Global Constraints

- Never run git; the user commits. Commit messages in English, no `Co-Authored-By` line.
- Match threshold `faces.SameGuest` (0.40); use only the selfie's largest face; never add a selfie to a guest.
- Delete the selfie file whether the search succeeds or fails.
- Selfie: `rule.Required, rule.Max(10*1024), rule.Mimes("image/jpeg", "image/png")`; route `web.Limits{Files: 1, Uploads: 11 << 20}`; `ThrottlePerMinute(10).WithBucket("selfie-searches")`.
- Cache key `selfie-searches:<uuid>`, lifetime 1 h.
- Lists return at most 100 photos, newest first (`captured_at desc, id desc`).
- Run Go tests with `APP_ENV=testing FILESYSTEM_DISK=local`; build with and without cgo.

## Review Focus

- A share token that is expired or unknown → every new route answers 404, like the gallery.
- A guest id from another event → an empty list, never that event's photos.
- A selfie with no face, or an unreadable / huge image → `no_face` / `failed`, file deleted.
- A search id of another event's session → 404.
- A guest merged away after the page loaded → their photos list is empty (200), not an error.

---

### Task 1: Recognize every photo and remove the leaderboard (server)

**Files:**
- Modify: `handlers/photos/photo.go`, `handlers/photos/requests.go`, `models/photo_session.go`, `actions/faces.go`, `routes/web.go`, `routes/api.go`, `resources/css/app.css`, `tests/feature/faces_test.go`, `tests/feature/kiosks_test.go`
- Delete: `handlers/leaderboards/`, `handlers/photosessions/leaderboard/`, `resources/js/pages/Leaderboard.tsx`

- [ ] Replace the test helper `leaderboard` with one that counts photos per guest by SQL (`select count(distinct photo_id) ... group by guest_id order by 1 desc`), keep `assertLeaderboard` renamed `assertPhotoCounts`.
- [ ] Replace `TestOnlyATurnsPosedPhotoCounts` with `TestBothPhotosOfATurnAreRecognized` (one guest in both photos → counts `[2]`); delete board, public-page and `leaderboard=false` tests. Run: fails (counts `[1]`).
- [ ] Queue `RecognizeFaces` for every stored and re-sent photo; drop `Leaderboard` field and `LeaderboardPosition`; delete the leaderboard handlers, routes, page, CSS and ranking code.
- [ ] Run `go test ./...` and `npm run check`: pass.
- [ ] Commit: `feat: recognize every photo and drop the leaderboard`

### Task 2: People in a session and a guest's photos

**Files:**
- Create: `actions/guests.go`, `handlers/guestphotos/photos.go`, `tests/feature/find_yourself_test.go`
- Modify: `handlers/sessiongallery/gallery.go`, `handlers/gallery/demo/demo.go`, `routes/web.go`

**Interfaces:**
- Produces: `actions.SessionPeople(ctx, sessionID uuid.UUID) ([]Person, error)`; `type Person struct { GuestID int64 json:"guest_id"; Thumbnail string json:"thumbnail" }` (data URL); `actions.GuestPhotos(ctx, eventID, guestID int64) ([]models.Photo, error)`; `actions.FoundPhotos(r, photos, lifetime) ([]FoundPhoto, error)` with `FoundPhoto{ID, URL, CapturedAt}`.

- [ ] Tests: `TestASessionGalleryListsThePeopleInItsPhotos` (JSON `people` has the guest), `TestTappingAPersonListsTheirPhotosInTheEvent` (2 sessions with the same face → 3+ photos, newest first), `TestAGuestOfAnotherEventShowsNoPhotos` (empty), `TestPeoplePhotosNeedALiveLink` (unknown token → 404). Fail.
- [ ] Implement; route `GET /s/{share_token}/guests/{guest}/photos` (`Where("guest", routing.Number)`), name `session-gallery.guest-photos`. Page props `people`, `findYourself`; demo: `[]`, `nil`.
- [ ] Tests pass. Commit: `feat: list the people in a session and their photos`

### Task 3: Selfie search

**Files:**
- Create: `actions/selfies.go`, `jobs/find_selfie.go`, `handlers/selfiesearches/searches.go`
- Modify: `jobs/jobs.go`, `routes/web.go`, `tests/feature/find_yourself_test.go`

**Interfaces:**
- Consumes: `actions.GuestPhotos`, `actions.FoundPhotos`.
- Produces: `actions.StartSelfieSearch(ctx, eventID int64, selfie *web.Upload) (uuid.UUID, error)`, `actions.FindSelfie(ctx, id uuid.UUID) error`, `actions.SelfieSearchOf(ctx, id) (SelfieSearch, bool, error)`; `SelfieSearch{EventID int64; Status string; GuestID *int64}`; job `jobs.FindSelfie{SearchID uuid.UUID}` (Tries 1, marks `failed` on error).

- [ ] Tests (queue runs inline in tests): `TestASelfieFindsTheGuestsPhotos` (found + photos), `TestASelfieOfNobodyFindsNothing` (`not_found`), `TestASelfieWithoutAFaceSaysSo` (`no_face`), `TestASelfieIsNeverKept` (no file under `selfies/`, guest gallery unchanged), `TestASearchOfAnotherEventIsNotFound`, `TestASelfieMustBeAnImage` (422). Fail.
- [ ] Implement; routes `POST /s/{share_token}/selfie-searches` and `GET /s/{share_token}/selfie-searches/{search}` (`routing.UUID`).
- [ ] Tests pass. Commit: `feat: find a guest's photos from a selfie`

### Task 4: Gallery UI

**Files:**
- Create: `resources/js/components/gallery/FindYourself.tsx`, `resources/js/gallery/useFindYourself.ts`
- Modify: `resources/js/gallery/types.ts`, `resources/js/gallery/copy.ts`, `resources/js/gallery/gallery.css`, `resources/js/pages/Gallery.tsx`

- [ ] Face row (buttons with thumbnails, `aria-pressed`), selfie button (`<input type="file" accept="image/*" capture="user">`), status line, grid of photos linking to the full image. `fetch` sends `X-XSRF-TOKEN` from the `XSRF-TOKEN` cookie; poll every 1.5 s, stop after 30 s or on unmount.
- [ ] `npm run check`, `npm run build` pass; browser check against the dev server.
- [ ] Commit: `feat: find yourself on the session gallery`

### Task 5: Docs and full check

- [ ] README (face recognition paragraph, routes), `AGENTS.md` note, root `CLAUDE.md` unchanged (kiosk already back to main).
- [ ] Both apps: gofmt, vet, build cgo/nocgo, tests, `npm run check`.
- [ ] Commit: `docs: describe finding yourself`
