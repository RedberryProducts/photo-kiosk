# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Event gallery

- Keep the public JSON route `GET /events/{event}` in `routes/web.go` separate from kiosk authentication in `routes/api.go`. Only the individual photo URLs expire after 15 minutes.
- Scope photos to the requested event before cursor pagination. Preserve descending order by `captured_at` then `id` so equal timestamps have a stable order.
- Run `go test -count=1 ./tests/feature -run TestEventGallery` after gallery changes. Check the pagination contract in README.md.

## Photo sessions

- The kiosk generates the session UUID. `(photo_session_id, position)` is the retry key for session uploads; a repeat returns the stored photo and never replaces its file.
- Concurrent inserts use `InsertOrIgnore` (`on conflict do nothing`) and then read the row. Never catch a unique violation: on PostgreSQL it aborts the surrounding transaction, and tests run inside one.
- Build gallery links from `APP_URL` (`actions.EventGalleryURL`, `actions.SessionGalleryURL`), never from the request host.
- Run `go test -count=1 ./tests/feature -run 'PhotoSession|SessionGallery|SessionPhoto|Complet'` after session changes.

## Public gallery

- `/gallery/{slug}` renders the `PublicGallery` page; JSON clients still get the event gallery. List state lives in the URL (`handlers/gallerylist`), and its query names must match `listUrl` in `resources/js/pages/PublicGallery.tsx`.
- Faces show only while the event's `face_search` is on (admin event form, off by default): otherwise a visit has no `people`, `faces` is null, `/gallery/{slug}/guests/{guest}/visits` is 404 and a list ignores `guest=`. People go left to right on the posed photo, then candid-only.
- A visit link that leads nowhere (`/s/{token}` or `/gallery/{slug}/{number}`: unknown, unfinished or expired) renders `GalleryExpired` with a 404 and a link to a gallery. A number links to its own event's gallery whatever it is, so it never tells whether the visit existed. A share token links to its visit's event, or the latest event that has started when it is unknown: tokens can't be guessed, so naming the event gives nothing away.
- A gallery page that can't reach the server on its way to another page shows "Lost the connection." (`useConnectionLost`), and Try again asks for the same page. A visit in the background opts out with `onNetworkError: () => false`.
- "Find my photos" answers from `handlers/visitsearches`. Its word search follows the handoff's prototype (`actions.RoastWords`, `wordScore`): common and one-letter words are dropped from both what was typed and the roast, a word scores 3 whole and 1.6 as the start of a roast word (only from four letters) or with up to two letters more than a roast word of five or more ("meetings" finds "meeting"), 1.4 one slip away (`spellingPattern`: a letter changed, added, left out or two swapped, both words four letters or more, typed words up to 20), and a visit needs 46% of the event's best score.
- A gallery with no visits waits for its first one ("No damage yet.", checked every 20 s) while its event is on, and once the event is over (`event.ended`) says "That’s a wrap." instead. Another page, hour or search shows empty card slots until it arrives; another shot swaps the thumbnails in place.
- Visits are numbered in `CompletePhotoSession` under `pg_advisory_xact_lock(7, event_id)`; a retried completion keeps its number.
- Run `go test -count=1 ./tests/feature -run 'Gallery|Visit|Find|Number|Page'` after changes here.

## Finding yourself

- Every photo is recognized. A visit lists its `people` and the selfie search lives at `/gallery/{slug}/selfie-searches`, both only while the event's face search is on.
- A selfie is matched on the queue (`jobs.FindSelfie`), never joins a guest, and its file is deleted whatever happens. Searches live in the cache for an hour; the `sweep-selfies` schedule deletes any selfie older than that, in case a search left one behind.
- The `recognize-missed-photos` schedule queues recognition again for photos still unrecognized after 30 minutes (photos from before recognition, or ones whose job failed every try), up to three times (`recognition_requeues`).
- A visit with a photo uploaded in the last five minutes and still waiting for recognition says so (`faces.recognizing`), and its page reloads `people` every few seconds for up to two minutes (`useFacesArriving`), so a guest who scans the QR code straight away still gets "Which one are you?".
- A merged guest is recorded in `guest_merges`, so a `?guest=` link to them redirects to the guest who stayed.
- Run `go test -count=1 ./faces` and `go test -count=1 ./tests/feature -run 'People|Person|Face|Selfie|Search|Guest|Recogni|recogni|Bridging|Decode'` after changes here.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
