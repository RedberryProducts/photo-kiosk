# Photo kiosk on diskless Alpine

## Install or update

Use a full checkout on the Pi. The installer assumes Chromium, Cage, seatd, D-Bus, the kiosk user and Alpine LBU are configured. As root, clone once into a temporary directory.

```sh
apk add git curl jq ca-certificates gphoto2 libusb
apk cache sync
git clone https://github.com/RedberryProducts/photo-kiosk.git /tmp/photo-kiosk
```

Each deployment overwrites the installed OpenRC scripts for `kiosk-web`, `kiosk` and `bootsplash`, the Chromium launcher and the managed browser policy from the checkout. Boot splash enablement stays unchanged. If the checkout is missing any of these files, the installer stops before making changes.

The installer adds `kiosk-web` to the `camera` group and installs the Canon USB rule for udev. After reboot, check `id kiosk-web` and `gphoto2 --auto-detect`. With the booth running, test the preview via `curl -s --max-time 8 http://127.0.0.1:8080/api/camera-preview | head -c 100 | strings`. A working stream starts with a frame header and `Content-Type: image/jpeg`. Avoid a second capture process while the booth holds the USB device.

Before deploying, prepare `/home/kiosk/.env` as root with mode 600. For an existing kiosk, reuse its current configuration and `APP_KEY`. For a fresh setup, use `KioskOS/.env.example` as a template and set a unique `APP_KEY`. Configure `SERVER_URL`, `KIOSK_TOKEN` and `REVERB_*` for cloud features.

Every deployment copies `/home/kiosk/.env` over `/home/kiosk/kiosk-web/.env`. Edit the source and rerun the installer to apply changes. A service restart alone reads the deployed copy. The installer stops before downloading if the source is missing, empty or a symlink.

Run as root between sessions. Clone again if a reboot cleared the temporary checkout. Each invocation downloads the matching Linux asset from the [latest GitHub release](https://github.com/RedberryProducts/photo-kiosk/releases/latest), checks GitHub’s SHA-256 digest when supplied, installs the application, runs `lbu commit` and `sync`, then **automatically reboots the Pi**. OpenRC starts both services at boot. If saving fails, the script exits without rebooting. No version argument is needed. The installer detects ARM64 on the Pi or AMD64 on an x86_64 VM.

```sh
cd /tmp/photo-kiosk
lbu status
```

Review pending changes since LBU saves all of them, including the contents of `/home/kiosk`. Keep the archive private because it includes credentials.

```sh
git pull --ff-only && sh KioskOS/install-kiosk.sh
```

Reconnect after reboot and verify the deployment.

```sh
rc-service kiosk-web status
wget -O /dev/null http://127.0.0.1:8080/up
wget -O /dev/null http://127.0.0.1:8080/
```

OpenRC runs `app` as `kiosk-web` from `/home/kiosk/kiosk-web/`. That directory contains `app`, `public/` and `.env`. The installer makes `/home/kiosk` root-owned with mode 1771 so Chromium can create files as `kiosk` while the app directory remains protected.

Chromium waits for `/up` on each launch. For a recovery test while idle, run the following as root.

```sh
pkill -KILL -u kiosk-web -x app
sleep 4
wget -O /dev/null http://127.0.0.1:8080/up
```

OpenRC retries exited processes indefinitely with a two-second delay. An administrative stop or a hung process will not trigger this recovery. Check `/tmp/kiosk-web-error.log` and `/tmp/kiosk-error.log` for startup failures.

## Hide the pointer on Alpine 3.25

Run `sh KioskOS/remove_mouse.sh` as root from the checkout between sessions. This downloads and verifies Cage 0.3.1, temporarily installs build tools, and builds a separate `/usr/local/bin/cage-no-cursor` against wlroots 0.20. It clears cursor images while leaving mouse and touch input enabled. The script removes the earlier invisible theme, updates the installed launcher, commits LBU and reboots.

The packaged Cage executable stays installed. Rerun the script after changing wlroots versions. To restore the stock pointer, run as root:

```sh
sed -i 's|-- /usr/local/bin/cage-no-cursor -- chromium|-- cage -- chromium|' /usr/local/bin/start-kiosk
lbu include -r /usr/local/bin/cage-no-cursor
rm -f /usr/local/bin/cage-no-cursor
lbu commit && sync && reboot
```

## Build a release asset

From the repository root with Go 1.27 and Node/npm installed, substitute the desired release version.

```sh
sh KioskOS/build-kiosk.sh 1.1.1
```

Attach `KioskOS/kiosk-webapp-1.1.1-linux-arm64.tar.gz` to the GitHub release. Set `GOARCH=amd64` to build the VM asset. Each release should contain exactly one asset per supported architecture named `kiosk-webapp-MAJOR.MINOR.PATCH-linux-ARCH.tar.gz`. The archive contains the Laravel Go executable `kiosk` (installed as `app` for OpenRC) and `public/` including `public/build/manifest.json` at its root. The OS files and device credentials stay separate.
