# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository layout

RDBR Photo Kiosk is a monorepo with three modules and one reference folder:

- `KioskWebApp/` — The web app that runs on the kiosk (installed in KioskOS). It captures photos and will upload them to the server.
- `ServerWebApp/` — The web app hosted on Laravel Cloud. It will store images, show them inside the right event and manage kiosks. It is still the starter kit (only a `Welcome` page).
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
- `kiosk/camera.ts` — `liveCamera()` (getUserMedia) or `demoCamera()` (stock photos from `public/wb/photos`).
- `kiosk/devices.ts` — The `Devices` interface (alcohol sensor, gallery `deliver`, `print`). Only `simulatedDevices()` exists so far; real hardware and server upload integrations belong behind this interface.
- `kiosk/assets.ts` — Loads images, fonts and sounds from `public/wb/`.
- `kiosk/simulation.ts` — Reads URL query flags: `?camera=demo`, `?sensor=off`, `?printer=on` (the printer counts as offline unless this is set, since no real printer is wired up yet), `?dev` (opens the dev panel with `d` and puts the engine on `window.kiosk`).
- `hooks/` — React wiring around the engine (`useKioskEngine` builds it; `useKioskKeys` maps keys `0`–`4` to sensor alcohol bands, Space/Enter to a tap and Escape to discard).

Pages compose these hooks; the React tree only adds overlays and panels on top of the canvas.
