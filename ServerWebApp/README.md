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

### Face recognition

The `faces` package finds the faces in a photo and turns each into a fingerprint, using the InsightFace `buffalo_l` models through ONNX Runtime (cgo). Download both once:

```sh
laravel faces:install
```

They go to `storage/app/private`, which git ignores. Set `ONNXRUNTIME_LIB` and `FACES_MODELS` in `.env` to keep them somewhere else. The Docker image downloads them at build time into `/opt/faces`; it is built with cgo on Debian, because ONNX Runtime needs glibc.

Each photo a kiosk uploads queues `RecognizeFaces`, which credits every face to a guest of the photo's event, so keep a queue worker running. Each photo counts once for every guest in it. A photo uploaded with `leaderboard=false` isn't recognized; the kiosk marks a turn's candid photo that way, so only the posed photo after the countdown counts and a turn adds one. Anyone can see an event's leaderboard at `/events/{event}/leaderboard`. A kiosk reads pages of its own event's leaderboard from `/api/v1/events/{event}/leaderboard?offset=&limit=&photos=`, where `photos` lists the kiosk's IDs of a turn's photos to get the places of the guests in them and how many of them are still waiting to be recognized.

To try it with a kiosk, run this app on another port (`SERVER_PORT=8001`, `APP_URL=http://localhost:8001`), create the kiosk and an event that is on now in the admin panel, assign the kiosk to it, and set `SERVER_URL` and `KIOSK_TOKEN` in KioskWebApp's `.env`. The kiosk asks the server which event it is at, so its photos and leaderboard follow the assignment.

Tests that need the models are skipped unless you point them at test photos: `FACES_LFW` (the extracted [LFW](https://vis-www.cs.umass.edu/lfw/) folder) for `TestThresholdSafety`, and `FACES_EVAL` (any folder of photos) for `TestEvalFolder`.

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

## Public event gallery

`GET /events/{event}` takes a numeric event ID and returns JSON. Anyone with the ID can view the event's photos. The gallery URL has no signature or expiry. A missing event returns 404.

The response contains `id`, `name`, `photos` and `next_page_url`. Each photo contains `id`, `captured_at` and a temporary `url` valid for 15 minutes. Reload the relevant page to obtain fresh URLs.

Each page contains up to 20 photos, newest capture first. Higher IDs come first when capture times match. For Load More, follow `next_page_url` as returned and append the results. An empty string marks the last page.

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
