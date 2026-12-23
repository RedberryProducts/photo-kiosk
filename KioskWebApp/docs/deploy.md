# Force deploy

An administrator can install the latest release on a kiosk from the ServerWebApp admin panel with the **Force deploy** button. It works like [Reboot](reboot.md) and needs the same connection.

## How it works

1. The server sends the Reverb event `kiosk.deploy` on the channel `private-kiosk.{id}`.
2. The kiosk app (`serve`) receives it through its `kiosk-terminal` tick.
3. It runs `/usr/local/lib/kiosk/deploy.sh` as root, or `doas -n /usr/local/lib/kiosk/deploy.sh` as another user, with no arguments. The path is the `script` constant in `deploy/deploy.go`.

The app ignores the event payload, `client-kiosk.deploy` (a browser can send that) and events for other kiosks. It doesn't wait for the script, and it refuses a second deploy while one is running. The script runs in its own session, so it can replace and restart the app. Its output goes to the app's log.

The server sends the event once. If the kiosk app is not connected at that moment, the request is lost.

## Setup on KioskOS

Install `/usr/local/lib/kiosk/deploy.sh` and its `doas` rule as described in `KioskOS/README.md`, "Deploy or reboot from the Admin terminal". The button runs the same command as the terminal, so it needs no rule of its own.

Keep the script and its folder owned by root and closed to the app's user. Otherwise anyone who breaks into the app becomes root.

## Common problems

| Symptom | Cause |
|---|---|
| Admin panel says the deploy was sent, but nothing happens | The kiosk app is not running or not connected |
| Log says `Could not deploy.` | `doas` is not installed, or a deploy is already running |
| Log says `The deploy failed.` | The `doas` rule or the script is missing, or the script itself failed; its output is just above |
