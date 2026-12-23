# Kiosk reboot

An administrator can restart a kiosk from the ServerWebApp admin panel with the **Reboot** button.

## How it works

1. The server sends the Reverb event `kiosk.reboot` on the channel `private-kiosk.{id}`.
2. The kiosk app (`serve`) is subscribed to that channel through its `kiosk-terminal` tick and receives the event.
3. It runs `/sbin/reboot` as root, or `doas -n /sbin/reboot` as another user.

The kiosk reboots only when the event name is exactly `kiosk.reboot` and the event comes on its own channel. It ignores `client-kiosk.reboot` (a browser can send that) and the event payload.

The server sends the event once. If the kiosk app is not connected at that moment, the request is lost.

On macOS and other systems that are not Linux, nothing happens. The log shows `Could not reboot: rebooting needs Linux.`

## Setup on KioskOS

1. Give the kiosk its own token in `.env`:
   ```sh
   SERVER_URL=https://...
   KIOSK_TOKEN=...
   ```
   Kiosks that share a token reboot together. Never put `REVERB_APP_SECRET` on the kiosk: anyone with it can send `kiosk.reboot`.

2. If the app does not run as root, allow only the reboot command (`kiosk-web` is the app's user on KioskOS):
   ```sh
   apk add doas
   echo 'permit nopass kiosk-web cmd /sbin/reboot' > /etc/doas.d/reboot.conf
   chmod 600 /etc/doas.d/reboot.conf
   ```

3. Run the kiosk app (`serve`) at boot with an OpenRC service (`supervise-daemon`, respawn), like `KioskOS/etc/init.d/kiosk`. The web terminal and reboot run inside it; there is no separate process. Without the service, the kiosk does not reconnect after a reboot.

4. Run `lbu commit`. Make sure the app binary and its `.env` are on persistent storage.

## How to check it

1. On the kiosk, start the app (`serve`) and wait for the log line `Connected as kiosk.` with its `kiosk_id`.
2. In the admin panel, click **Reboot** on that kiosk.
3. The log shows `The server asked for a reboot.` and the machine restarts.
4. After the restart, the log shows `Connected as kiosk N.` again.

To check that the rule exists without rebooting, run `doas -n -C /etc/doas.d/reboot.conf /sbin/reboot` as root. It prints `permit nopass`.

## Common problems

| Symptom | Cause |
|---|---|
| Admin panel says the reboot was sent, but nothing happens | The kiosk app is not running, `SERVER_URL` or `KIOSK_TOKEN` is missing, or it is not connected |
| Log says `Could not reboot` | The `doas` rule is missing or names another user |
| Kiosk does not come back online | The service is not enabled, or `lbu commit` was not run |
