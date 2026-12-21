# Photo kiosk on diskless Alpine

## Install or update

Copy the `KioskOS` installer files to the Pi, keeping `install-kiosk.sh`, `.env.example`, `etc/` and `usr/` together. The installer assumes the existing Chromium, Cage, seatd, D-Bus and kiosk user setup, with an executable persistent partition mounted at `/media/mmcblk0p2`.

Run as root from that directory between sessions. Each invocation downloads the matching Linux asset from the [latest GitHub release](https://github.com/RedberryProducts/photo-kiosk/releases/latest), checks GitHub’s SHA-256 digest when supplied, installs the application and restarts both services. No version argument is needed. The installer detects ARM64 on the Pi or AMD64 on an x86_64 VM.

```sh
apk add curl jq ca-certificates
apk cache sync
sh install-kiosk.sh
rc-service kiosk-web status
wget -O /dev/null http://127.0.0.1:8080/up
wget -O /dev/null http://127.0.0.1:8080/
```

Verify the booth appears. The installer creates a unique app key and preserves the existing `/media/mmcblk0p2/kiosk-web/.env` on updates. Set `SERVER_URL`, `KIOSK_TOKEN` and the remote `REVERB_*` values there for cloud features. Run `rc-service kiosk-web restart` after edits. Cookie sessions and memory caching allow the UI to run without a local database.

Save the OpenRC configuration, accounts, launcher and Chromium policy before rebooting. Review pending changes first because LBU commits all of them.

```sh
lbu status
lbu commit
sync
tar -tzf "/media/mmcblk0p2/$(hostname).apkovl.tar.gz" | grep -E 'etc/(init.d|runlevels/default)/kiosk(-web)?$'
```

Before rebooting, confirm both `kiosk` and `kiosk-web` appear under both `etc/init.d` and `etc/runlevels/default`. If OpenRC reports that `kiosk-web` does not exist after an older installation, rerun the updated installer and repeat the save and verification steps. Adjust the archive path if your LBU destination differs.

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
