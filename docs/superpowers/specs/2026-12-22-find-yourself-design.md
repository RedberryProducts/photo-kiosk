# Find yourself in the event's photos

> **Superseded** by `docs/superpowers/specs/2026-12-22-public-gallery-design.md` and its plan: the routes below moved to the public gallery and the `/s/{share_token}` find-yourself routes were removed.

## Why

The team chose this instead of the leaderboard (PR #53). A guest who opened their photos (QR, number or roast)
should find every other photo of the event they are in, by tapping their face or by uploading a selfie. Roast search
is a separate task (Nikoloz). The final design comes later from Nini; this version uses the gallery's current look.

## Goals

- Every booth photo is recognized: both photos of a session and standalone photos.
- On a session gallery (`/s/{share_token}`), the guests recognized in its photos are shown as face thumbnails. Tapping
  one lists that guest's photos from the same event, newest first.
- On the same page, a guest can upload a selfie and get the photos of the guest it matches.

## Non-goals

- The leaderboard. It is removed everywhere: the kiosk (already done in the merge), the server's public page, the
  kiosk API route, and the ranking queries.
- Roast search, the final visual design, a search on the event gallery without a session link.

## Anti-goals

- A selfie is never kept: the file is deleted as soon as it is searched, and it never joins or changes a guest.
- Nobody can search an event without a valid session link of that event.

## Constraints

- Selfie recognition runs on the queue worker, not in the web request, so only the worker needs the models and
  ~1 GB RAM (see #63).
- Uploads: one JPEG or PNG up to 10 MiB, as for booth photos.
- A selfie matches a guest when its best similarity to any of the guest's fingerprints is at least `faces.SameGuest`
  (0.40). Only the largest face of the selfie is used.
- Results live in the cache (the app's `CACHE_STORE`) for one hour; no migration.

## Approaches

1. **Queue (picked).** The selfie is stored briefly, a job matches it, the page asks every 1.5 s. Keeps the web
   process light; a few seconds of waiting.
2. Synchronous in the request. Instant answer, but every web instance needs the models and the memory.
3. Matching in the browser. Would need a model download on a phone and the guests' fingerprints sent to anyone. Ruled
   out.

## Design

- Server (`ServerWebApp`):
  - `handlers/photos`: every stored photo queues `RecognizeFaces`; the `leaderboard` upload field and
    `models.LeaderboardPosition` go away.
  - Removed: `handlers/leaderboards`, `handlers/photosessions/leaderboard`, their routes, `pages/Leaderboard.tsx` and
    its CSS, `actions.Leaderboard`, `KioskBoard`, `TurnBoard`, `LeaderboardEntry`.
  - Session gallery JSON and page props gain `people` (guests in the session's photos with a face thumbnail as a
    data URL) and, on the page, `findYourself` (`{guestsUrl, selfieUrl}`; `null` on the demo page).
  - `GET /s/{share_token}/guests/{guest}/photos` → that guest's photos in the session's event (none for a guest
    of another event, or one merged away).
  - `POST /s/{share_token}/selfie-searches` (multipart `selfie`) → `202 {id, status: "pending"}`, throttled to 10 a
    minute per client.
  - `GET /s/{share_token}/selfie-searches/{search}` → `{status, photos}`; status is `pending`, `found`, `not_found`,
    `no_face` or `failed`.
  - Photo links in these answers expire with the gallery link, at most after 15 minutes, as the gallery's do.
- Frontend: a "Find yourself" block on `pages/Gallery.tsx` under the actions: the face row, a selfie button
  (`capture="user"`), and a photo grid.

## Left to the builder

Copy wording, layout details, how many photos a list returns (cap it).
