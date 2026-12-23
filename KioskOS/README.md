# Photo kiosk on diskless Alpine

## Install or update

Use a full checkout on the Pi. Enable Alpine's main and community repositories and configure the persistent APK cache, LBU, udev, seatd, D-Bus and the kiosk user during initial setup. As root, clone once into a temporary directory.

```sh
apk add doas git ca-certificates
git clone https://github.com/RedberryProducts/photo-kiosk.git /tmp/photo-kiosk
```

Every deployment runs `apk add` for `doas`, the download tools, browser and graphics stack, input devices, camera and Python sensor service. It then runs `apk cache sync` so the packages are available after a diskless reboot. If either step fails, deployment stops before downloading the release or rebooting.

Each deployment overwrites the installed OpenRC scripts for `kiosk-sensor`, `kiosk-web`, `kiosk` and `bootsplash`, the Chromium launcher and the managed browser policy from the checkout. Boot splash enablement stays unchanged. If the checkout is missing any of these files, the installer stops before making changes.

The installer adds `kiosk-web` to the `camera` group and installs the Canon USB rule for udev. After reboot, check `id kiosk-web` and `gphoto2 --auto-detect`. With the booth running, test the preview via `curl -s --max-time 8 http://127.0.0.1:8080/api/camera-preview | head -c 100 | strings`. A working stream starts with a frame header and `Content-Type: image/jpeg`. Avoid a second capture process while the booth holds the USB device.

Before deploying, prepare `/home/kiosk/.env` as root with mode 600. For an existing kiosk, reuse its current configuration and `APP_KEY`. For a fresh setup, use `KioskOS/.env.example` as a template and set a unique `APP_KEY`. Configure `SERVER_URL`, `KIOSK_TOKEN` and `REVERB_*` for cloud features.

Every deployment copies `/home/kiosk/.env` over `/home/kiosk/kiosk-web/.env`. Edit the source and rerun the installer to apply changes. A service restart alone reads the deployed copy. The installer stops before downloading if the source is missing, empty or a symlink.

