<p ><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## Local development

From `ServerWebApp`, start the stack using the local `.env`.

```sh
docker compose up -d --build --wait
```

On a fresh checkout only, copy `.env.example` to `.env` and run `go run . key:generate` before starting Compose. Set `KIOSK_APP_KEY` to a separate key from `go run . key:generate --show`. Generate independent values for `LOCAL_KIOSK_TOKEN`, `REVERB_APP_KEY` and `REVERB_APP_SECRET` with `openssl rand -hex 32` for each. Keep the ignored `.env` across restarts, especially while photos are pending.

Open the [simulated kiosk](http://localhost:8000/?camera=demo&sensor=demo&printer=off&dev) and the [local server](http://localhost:8001). The camera and sensor are simulated. Uploads, authentication, event assignment, Redis jobs and galleries run locally. Leave `gallery=demo` off to exercise real uploads. These links use the example ports. If you changed `APP_URL` and `SERVER_PORT`, open your configured server address. Recreating containers can require internet access to fetch dependencies. Go caches live inside each container. Each project mounts directly at `/app`, including its `node_modules`. On first startup or after package changes, Docker runs `npm ci` in that shared folder. Run `npm ci` on the host when switching back to native macOS development.

Both apps run `laravel dev` from mounted source. The server runs HTTP, the Redis worker and Vite together. The kiosk runs HTTP and Vite. Air reloads Go code, including the separate scheduler and Reverb processes. Vite hot reloads the server frontend on 5174 and the kiosk on 5175.

- Follow restarts with `docker compose logs -f server scheduler reverb kiosk`.
- After changing Compose environment values run `docker compose up -d --wait`. After changing a package lockfile restart the corresponding `server` or `kiosk` service.
- Run new migrations with `docker compose exec server laravel migrate`.
- Rebuild with `--build` when changing the development tools in `Dockerfile`. Source edits reload automatically.

`COMPOSE_PROFILES=kiosk` enables the simulated kiosk and its seeder. PostgreSQL and Redis start before migrations. The server, scheduler and worker share private storage. The kiosk has its own persistent photo queue. The local seeder assigns a 72-hour test event when the kiosk has no current assignment. Rerun `docker compose up -d --wait` when the assignment expires.

```sh
docker compose ps
docker compose logs -f server
docker compose exec server laravel admin:create
docker compose stop server     # Take a photo in the kiosk while the server is offline
docker compose start server    # The kiosk retries within a minute
docker compose down            # Keeps data volumes
```

Sign in at [admin login](http://localhost:8001/admin/login) after creating an administrator. Face search starts off. To try it, run `docker compose exec server laravel faces:install` and enable face search on the event.

### Reverb

Compose starts Laravel's `reverb:start` service for live admin and kiosk communication. Only the public app key goes to the kiosk and the Echo bundle. The browser uses `ws://localhost:18080`, while containers connect to `reverb:8080`. Check [Reverb health](http://localhost:18080/up) or run `docker compose logs -f reverb kiosk` and look for `Connected as kiosk.` After changing Reverb settings in `.env`, run `docker compose up -d --wait` and restart Vite with `docker compose restart server`.

### Physical kiosk or phone

The default ports are loopback-only. For a trusted LAN, put `SERVER_BIND=0.0.0.0`, `APP_URL=http://192.168.1.20:8001`, `REVERB_HOST=192.168.1.20` and `VITE_HOST=192.168.1.20` in `.env`, substituting your computer's LAN address, then rerun `docker compose up -d --wait`. This exposes the admin site, Vite development server and Reverb over unencrypted HTTP and WebSockets. Keep the kiosk UI private. In the local admin panel create a separate kiosk, assign it to the active event and set the device's `SERVER_URL` to that same LAN URL and `KIOSK_TOKEN` to its new token. For remote control set the device’s `REVERB_APP_KEY` to the public key from `.env`, `REVERB_HOST` to the LAN IP, `REVERB_PORT=18080` and `REVERB_SCHEME=http`. On the same computer use `http://localhost:8001` and stop the simulated kiosk with `docker compose stop kiosk` to free port 8000.

### Host development

To run the development processes on the host, stop the stack with `docker compose down`. Use the same `.env` and run

```sh
docker compose up -d --wait postgres redis
npm ci
laravel migrate
laravel dev
```

Run `laravel schedule:work` in another terminal. For host Reverb, run `laravel reverb:start --port=18080`. Host apps use PostgreSQL on 15432 and Redis on 16379. Optional S3 testing uses `docker compose --profile s3 up -d rustfs` with API port 19000 and console port 19001. Create the bucket and set `FILESYSTEM_DISK=s3` in the host app's `.env`.

User email addresses must be unique regardless of case. The migration checks existing rows and stops with the conflicting email and user IDs if it finds duplicates; resolve those accounts before rerunning migrations. It blocks writes to `users` during the check and index creation, and preserves existing email casing.

### AI captions

Laravel Go v0.5.0 generates structured captions with its AI SDK. Set `AI_PROVIDER=gemini` and `GEMINI_API_KEY`, or `AI_PROVIDER=openai` and `OPENAI_API_KEY`. The previous `AI_PROVIDER=google` and `AI_API_KEY` settings still work. The provider-specific key takes precedence. Set `AI_MODEL` to override the provider model and `AI_REASONING` to override the default effort. Without a key the kiosk uses its built-in captions. Provider tests use local HTTP endpoints.

### Face recognition

The `faces` package finds the faces in a photo and turns each into a fingerprint, using the InsightFace `buffalo_l` models through ONNX Runtime (cgo). Download both once:

```sh
laravel faces:install
```

They go to `storage/app/private`, which git ignores. Set `ONNXRUNTIME_LIB` and `FACES_MODELS` in `.env` to keep them somewhere else. In Compose, run `docker compose exec server laravel faces:install` once per storage volume.

Recognition needs cgo, since ONNX Runtime is a C library, and glibc at run time. Build with `CGO_ENABLED=1` on a host with a C compiler, and run `./app faces:install` as part of the build, so the models ship with the app. Without cgo the app still builds and serves photos and galleries, but every recognition fails and nobody can find themselves. CI builds it both ways.

Every stored photo, both photos of a session and standalone ones, queues `RecognizeFaces`, which credits every face to a guest of the photo's event while the event's face search is on (it skips the photo otherwise; turning face search on queues the event's photos, and turning it off or deleting the event deletes its face data), so keep a queue worker running. Run the scheduler too: it deletes the faces of expired visits and catches up on photos and visits a deploy or an outage left behind. Selfie searches have their own `selfies` queue, so a backlog of photos never keeps a waiting guest from their results: start every worker with `queue:work redis --queue=selfies,default --sleep=1` (the server’s `dev:queue` script does this automatically), or selfie searches never run.

Guests use this to find themselves, once an admin turns on face search for the event. A visit (`/s/{share_token}` or `/gallery/{slug}/{number}`) lists the guests recognized in its photos in `people`, each with a face thumbnail as a data URL, posed photo first, left to right; picking one shows that guest's other visits (see "Public gallery"). The selfie search lives on the event's gallery:

- `POST /gallery/{slug}/selfie-searches` takes a multipart `selfie` (JPEG or PNG up to 10 MiB, 120 a minute per IP address, so a venue’s Wi-Fi can share it; the page sends a JPEG of at most 1600 px) and answers `202` with the search's `id`. The `FindSelfie` job refuses a selfie with a second face at least a quarter the size of the largest, matches the face against the event's guests (`faces.SameGuest`) and deletes the file whether it matched or not; a selfie never joins a guest.
- `GET /gallery/{slug}/selfie-searches/{id}` answers `status` (`pending`, `found`, `not_found`, `no_face`, `many_faces`, `unreadable` or `failed`) and, when found, the `url` of the guest's visits. Searches live in the cache for an hour, and one it no longer holds answers `410`, so the page offers to search again; the page asks every 1.5 s.
- Both are 404 while the event's face search is off.

Tests that need the models are skipped unless you point them at the library and test photos. They read the models from `storage/app/private/models` (`faces:install`), whatever `FACES_MODELS` says, and all of them need `ONNXRUNTIME_LIB` as an absolute path (the tests run from `faces/`, so the relative one in `.env` doesn't work): with the models in place it alone runs `TestALoadThatFailsHalfwayCanBeTriedAgain`. Add `FACES_SAMPLES` (a folder with `lena.jpg` and `messi5.jpg`) for `TestSamePersonMatchesAndStrangersDoNot`, `FACES_LFW` (the extracted [LFW](https://vis-www.cs.umass.edu/lfw/) folder) for `TestThresholdSafety`, and `FACES_EVAL` (a folder of `.jpg` photos) for `TestEvalFolder`. Those two only print what they measure (how far the thresholds sit from same-person and stranger pairs, and each photo’s quality and similarities), so read their output with `-v`; they fail only when they can’t run.

## Server QA

[Server QA](../.github/workflows/server-qa.yml) runs three reusable jobs on pull requests and pushes to `main`. To run the same checks locally, start in `ServerWebApp` with the Go version from `go.mod` and Node.js 26.

**Tests** run the full suite in one job. CI uses a disposable PostgreSQL 18 service. Locally, point `DATABASE_URL` at a development PostgreSQL server with a role that can create databases. Laravel creates separate test databases automatically.

```sh
APP_ENV=testing FILESYSTEM_DISK=local go test ./...
```

**Go checks** fail if any tracked Go file needs formatting.

```bash
set -eo pipefail
files=$(git ls-files -z -- '*.go' | xargs -0 -r gofmt -l)
if [ -n "$files" ]; then
  echo "$files"
  exit 1
fi
go vet ./...
go build ./...
CGO_ENABLED=0 go build ./...
```

**Frontend checks** use the committed npm lockfile.

```sh
npm ci
npm run check
npm run types:check
npm run build
```

## Kiosk photo uploads

Register a kiosk under **Admin → Kiosks** and copy its one-time token into the device’s private configuration. Under **Events**, assign the kiosk less than 72 hours before the event starts or while the event is ongoing. An assignment reserves the kiosk immediately. Uploads open when the event starts and close when the kiosk is detached, 72 hours after assignment, or when the event ends, whichever comes first. Detach the affected kiosks before moving the event start to or past their assignment expiry. The event keeps the assignment history.

Send one JPEG or PNG up to 10 MiB per request to `POST /api/v1/photos` over HTTPS. Include the kiosk token in the `Authorization: Bearer <token>` header and set `Accept: application/json`. The multipart fields are `photo`, `event_id`, `client_photo_id` (a UUID generated once per photo), and `captured_at` (an RFC 3339 timestamp). The server verifies that `event_id` matches the kiosk’s active assignment and stores the photo on the configured `FILESYSTEM_DISK`.

A successful upload or retry returns HTTP 200 with the photo record in `data`. Missing or invalid tokens return 401. A kiosk without an active assignment for the requested event receives 403. Reusing a photo UUID from a different event returns 409.

### Photo sessions

A booth visit groups two photos into one session. The kiosk generates the session UUID, so it can repeat any request after a lost response. All of its routes use the kiosk token.

Offline-capable kiosks use `POST /api/v1/offline-photo-sessions` in place of step 1. They send a random UUIDv4 as `session_id` and an RFC 3339 `captured_at`. The same active assignment and event must cover both capture and upload. The server reserves the unique share token `k-<session_id>`. Upload both positions with that same capture time. After the cutoff, the server can acknowledge stored photos but refuses new ones. Legacy clients continue to use all three steps below.

1. `POST /api/v1/photo-sessions` with JSON `{"session_id": "<uuid>", "event_id": 42}` starts an `in_progress` session for the kiosk's active event.
2. `POST /api/v1/photos` with multipart `photo`, `captured_at`, `photo_session_id` and `position` (`1` or `2`) uploads one photo. The kiosk and event come from the session, and `client_photo_id` is not sent. `(photo_session_id, position)` is the retry key: a repeat returns the stored photo and keeps its image, even after the assignment ends.
3. `POST /api/v1/photo-sessions/{session_id}/complete` closes the session once both positions hold a photo. It does not check the assignment. The optional JSON field `roast` (up to 500 characters) stores the caption the guest saw on the booth screen, with lines joined by `\n`. The optional object `damage` stores the rest of the damage report the receipt printed: `item_a`, `item_b`, `condition`, `repair`, `warranty` and `bright_side`, each required and up to 200 characters. The first completion decides both; a retry cannot change them, and only fills in a `damage` the first one left out.

| Route | 200 | 201 | 403 | 404 | 409 | 422 |
| --- | --- | --- | --- | --- | --- | --- |
| Start | Exact retry | New session | Another kiosk's session, or no active assignment for `event_id` | | Session ID used for a different event | Missing or zero `session_id`, `event_id` below 1 |
| Upload | New photo or retry | | Another kiosk's session, or a new photo without an active assignment for the session's event | Unknown session | Session already completed | Invalid file, `captured_at` or `position` |
| Complete | Completed now or earlier | | Another kiosk's session | Unknown session | A position is still empty | `roast` longer than 500 characters, or a `damage` part missing or longer than 200 |

Offline kiosks can print the reserved URL before connecting. Legacy kiosks wait for the completion response. A retry returns the same body:

```json
{
  "session_id": "c651e092-b01a-4436-a3a1-2b96a86ad1c8",
  "status": "completed",
  "event_gallery_url": "https://example.com/gallery/company-party",
  "session_gallery_url": "https://example.com/s/7DPMN4QVT8XK2RFZNC6HJA",
  "report_number": 7
}
```

Both URLs start with `APP_URL`, not the host the kiosk called. Generate the QR codes from `session_gallery_url`. `report_number` is the visit's number in its event, which the receipt prints as `#0007`.

## Public event gallery

`GET /events/{event}` takes a numeric event ID and returns JSON. Anyone with the ID can view the event's photos. The gallery URL has no signature or expiry. A missing event returns 404.

The response contains `id`, `name`, `photos` and `next_page_url`. Each photo contains `id`, `captured_at` and a temporary `url` valid for 15 minutes. Reload the relevant page to obtain fresh URLs.

Each page contains up to 20 photos, newest capture first. Higher IDs come first when capture times match. For Load More, follow `next_page_url` as returned and append the results. An empty string marks the last page.

`GET /gallery/{slug}` with `Accept: application/json` returns the same gallery by the event's slug; a browser gets the public gallery page instead (see "Public gallery"). Each event gets a unique ASCII slug from its name when it is created (`company-party`, then `company-party-2`; a name without Latin, Greek or Cyrillic letters becomes `event`). Renaming the event keeps the slug.

`GET /s/{share_token}` returns one completed photo session: `session_id`, `report_number`, `event_name`, `event_gallery_url`, `roast` (the booth caption, or `null`), `damage` (the rest of the damage report, or `null` for a visit from before kiosks sent it), `photos` in position order and `people` (each recognized guest's `guest_id` and face `thumbnail`, empty while the event's face search is off). Each photo contains `id`, `position`, `captured_at` and a temporary `url` valid for 15 minutes, or until the link expires if that comes first. The link works for 30 days after completion. Unknown and unfinished QR links show “Images are being uploaded” and refresh every 30 seconds. JSON clients receive 404 with the same message. Expired and deleted visits remain unavailable.

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).

## Public gallery

`/gallery/{slug}` is the party's gallery: every completed visit as a card, 12 to a page, newest first, in Tbilisi time. The shot (`view=coverup`), hour (`hour=0`–`23`), search (`q`), page and `until` (when the list was opened, in Unix milliseconds, so new visits don't push pages along; one in the future counts as now; refreshing the page drops it, so new visits show) all live in the query string. A search reads its first eight different words, and a gallery or visit page with `q` is limited to 300 requests a minute per IP address. The server numbers each completed visit per event (`report_number`, shown as `#0001`); the kiosk prints that number on the receipt.

- `GET /gallery/{slug}/find?q=` answers `{"url"}` for a report number (`7`, `0007`, `#7`) or words from the roast, or `422` with the message to show.
- `GET /gallery/{slug}/{number}` opens a visit. With the list's query it keeps "Back to results" and Previous/Next across pages.
- `/s/{token}/photos/{1|2}?size=card` serves a 720 px copy for cards, made once and kept under `cards/`.
- `GET /gallery/{slug}/guests/{guest}/visits?exclude={number}` answers a guest's three newest other visits, `total` and the `url` of all of them (`guest=`, Cover-Up), with each face's box as fractions of its photo for the yellow circle. Only while the event's face search is on; an admin turns it on in the event form.
