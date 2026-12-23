# Force deploy

An administrator can install the latest release on a kiosk from the ServerWebApp admin panel with the **Force deploy** button. It works like [Reboot](reboot.md) and needs the same connection.

## How it works

1. The server sends the Reverb event `kiosk.deploy` on the channel `private-kiosk.{id}`.
2. The kiosk app (`serve`) receives it through its `kiosk-terminal` tick.
3. It runs `/usr/local/lib/kiosk/deploy.sh` as root, or `doas -n /usr/local/lib/kiosk/deploy.sh` as another user, with no arguments. The path is the `script` constant in `deploy/deploy.go`.

The app ignores the event payload, `client-kiosk.deploy` (a browser can send that) and events for other kiosks. It doesn't wait for the script, and it refuses a second deploy while one is running. The script runs in its own session, so it can replace and restart the app. Its output goes to the app's log.

The server sends the event once. If the kiosk app is not connected at that moment, the request is lost.

## Setup on KioskOS

1. Install the script at `/usr/local/lib/kiosk/deploy.sh`. It must be owned by root, and the app's user must not be able to change it, its folder or any script it calls. Otherwise anyone who breaks into the app becomes root.
2. Allow the app's user (`kiosk-web`) to run only that script:
   ```sh
   echo 'permit nopass kiosk-web cmd /usr/local/lib/kiosk/deploy.sh' > /etc/doas.d/deploy.conf
   chmod 600 /etc/doas.d/deploy.conf
   ```
3. Run `lbu include /usr/local/lib/kiosk/deploy.sh` and `lbu commit`.

## Common problems

| Symptom | Cause |
|---|---|
| Admin panel says the deploy was sent, but nothing happens | The kiosk app is not running or not connected |
| Log says `Could not deploy.` | `doas` is not installed, or a deploy is already running |
| Log says `The deploy failed.` | The `doas` rule or the script is missing, or the script itself failed; its output is just above |