Run as root between sessions. Clone again if a reboot cleared the temporary checkout. Each invocation downloads the matching Linux asset from the [latest GitHub release](https://github.com/RedberryProducts/photo-kiosk/releases/latest), checks GitHub’s SHA-256 digest when supplied, installs the application, runs `lbu commit` and `sync`, then **automatically reboots the Pi**. OpenRC starts the sensor, web app and browser at boot. If saving fails, the script exits without rebooting. No version argument is needed. The installer detects ARM64 on the Pi or AMD64 on an x86_64 VM.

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

## FC-22 sensor

The installer adds Python 3 if needed, loads `i2c-dev` at boot and grants the dedicated `kiosk-sensor` account access to `/dev/i2c-1` through udev. The Pi must have I2C bus 1 enabled and the ADC at address `0x49`. The sensor service starts independently of the browser and web app, even with the ADC missing.

At service startup OpenRC also sets group `kiosk-sensor` and mode `0660` on an existing `/dev/i2c-1`. If the log reports permission denied, run `rc-service kiosk-sensor restart` and check `ls -l /dev/i2c-1`. Expect `crw-rw----` and group `kiosk-sensor`. The device node is recreated at boot, so saving a manual permission change with LBU alone will not work.

`GET /` on TCP port 8081 allows unauthenticated reads on all IPv4 interfaces, including cross-origin browser requests. Keep this port on a trusted network. From another machine, replace `127.0.0.1` with the Pi's IP address.

```sh
rc-service kiosk-sensor status
curl -i --max-time 3 http://127.0.0.1:8081/
tail /tmp/kiosk-sensor-error.log
```

A successful response contains one signed reading and both voltages in volts, for example `{"raw":12345,"adc_voltage":1.543125,"fc22_voltage":3.08625}`. The service sends `Access-Control-Allow-Origin: *` even on 503 responses and skips request logging. The service reads continuously, waiting half a second between attempts. Every attempt reopens the bus in a separate process with a one-second timeout. All clients share the latest sample, so polling four times per second can return the same sample more than once.

Before the first reading, after a failed attempt or when the sample reaches 1.5 seconds old, the endpoint returns HTTP 503 with `{"error":"sensor unavailable"}`. To check recovery, start with the ADC unavailable and repeat the request after restoring it. Expect HTTP 200 without restarting the service. If 503 persists, check the log and `ls -l /dev/i2c-1`. A disconnected analog probe can still produce a voltage if the ADC itself remains reachable.

Run the hardware-independent tests from the repository root with `python3 -B -m unittest discover -s KioskOS/tests`.

## Deploy or reboot from the Admin terminal

Complete the initial setup above first. Run `id -un` in the Admin terminal and confirm it prints `kiosk-web`. The [terminal shell](../KioskWebApp/terminal/pty_linux.go) inherits the [OpenRC service](etc/init.d/kiosk-web) account. Chromium runs separately as `kiosk`.

**Access scope** — These rules allow any process running as `kiosk-web` to run both scripts as root. `doas` cannot distinguish an Admin terminal session from the rest of the app. If only terminal sessions may have this access, separate the terminal into its own service account before granting permissions.

### One-time setup on the Pi

The installer installs `doas` and Git on every deployment. If a restored backup lacks the scripts or permission rules, run the following once as root. Use a root-owned directory so `kiosk-web` cannot replace the scripts. The deploy script clones into a fresh private directory on every run and cleans it up on exit. This avoids running `rm -rf photo-kiosk` in the caller's working directory.

```sh
install -d -o root -g root -m 755 /usr/local/lib/kiosk

cat > /usr/local/lib/kiosk/deploy.sh <<'EOF'
#!/bin/sh
set -eu
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
cd /
work=$(mktemp -d /tmp/kiosk-deploy.XXXXXX)
trap 'rm -rf "$work"' EXIT
git clone https://github.com/RedberryProducts/photo-kiosk.git "$work/photo-kiosk"
cd "$work/photo-kiosk/KioskOS"
./install-kiosk.sh
EOF

cat > /usr/local/lib/kiosk/reboot.sh <<'EOF'
#!/bin/sh
exec /sbin/reboot
EOF

chown root:root /usr/local/lib/kiosk/deploy.sh /usr/local/lib/kiosk/reboot.sh
chmod 700 /usr/local/lib/kiosk/deploy.sh /usr/local/lib/kiosk/reboot.sh

mkdir -p /etc/doas.d
cat > /etc/doas.d/99-kiosk.conf <<'EOF'
deny kiosk-web
permit nopass kiosk-web as root cmd /usr/local/lib/kiosk/deploy.sh args
permit nopass kiosk-web as root cmd /usr/local/lib/kiosk/reboot.sh args
EOF
chmod 600 /etc/doas.d/99-kiosk.conf
lbu include /usr/local/lib/kiosk
lbu status
```

The trailing `args` allows no arguments. Check for later rules granting `kiosk-web` broader access, including any `reboot.conf` for the separate Admin **Reboot** button. The terminal uses the wrapper below and needs no direct permission for `/sbin/reboot`. Review the pending LBU changes, then save as root.

```sh
lbu commit && sync
```

### Admin terminal commands

Between photo sessions, open the kiosk’s Admin terminal and run **one** command. Keep the terminal open until the Pi reboots. Closing it early can interrupt deployment. Deployment runs the repository's default branch installer as root, saves all pending LBU changes and automatically reboots on success. Only enable it if you trust everyone who can change that branch or publish releases.

```sh
doas -n /usr/local/lib/kiosk/deploy.sh
```

To reboot without deploying, run

```sh
doas -n /usr/local/lib/kiosk/reboot.sh
```

## USB receipt printer

The installer adds `kiosk-web` to Alpine's `lp` group. With `PRINTER_QUEUE` empty, the app sends ESC/POS data directly to `PRINTER_DEVICE` (default `/dev/usb/lp0`).

After reboot, run these checks as root. The device should grant write access to group `lp`, and `id` should list `lp`.

```sh
ls -l /dev/usb/lp0
id kiosk-web
```

On an older installation, if `lp` is missing from the user's groups, run these commands between sessions. Review all pending changes before you commit them.

```sh
addgroup kiosk-web lp
rc-service kiosk-web restart
lbu status
lbu commit
```

To print a test receipt as the service user, run this as root. Substitute the configured device path if it differs.

```sh
su -s /bin/sh kiosk-web -c 'printf "Kiosk printer test\n\n\n\n" > /dev/usb/lp0'
```

## Mouse cursor and touchscreen recovery

The booth page hides the cursor with `cursor-none`. The udev rule in `90-kiosk-no-cursor.rules` ignores only the Pi's HDMI pointing sticks. Some touchscreens report taps as mouse clicks, so filtering USB mouse devices can disable touch.

The launcher sets `WLR_LIBINPUT_NO_DEVICES=1` so Cage can start before the touchscreen connects. A visible booth page alone does not confirm that taps work. Each deployment replaces the launcher and cursor rule with the versions in the checkout.

On each OpenRC start, `kiosk` loads `hid-multitouch` and refreshes udev input events before launching Cage. This handles the ILITEK controller switching drivers during boot. Each udev settle wait is limited to five seconds. If the refresh fails, the service warns and starts the display anyway.

After deploying, test a tap immediately after reboot, before reconnecting USB or restarting services. If touch fails, run `libinput debug-events` as root and tap the screen. Press Ctrl+C, then try `rc-service kiosk restart` and compare. LBU saves files, so a manual udev refresh alone does not persist across reboots.

If a restored backup displays the booth but ignores taps, run these checks as root.

```sh
libinput list-devices
grep -n '222a' /etc/udev/rules.d/90-kiosk-no-cursor.rules
```

If the rule filters vendor `222a`, disable the old rule between sessions to test touch without a full deployment.

```sh
rule=/etc/udev/rules.d/90-kiosk-no-cursor.rules
mv "$rule" "$rule.disabled" &&
    udevadm control --reload-rules &&
    udevadm trigger --subsystem-match=input --action=add &&
    udevadm settle &&
    rc-service kiosk restart
```

Reconnect the touchscreen's USB data cable and test a tap on the booth page. If touch works, review `lbu status` and run `lbu commit && sync` to keep the workaround across reboots. The next deployment from an updated checkout restores the HDMI-only rule. If taps still fail, check the cable and run `libinput list-devices` again. Look for both touch and pointer devices.

## Build a release asset

From the repository root with Go 1.27 and Node/npm installed, substitute the desired release version.

```sh
sh KioskOS/build-kiosk.sh 1.1.1
```

Attach `KioskOS/kiosk-webapp-1.1.1-linux-arm64.tar.gz` to the GitHub release. Set `GOARCH=amd64` to build the VM asset. Each release should contain exactly one asset per supported architecture named `kiosk-webapp-MAJOR.MINOR.PATCH-linux-ARCH.tar.gz`. The archive contains the Laravel Go executable `kiosk` (installed as `app` for OpenRC) and `public/` including `public/build/manifest.json` at its root. The OS files and device credentials stay separate.
