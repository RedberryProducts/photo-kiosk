# Offline photo delivery

For a local kiosk, server and Redis worker, follow the [local development instructions](../ServerWebApp/README.md#local-development). `GALLERY_URL` sets the browser address for offline QR links when the internal `SERVER_URL` is unreachable from a browser. It defaults to `SERVER_URL`.

The development example exposes the kiosk UI on all interfaces. Keep the deployed kiosk on loopback. It uses the kiosk token to relay requests. Set these values in the kiosk environment before the event.

```dotenv
SERVER_URL=https://gallery.example.com
KIOSK_TOKEN=replace-with-the-kiosk-token
PHOTO_QUEUE_DIR=/path/to/private/writable/directory
SESSION_DRIVER=memory
CACHE_STORE=memory
QUEUE_CONNECTION=sync
```

Use the server’s public `APP_URL` for `SERVER_URL`. Give each kiosk its own persistent directory outside the public web root. The default is `storage/photo-queue` relative to the working directory. The app creates it if its parent is writable. No local database, worker or cron job is needed. Remove any old `DATABASE_URL` from the kiosk environment.

The live booth checks `/api/v1/kiosk/me` before opening the camera. With no active event it shows “No event assigned”. Private Reverb notifications and reconnections trigger a fresh check. The kiosk also checks every 15 seconds for scheduled changes or missed notifications. The local browser receives the result through `/api/assignment` without needing the token. Use `?gallery=demo` only for the simulated gallery, which skips this check.

During outages the kiosk process keeps the last known assignment status. A configured kiosk starting offline without a previous answer can still capture. The server validates capture and upload times when delivery resumes.

Before each visit is sent, the kiosk saves both original images and `data.json` in a folder named after the visit UUID. The manifest holds the time the browser requested the first successful photo, media types, roast and damage report. The browser generates a random UUIDv4 locally, so both the screen and paper receipt can use `/s/k-<uuid>` immediately. A receipt printed offline omits the server-assigned report number. Printing follows the last setting received during this run and defaults to enabled on a fresh offline boot.

The web process retries at startup and one minute after each scan. Each attempt reuses the same UUID, timestamp and photo positions. After the server confirms completion for that UUID and QR, the kiosk renames the manifest to `uploaded.json` and removes the visit files. Restarting resumes pending uploads and interrupted cleanup. If a visit stays pending, check the app log, available disk space, kiosk token, clock and assignment history. The same assignment and event must be active at capture and upload. Photos still unsent at the cutoff stay on disk and cannot roll over to another event. Allow up to 20 MiB per queued visit plus space for temporary files.

Deploy the server update before the kiosk update. Keep the same server, kiosk identity and directory while deliveries remain pending.

<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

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
