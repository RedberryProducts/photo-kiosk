<p ><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## Local development

Run these commands from `ServerWebApp` with Docker Compose, Go, Node.js, and the Laravel for Go CLI installed. On a fresh checkout, copy `.env.example` to `.env` and run `npm ci`.

Set `DATABASE_URL` to match the PostgreSQL credentials and published port. This value matches the Compose defaults.

```dotenv
DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/laravel?sslmode=disable
```

The `.env` template sets the local Redis port to `6379`. `REDIS_URL` follows `FORWARD_REDIS_PORT`, and `AWS_ENDPOINT` follows `FORWARD_RUSTFS_PORT`.

Run `laravel key:generate` once if `APP_KEY` is empty. Then start PostgreSQL, Redis, and RustFS, apply migrations, and run the app.

```sh
docker compose up -d --wait
laravel migrate
laravel dev
```

If you're switching from an older checkout that ran the app, queue, and scheduler in Docker, add `--remove-orphans` to the `docker compose up` command to retire those containers.

Open [http://localhost:8000](http://localhost:8000). `laravel dev` starts the Go server, queue worker, and Vite. Air restarts the server after Go changes, and Vite hot-reloads React and CSS. Run `laravel schedule:work` in a separate terminal when you need to exercise scheduled tasks locally.

After applying migrations, run `laravel admin:create` and follow the prompts to create an administrator. Sign in at [http://localhost:8000/admin/login](http://localhost:8000/admin/login).

User email addresses must be unique regardless of case. The migration checks existing rows and stops with the conflicting email and user IDs if it finds duplicates; resolve those accounts before rerunning migrations. It blocks writes to `users` during the check and index creation, and preserves existing email casing.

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

A booth visit groups two photos into one session. The kiosk generates the session UUID, so it can repeat any request after a lost response. All three routes use the kiosk token.

1. `POST /api/v1/photo-sessions` with JSON `{"session_id": "<uuid>", "event_id": 42}` starts an `in_progress` session for the kiosk's active event.
2. `POST /api/v1/photos` with multipart `photo`, `captured_at`, `photo_session_id` and `position` (`1` or `2`) uploads one photo. The kiosk and event come from the session, and `client_photo_id` is not sent. `(photo_session_id, position)` is the retry key: a repeat returns the stored photo and keeps its image, even after the assignment ends.
3. `POST /api/v1/photo-sessions/{session_id}/complete` closes the session once both positions hold a photo. It does not check the assignment. The optional JSON field `roast` (up to 500 characters) stores the caption the guest saw on the booth screen, with lines joined by `\n`. The first completion decides it; a retry cannot change it.

| Route | 200 | 201 | 403 | 404 | 409 | 422 |
| --- | --- | --- | --- | --- | --- | --- |
| Start | Exact retry | New session | Another kiosk's session, or no active assignment for `event_id` | | Session ID used for a different event | Missing or zero `session_id`, `event_id` below 1 |
| Upload | New photo or retry | | Another kiosk's session, or a new photo without an active assignment for the session's event | Unknown session | Session already completed | Invalid file, `captured_at` or `position` |
| Complete | Completed now or earlier | | Another kiosk's session | Unknown session | A position is still empty | `roast` longer than 500 characters |

The completion response is the signal that the QR code can be shown and printed. A retry returns the same body:

```json
{
  "session_id": "c651e092-b01a-4436-a3a1-2b96a86ad1c8",
  "status": "completed",
  "event_gallery_url": "https://example.com/gallery/company-party",
  "session_gallery_url": "https://example.com/s/7DPMN4QVT8XK2RFZNC6HJA"
}
```

Both URLs start with `APP_URL`, not the host the kiosk called. Generate the QR codes from `session_gallery_url`.

## Public event gallery

`GET /events/{event}` takes a numeric event ID and returns JSON. Anyone with the ID can view the event's photos. The gallery URL has no signature or expiry. A missing event returns 404.

The response contains `id`, `name`, `photos` and `next_page_url`. Each photo contains `id`, `captured_at` and a temporary `url` valid for 15 minutes. Reload the relevant page to obtain fresh URLs.

Each page contains up to 20 photos, newest capture first. Higher IDs come first when capture times match. For Load More, follow `next_page_url` as returned and append the results. An empty string marks the last page.

`GET /gallery/{slug}` returns the same gallery by the event's slug. Each event gets a unique ASCII slug from its name when it is created (`company-party`, then `company-party-2`; a name without Latin, Greek or Cyrillic letters becomes `event`). Renaming the event keeps the slug.

`GET /s/{share_token}` returns one completed photo session: `session_id`, `event_name`, `event_gallery_url`, `roast` (the booth caption, or `null`) and `photos` in position order. Each photo contains `id`, `position`, `captured_at` and a temporary `url` valid for 15 minutes, or until the link expires if that comes first. The link works for 30 days after completion. Unknown, unfinished and expired links return 404.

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
