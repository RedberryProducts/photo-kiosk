# Photo kiosk on diskless Alpine

## Install or update

Use a full checkout on the Pi. The installer assumes Chromium, Cage, seatd, D-Bus, the kiosk user and Alpine LBU are configured. As root, clone once into a temporary directory.

```sh
apk add git curl jq ca-certificates
apk cache sync
git clone https://github.com/RedberryProducts/photo-kiosk.git /tmp/photo-kiosk
```

Each deployment overwrites the installed OpenRC scripts for `kiosk-web`, `kiosk` and `bootsplash`, the Chromium launcher and the managed browser policy from the checkout. Boot splash enablement stays unchanged. If the checkout is missing any of these files, the installer stops before making changes.

Before deploying, prepare `/home/kiosk/.env` as root with mode 600. For an existing kiosk, reuse its current configuration and `APP_KEY`. For a fresh setup, use `KioskOS/.env.example` as a template and set a unique `APP_KEY`. Configure `SERVER_URL`, `KIOSK_TOKEN` and `REVERB_*` for cloud features.

Every deployment copies `/home/kiosk/.env` over `/home/kiosk/kiosk-web/.env`. Edit the source and rerun the installer to apply changes. A service restart alone reads the deployed copy. The installer stops before downloading if the source is missing, empty or a symlink.

Run as root between sessions. Clone again if a reboot cleared the temporary checkout. Each invocation downloads the matching Linux asset from the [latest GitHub release](https://github.com/RedberryProducts/photo-kiosk/releases/latest), checks GitHub’s SHA-256 digest when supplied, installs the application and restarts both services. No version argument is needed. The installer detects ARM64 on the Pi or AMD64 on an x86_64 VM.

```sh
cd /tmp/photo-kiosk
git pull --ff-only && sh KioskOS/install-kiosk.sh
rc-service kiosk-web status
wget -O /dev/null http://127.0.0.1:8080/up
wget -O /dev/null http://127.0.0.1:8080/
```

OpenRC runs `app` as `kiosk-web` from `/home/kiosk/kiosk-web/`. That directory contains `app`, `public/` and `.env`. The installer makes `/home/kiosk` root-owned with mode 1771 so Chromium can create files as `kiosk` while the app directory remains protected.

Run the following after every update or configuration change. The LBU archive includes the application, assets and credentials, so keep it private and allow enough space for the larger archive. Review pending changes first because LBU commits all of them.

```sh
lbu status
lbu commit
sync
tar -tzf "/media/mmcblk0p2/$(hostname).apkovl.tar.gz" | grep -E 'etc/(init[.]d|runlevels/default)/kiosk(-web)?$|home/kiosk/[.]env$|home/kiosk/kiosk-web/(app|[.]env|public/build/manifest[.]json)$'
```

Before rebooting, confirm the archive contains the binary, both `.env` files and frontend manifest. Check that both `kiosk` and `kiosk-web` appear under both `etc/init.d` and `etc/runlevels/default`. If OpenRC reports that `kiosk-web` does not exist after an older installation, rerun the updated installer and repeat the save and verification steps. Adjust the archive path if your LBU destination differs.

After reboot, check both services with `rc-service kiosk-web status` and `rc-service kiosk status`. Chromium waits for `/up` on each launch. For a recovery test while idle, run the following as root.

```sh
pkill -KILL -u kiosk-web -x app
sleep 4
wget -O /dev/null http://127.0.0.1:8080/up
```

OpenRC retries exited processes indefinitely with a two-second delay. An administrative stop or a hung process will not trigger this recovery. Check `/tmp/kiosk-web-error.log` and `/tmp/kiosk-error.log` for startup failures.

## Build a release asset

From the repository root with Go 1.27 and Node/npm installed, substitute the desired release version.

```sh
sh KioskOS/build-kiosk.sh 1.1.1
```

Attach `KioskOS/kiosk-webapp-1.1.1-linux-arm64.tar.gz` to the GitHub release. Set `GOARCH=amd64` to build the VM asset. Each release should contain exactly one asset per supported architecture named `kiosk-webapp-MAJOR.MINOR.PATCH-linux-ARCH.tar.gz`. The archive contains the Laravel Go executable `kiosk` (installed as `app` for OpenRC) and `public/` including `public/build/manifest.json` at its root. The OS files and device credentials stay separate.
