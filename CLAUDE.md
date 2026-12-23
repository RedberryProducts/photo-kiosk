# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository layout

RDBR Photo Kiosk is a monorepo with three modules and one reference folder:

- `KioskWebApp/` — The web app that runs on the kiosk (installed in KioskOS). It captures photos and will upload them to the server.
- `ServerWebApp/` — The web app hosted on Laravel Cloud. It stores the booth's photos, manages events and kiosks (admin panel), serves each event's public gallery (report numbers, word, face and selfie search) and recognizes faces with InsightFace. Its `AGENTS.md` describes each part.
- `KioskOS/` — OS-level configuration: the committed `lbu` `.tar.gz` (Alpine), GPIO config for the alcohol sensor, etc. Empty for now.
- `KioskBody/` — Materials and notes for the physical enclosure. Empty for now.

Both web apps are separate **Laravel for Go** applications (`go.laravel.com`) with Inertia v3 + React + TypeScript + Tailwind v4, built with Vite Plus (`vp`). Each has its own `go.mod`, `package.json`, `.env` and database. Each app has its own `CLAUDE.md` → `AGENTS.md` (project layout, commands, conventions) and skills in `.agents/skills/`. Read those before working in an app. Never guess Laravel for Go APIs from Laravel PHP; use the `writing-laravel-go-apps` skill to find the docs for the installed version.

## Commands (run inside `KioskWebApp/` or `ServerWebApp/`)

