# Public gallery with number, selfie and face search

Replaces `2026-12-22-find-yourself-design.md`. Source: the Gallery 07 handoff (Features.pdf pp. 1–15, prototype,
screens 01–84).

## Why

From December 24 the party gallery is one public collection: every completed booth visit as a card. Guests find their
visit by QR, report number, roast words (Nikoloz) or a selfie, and from any visit they can pick their face to see
their other visits. Deadline: December 24–25, 2026.

## Goals

1. **Public gallery page** at `/gallery/{slug}`: hero, Breakdown / Cover-Up switch, hour filter (Tbilisi time),
   numbered pages, one card per completed visit (photo, `#0257`, local time, three-line roast), newest first, header
   "Find my photos".
2. **Report numbers** assigned by the server per event when a session completes (1, 2, 3…), returned to the kiosk,
   printed on the receipt, shown as `#0257`, searchable as `257`, `0257`, `#0257`.
3. **Find my photos dialog**: one field for a number or roast words, "Find me by selfie". A number opens the visit;
   words show a filtered list (the matching itself is Nikoloz's; this builds a plain word match he can replace).
4. **Visit page** (the existing `Gallery` page) for both the QR link `/s/{token}` and a public permalink
   `/gallery/{slug}/{number}`: Full gallery / Back to results, Previous / Next across the current list and pages.
5. **Which one are you?** under the photo actions: one portrait per recognized guest (posed shot left to right, then
   candid-only), none selected; a solo visit selects itself. Selecting shows **More from your night**: up to three
   other visits, "N other visits · 2N photos", See all.
6. **Find me by selfie**: choose source → review → Looking for you (Cancel) → **Possible matches** list of visits
   (Cover-Up first) with the guest's portrait, Try another selfie, End search. Errors: no clear face, more than one
   face ("Just you, please"), no close matches, cannot open, interrupted, unavailable.
7. **Yellow circle** on the guest's face in matching cards; "In Breakdown" when they appear only in the candid.
8. **Per-event switch** `face_search` (admin, off by default). Off hides selfie and "Which one are you?".

## Non-goals

- Roast ranking (Nikoloz), stored damage details, gallery close, withdrawing visits, the 25 December homepage switch.
- Marks inside saved / shared images (never allowed).

## Anti-goals

- A selfie never joins a guest and is deleted after its search. A selfie with several faces is refused, not guessed.
- Cards never jump while browsing: a list is pinned to the moment it was opened (`until`).

## Approach

Inertia pages with the list state in the URL (`view`, `hour`, `page`, `q`, `guest`, `until`), so Back and Previous /
Next restore the list for free. Alternative (client state over JSON) was rejected: manual scroll and list restore.

## Design

- Data: `photo_sessions.report_number` (unique per event, set in `CompletePhotoSession` under an advisory lock),
  `events.face_search`, `photos.width/height` (set by recognition, for relative face boxes).
- `actions.Visits(ctx, event, VisitFilter)` is the one list query (completed, not expired, `until`, hour, words,
  guest), ordered `captured_at desc, report_number desc`; pages of 12; neighbors for Previous / Next.
- Routes (web): `/gallery/{slug}` page (JSON kept for `Accept: application/json`), `/gallery/{slug}/{number}`,
  `/gallery/{slug}/find?q=` (number → redirect to visit, else list), `/gallery/{slug}/guests/{guest}/visits`,
  `POST/GET /gallery/{slug}/selfie-searches`. The `/s/{token}` guest-photo and selfie routes from the first version go.
- Kiosk: the relay returns `{url, number}`; the receipt prints the server number, the local counter is the fallback
  for the demo link.

## Left to the builder

Exact spacing (port from the prototype CSS), page size, empty / loading states.