- Dev (Go server via `air` + queue worker + Vite): `npm run dev`, then open `APP_URL` (http://localhost:8000), not Vite's port
- Go tests: `go test ./...`; one test: `go test ./tests/feature -run TestTheKioskScreenRenders`
- Frontend tests (Vitest via Vite Plus): `npm test`; one file: `npx vp test run resources/js/kiosk/flow.test.ts`
- Lint + format + typecheck frontend: `npm run check` (`npm run check:fix` to fix). Lint denies warnings; the formatter uses 4 spaces, single quotes and 120 columns
- Framework CLI: `go run . <command>` (e.g. `migrate`, `route:list`, `list`), or `laravel <command>` if it is installed

## Database

The database connection comes only from `DATABASE_URL` in `.env` (Postgres driver). `.env.example` uses `postgres://postgres@127.0.0.1/laravel`, which matches the Postgres in `ServerWebApp/docker-compose.yml` (user and password `postgres`, database `laravel`, port 5432, along with Redis on 6379 and the app on 8000). KioskWebApp has no Docker setup. With a local Homebrew Postgres, the `postgres` role usually doesn't exist; point `DATABASE_URL` at a local role and a separate database (e.g. `postgres://<user>@127.0.0.1/kiosk?sslmode=disable`), then run `go run . migrate`. The Docker Postgres and a local Postgres both want port 5432.

## KioskWebApp architecture

The Go side is thin: `routes/web.go` serves two Inertia pages, `/` → `Kiosk` (the full-screen booth) and `/flow` → `KioskFlow` (a design/QA preview with stage track, scenarios and toggles). The kiosk experience ("Wrecking Ball") is built in the frontend under `resources/js/`:

- `kiosk/engine.ts` — `Kiosk` class: a canvas render loop drawn on a fixed 1200×800 stage (`STAGE` in `content.ts`, scaled by `stage.ts`). It owns the session (timing, crowns/face positions, captured photos, roast) and sends events to the flow reducer.
- `kiosk/flow.ts` — A pure state machine (`flow(state, event)`) for screens (`idle → run → prep → print → pickup`, plus `qr`, `queued`, `fail`, `retry`, `cleared`, `service`). Events carry a `session` id, so late results from an old session are ignored. This is the part covered by `flow.test.ts`; keep screen logic here, not in the engine.
- `kiosk/content.ts` — All copy, layout, `TIMING` and roast data (`RoastPacket`, `FALLBACKS`, `BUDGET`). Change text and timings here.
- `kiosk/camera.ts` — `liveCamera()` (getUserMedia) or `demoCamera()` (stock photos from `public/wb/photos`). `dslrCamera()` shows a DSLR's live view and takes the two photos with it (see below).
- `kiosk/devices.ts` — The `Devices` interface (alcohol sensor, gallery `deliver`, `print`). `simulatedDevices()` fakes the sensor; on the booth page gallery delivery (`deliverSession`, see below) and printing (`receiptPrinter.ts`, see below) are real. Real hardware integrations belong behind this interface.
- `kiosk/assets.ts` — Loads images, fonts and sounds from `public/wb/`.
- `kiosk/simulation.ts` — Reads URL query flags: `?camera=demo`, `?camera=dslr` (preview and photos from the DSLR), `?sensor=off`, `?printer=off` (printer offline), `?printer=demo` (fake printer, no paper), `?gallery=demo` (fake gallery link instead of uploading), `?dev` (opens the dev panel with `d` and puts the engine on `window.kiosk`).

### Photo delivery

After the second photo, the booth page (`/`) posts both photos and the on-screen roast (setup, beat and punchline, one per line) to the kiosk's own `POST /api/photo-sessions`. The Go handler (`handlers/photosessions`) relays it to the server with `KIOSK_TOKEN`, so the browser never sees the token: it reads the active event from `/api/v1/kiosk/me`, starts the session, uploads both photos at once, completes the session with the roast (cut to 500 characters) and returns the session's gallery URL for the QR code and the receipt, plus the visit's report number, which the server assigns per event. Every step is safe to retry with the same session id. Any failure answers `503` and the booth shows its gallery-failed screen; the timeouts in `cloud/cloud.go` keep the relay inside the booth's 8 s budget and may need tuning on event Wi-Fi.

Once the gallery link is back, the booth prints the damage-report receipt with no review step: `kiosk/receiptPrinter.ts` renders `components/receipt/DamageReceipt.tsx` off-screen (576 px wide, one CSS pixel per printer dot for 80 mm paper at 203 dpi), turns it into a PNG with `html-to-image` and posts it to `POST /api/printed-receipts`. The Go handler (`handlers/printedreceipts`) passes it to `printer/`, which dithers it to 1-bit and sends ESC/POS raster bands (24 rows each) plus a blank tail (`tailLines`, about 4 cm, so guests can pull the receipt out without tearing the QR code) and a cut to `PRINTER_DEVICE` (default `/dev/usb/lp0`, Linux `usblp`) or, when `PRINTER_QUEUE` is set, through `lp -o raw` to that CUPS queue. On the device path the job goes out one print at a time, in 2 KB chunks with 25 ms pauses, through a blocking file descriptor: a cheap printer that loses one byte inside a raster band prints the rest of that job, and later jobs, as garbled text (seen on the Pi from the second receipt on). macOS refuses raw queues, so on a Mac create the queue with `-m drv:///sample.drv/generic.ppd`. A failed print shows the printer-offline screen with the system's own error. Garbled paper is no error to Linux, so every device print logs bytes sent and write times; `PRINTER_JOB_FILE=/tmp/receipt.bin` also logs the printer's status and keeps the last job's bytes to replay. The `/flow` page keeps the fake printer. The receipt prints the server's report number (the `#0257` guests type into the public gallery's "Find my photos"); the demo gallery numbers its receipts with a counter in the browser's `localStorage` instead, and a real delivery without a number prints none, so a guest never searches for someone else's number. The venue is still a placeholder.

For real delivery, set `SERVER_URL` and `KIOSK_TOKEN` in `.env` and assign the kiosk to an active event on the server. Use `?gallery=demo` to keep the demo gallery link (`VITE_GALLERY_URL`, `/photos/demo` on the server) without a server. The `/flow` page always uses the demo link, so its "Gallery delayed" scenario still works.

### DSLR camera

The booth's only camera is a DSLR on USB (tested with a Canon EOS 1200D), driven by the Go `camera/` package through gphoto2 (`CAMERA_COMMAND`, default `gphoto2`). One loop owns the camera, because only one gphoto2 can open it: while anyone watches, it runs `gphoto2 --capture-movie --stdout` and cuts the stream into JPEG frames (1056×704 at about 15 fps, the 1200D's limit over USB: its live view size and screen-off settings didn't make it faster), and it stops that live view with SIGINT for each shot and starts it again afterwards. If gphoto2 exits (camera off or unplugged) it retries every 0.5 s. Don't run gphoto2 by hand while the booth is open: two programs fighting over the camera can hang its USB connection ("Timeout reading from or writing to the port") until the camera is switched off and on.

With `?camera=dslr`, the preview reads `GET /api/camera-preview`, an MJPEG stream that stays open while the camera pauses or is unplugged. `kiosk/mjpeg.ts` parses it with `fetch` and each frame is decoded to an `ImageBitmap` (an `<img>` that isn't on the page shows only the first frame); the browser reconnects if the request fails, and face tracking reads the same frames. The preview freezes for about 3 s at each shot (about 2.5 s in all with S2 photos). Each of the two shots posts to the kiosk's `POST /api/camera-shots`, and the Go `camera/` package runs `gphoto2 --set-config-value imageformat=S2 --capture-image-and-download --stdout` (`CAMERA_COMMAND`, default `gphoto2`) and answers with the JPEG. It forces the S2 JPEG size (1920×1280, about 1 MB, on the 1200D) on each shot, because the booth keeps 1800 px anyway and a RAW setting on the camera would break it, and lets one shot at a time reach the camera. On "Could not claim the USB device" the package runs `killall -9 ptpcamerad mscamerad-xpc` (macOS daemons that grab the camera and restart at once; nothing on Linux) and retries every 250 ms until the shot's limit: on the Pi, the camera stays claimed for a moment after live view stops. gphoto2 on the Pi prints its errors into the photo output, so the package reads them there too and logs the command, exit code, full stderr, text stdout, and timeout details when no JPEG comes back (binary output is summarized). The `kiosk-web` service kills the booth's gphoto2 when it stops, so a stopped booth never holds the camera. A Canon whose autofocus can't lock answers "PTP Device Busy", which comes back as `503` "The camera couldn't focus" and the booth's capture-failed screen, so use MF prefocused on the guests. Because the candid photo (10.5 s) freezes the preview, the run's clock holds just before "Anyway. Crack a smile." (12 s) until that photo is back, plus `TIMING.liveBeforeSmile` (1 s) of live preview, so guests see themselves before the countdown. The camera fires a moment after the on-screen flash, so the booth keeps the preview (without the countdown) until the portrait is back, then shows the photo page. The server gives each shot one 6 s limit (`camera.ShotTimeout`) from the moment it's asked for, covering the wait for the camera, stopping live view and every retry, so it always answers before the booth gives up at `BUDGET.shotMs` (7 s). A shot that has started is never killed because the booth stopped waiting, only by that limit. The preview is mirrored, the photos aren't. On the kiosk, install `gphoto2` and `libusb` in KioskOS and give the `kiosk-web` user access to the camera on USB (`KioskOS/etc/udev/rules.d/90-photo-camera.rules`, `camera` group); live view all day needs mains power (a DC coupler).

### Web terminal and reboot

`serve` keeps one WebSocket to the server's Reverb through the `kiosk-terminal` tick (`terminal/serve.go`, registered in `bootstrap/app.go`). It subscribes to `private-kiosk.{id}`, runs one shared shell for the admin panel's terminal and reboots on `kiosk.reboot` (`docs/reboot.md`). It needs `SERVER_URL`, `KIOSK_TOKEN` and `REVERB_*` in `.env`; without the first two it stays off. There is no separate `kiosk:terminal` process.

- `hooks/` — React wiring around the engine (`useKioskEngine` builds it; `useKioskKeys` maps keys `0`–`4` to sensor alcohol bands, Space/Enter to a tap and Escape to discard).

Pages compose these hooks; the React tree only adds overlays and panels on top of the canvas.
