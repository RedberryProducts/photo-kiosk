# Photo kiosk on diskless Alpine

For a configured booth, go to [Install or update](#install-or-update) or [Test a branch on the Pi](#test-a-branch-on-the-pi). For a restored SD card, check storage first. For a running booth, see [sensor diagnostics](#fc-22-sensor), [touchscreen recovery](#mouse-cursor-and-touchscreen-recovery), [printing](#usb-receipt-printer) or [remote administration](#deploy-or-reboot-from-the-admin-terminal).

## Raspberry Pi 5 setup and recovery

Run these commands as root from the Pi console. Skip steps already configured on the restored image. Network changes can disconnect SSH. The steps assume a bootable Alpine card with an existing ext4 data partition.

### Check the SD card before writing

```sh
cat /proc/partitions
blkid
mount
cat /etc/fstab
```

On this booth, `mmcblk0p1` holds the firmware and `mmcblk0p2` holds the APK cache and LBU backup. Confirm the device names and filesystem types. If the data partition is missing, unrecognized, or fails to mount with `Invalid argument`, stop and check `dmesg | tail -40`. A partition entry alone does not prove it contains a filesystem. Preserve recoverable data before any repair. **Do not run the partitioning or formatting commands in the historical setup notes on a restored card.**

For a confirmed ext4 data partition, mount it if needed.

```sh
mkdir -p /media/mmcblk0p2
mountpoint -q /media/mmcblk0p2 || mount -t ext4 /dev/mmcblk0p2 /media/mmcblk0p2
df -h /media/mmcblk0p2
ls -la /media/mmcblk0p2
```

Continue only if the expected partition is mounted there and writable. Copy any existing `*.apkovl.tar.gz` to safe storage before committing changes. Check for a stale UUID or a conflicting mount entry in `/etc/fstab` after changing cards. With no conflicting entry, configure persistence.

```sh
grep -q '^[^#[:space:]]*[[:space:]]\+/media/mmcblk0p2[[:space:]]' /etc/fstab ||
    echo '/dev/mmcblk0p2 /media/mmcblk0p2 ext4 defaults,noatime 0 2' >> /etc/fstab
setup-lbu mmcblk0p2
setup-apkcache /media/mmcblk0p2/cache
readlink /etc/apk/cache
grep '^LBU_MEDIA=' /etc/lbu/lbu.conf
```

Expect `/media/mmcblk0p2/cache` and `LBU_MEDIA=mmcblk0p2`. The cache supplies packages on reboot. LBU saves configuration and explicitly included files. Neither replaces the other.

### Network, repositories and SSH

Choose Ethernet or Wi-Fi and DHCP in the network wizard. Run `setup-dns` if DHCP does not provide working DNS. Enable main and community for the installed Alpine release.

```sh
setup-interfaces
rc-update add networking boot
rc-service networking restart
ip -4 addr
ip route
setup-ntp busybox
setup-apkrepos -c -1
apk update
setup-sshd
rc-service sshd status
```

Select OpenSSH. For root access with a public key, choose `prohibit-password` and supply your public key. Test `ssh root@<pi-ip>` from another machine before leaving the console. Use `setup-keymap` if the console keyboard layout needs changing.

### Packages, services and kiosk account

This is the package list from [install-kiosk.sh](install-kiosk.sh). On a restored system the installer can repeat this step. For first setup, install these before configuring devices and groups.

```sh
apk add doas git curl jq ca-certificates \
    chromium cage xwayland seatd dbus mesa-dri-gallium font-dejavu \
    eudev libinput libinput-udev libinput-tools \
    gphoto2 libusb python3
setup-devd udev
apk cache sync
rc-update add dbus default
rc-update add seatd default
rc-service dbus start
rc-service seatd start

id kiosk >/dev/null 2>&1 || adduser -D -s /sbin/nologin kiosk
for group in video input seat; do
    id -Gn kiosk | grep -qw "$group" || addgroup kiosk "$group"
done
mkdir -p /home/kiosk
chown root:kiosk /home/kiosk
chmod 1771 /home/kiosk
id kiosk
ls -l /run/seatd.sock
```

Plymouth is optional. If restoring a configured boot splash, run `apk add plymouth plymouth-themes plymouth-drm plymouth-openrc-plugin bash` before the final cache sync. See the [splash setup notes](spinner_setup.sh) for theme and boot settings.

### Graphics and I2C firmware settings

The installer does not edit the firmware partition. Check that `/media/mmcblk0p1` is mounted and that `config.txt` includes `usercfg.txt`. On this Pi 5, inspect existing settings before editing.

```sh
mount | grep /media/mmcblk0p1
grep usercfg.txt /media/mmcblk0p1/config.txt
cat /media/mmcblk0p1/usercfg.txt
```

If settings are missing, remount the normally read-only boot partition and edit the file. Preserve the splash and other overlays.

```sh
mount -o remount,rw /media/mmcblk0p1
vi /media/mmcblk0p1/usercfg.txt
```

Ensure these settings apply to the Pi 5. Avoid duplicates and remove conflicting I2C disable settings.

```ini
[all]
dtoverlay=vc4-kms-v3d-pi5
dtparam=i2c_arm=on
```

```sh
sync
mount -o remount,ro /media/mmcblk0p1
```

Firmware changes take effect on reboot. The installer supplies the `i2c-dev` module configuration and device permissions.

### Save the restored system

Review what is under `/root` before including it. Move temporary checkouts and large downloads out of that directory. Keep the archive private because it can contain SSH keys, credentials and shell history.

```sh
lbu include /root /home/kiosk
if [ -d /usr/local/lib/kiosk ]; then lbu include /usr/local/lib/kiosk; fi
apk cache sync
lbu status
```

Once the pending changes look correct, save them and verify the archive.

```sh
lbu commit && sync
ls -lh /media/mmcblk0p2/*.apkovl.tar.gz
du -sh /media/mmcblk0p2/cache
```

Continue with the installer below. It explicitly includes the kiosk home, OpenRC scripts, launcher, sensor program, module configuration, udev rules and Chromium policy in LBU. Restore the [Admin terminal scripts and permissions](#one-time-setup-on-the-pi) separately if missing.

## Install or update

Use a full checkout on the Pi. Enable Alpine's main and community repositories and configure the persistent APK cache, LBU, udev, seatd, D-Bus and the kiosk user during initial setup. As root, clone once into a temporary directory.

```sh
apk add doas git ca-certificates
git clone https://github.com/RedberryProducts/photo-kiosk.git /tmp/photo-kiosk
```

Every persistent deployment runs `apk add` for `doas`, the download tools, browser and graphics stack, input devices, camera and Python sensor service. It then runs `apk cache sync` so the packages are available after a diskless reboot. If either step fails, deployment stops before downloading the release or rebooting.

The installer checks for `udev`, `udev-trigger` and `udev-settle` in `sysinit` and `udev-postmount` in `default`. If any registration is missing, it runs Alpine's `setup-devd udev` before syncing packages. This selects udev as the device manager and replaces mdev or mdevd if configured.

Each persistent deployment overwrites the installed OpenRC scripts for `kiosk-sensor`, `kiosk-web`, `kiosk` and `bootsplash`, the Chromium launcher and the managed browser policy from the checkout. Boot splash enablement stays unchanged. If the checkout is missing any of these files, the installer stops before making changes.

The installer adds `kiosk-web` to the `camera` group and installs the Canon USB rule for udev. After reboot, check `id kiosk-web` and `gphoto2 --auto-detect`. With the booth running, test the preview via `curl -s --max-time 8 http://127.0.0.1:8080/api/camera-preview | head -c 100 | strings`. A working stream starts with a frame header and `Content-Type: image/jpeg`. Avoid a second capture process while the booth holds the USB device.

Before deploying, prepare `/home/kiosk/.env` as root with mode 600. For an existing kiosk, reuse its current configuration and `APP_KEY`. For a fresh setup, use `KioskOS/.env.example` as a template and set a unique `APP_KEY`. Configure `SERVER_URL`, `KIOSK_TOKEN` and `REVERB_*` for cloud features.

The installer uses `/media/mmcblk0p2/photo-queue` for pending visits by default. It creates a private directory for `kiosk-web` on the mounted data partition and adds the path to the deployed environment. To use another disk, set `PHOTO_QUEUE_DIR` in `/home/kiosk/.env` and make the directory writable by `kiosk-web`. Keep it outside the web root and the boot overlay. Use the public gallery origin for `SERVER_URL`, and keep the kiosk clock accurate for offline event assignment.

Every persistent deployment copies `/home/kiosk/.env` over `/home/kiosk/kiosk-web/.env`. Edit the source and rerun the installer to apply changes. A service restart alone reads the deployed copy. The installer stops before downloading if the source is missing, empty or a symlink.

Run as root between sessions. Clone again if a reboot cleared the temporary checkout. With no arguments the installer downloads the matching Linux asset from the [latest GitHub release](https://github.com/RedberryProducts/photo-kiosk/releases/latest), checks GitHub’s SHA-256 digest when supplied, installs the application, runs `lbu commit` and `sync`, then **automatically reboots the Pi**. OpenRC starts the sensor, web app and browser at boot. If saving fails, the script exits without rebooting. No version argument is needed. The installer detects ARM64 on the Pi or AMD64 on an x86_64 VM.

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
rc-status
rc-service kiosk-web status
rc-service kiosk status
rc-service kiosk-sensor status
ls -l /dev/dri/ /dev/i2c-1
curl -i --max-time 3 http://127.0.0.1:8081/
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

### Recover a missing bus or permission error

If the device node is missing, check the [firmware settings](#graphics-and-i2c-firmware-settings) and try the following. Loading the module cannot enable a bus disabled in firmware.

```sh
cat /etc/modules-load.d/kiosk-sensor.conf
modprobe i2c-dev
ls -l /dev/i2c*
dmesg | grep -i i2c
```

If the log shows `[Errno 13] Permission denied` and the node exists, inspect the account and rule. Reapply the rule and restart the service.

```sh
id kiosk-sensor
cat /etc/udev/rules.d/90-kiosk-sensor.rules
udevadm control --reload-rules
udevadm trigger --subsystem-match=i2c-dev --action=add
udevadm settle --timeout=5
rc-service kiosk-sensor restart
ls -l /dev/i2c-1
```

On an older image without the startup permission fix, apply the restricted permissions temporarily as root.

```sh
chgrp kiosk-sensor /dev/i2c-1 && chmod 0660 /dev/i2c-1
rc-service kiosk-sensor restart
sleep 2
curl -i --max-time 3 http://127.0.0.1:8081/
tail /tmp/kiosk-sensor-error.log
```

Deploy the updated installer for the persistent fix. After reboot, verify HTTP 200 **before** restarting anything manually. If permissions are correct but the log reports an I/O error, check the ADC power, wiring and address. Optional diagnostics with `apk add i2c-tools` and `i2cdetect -l` list available buses.

Run the hardware-independent tests from the repository root with `python3 -B -m unittest discover -s KioskOS/tests`.

## Deploy or reboot from the Admin terminal

Complete the initial setup above first. Run `id -un` in the Admin terminal and confirm it prints `kiosk-web`. The [terminal shell](../KioskWebApp/terminal/pty_linux.go) inherits the [OpenRC service](etc/init.d/kiosk-web) account. Chromium runs separately as `kiosk`.

**Access scope** — These rules allow any process running as `kiosk-web` to run both scripts as root. `doas` cannot distinguish an Admin terminal session from the rest of the app. If only terminal sessions may have this access, separate the terminal into its own service account before granting permissions.

### Install doas on a restored Pi

The installer includes `doas` and Git on every deployment. To restore them independently, run these commands as root after configuring networking, APK cache and LBU.

```sh
apk update && apk add doas git ca-certificates && apk cache sync
command -v doas
lbu status
```

Review pending changes, then save the installed packages and configuration.

```sh
lbu commit && sync
```

Installing the package alone grants no deployment permissions. If the two root-owned scripts and the rules below are already in place, skip their setup.

### One-time setup on the Pi

If a restored backup lacks the scripts or permission rules, run the following once as root. Use a root-owned directory so `kiosk-web` cannot replace the scripts. The deploy script clones into a fresh private directory on every run and cleans it up on exit. This avoids running `rm -rf photo-kiosk` in the caller's working directory.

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

### Verify the saved Admin scripts

Every deployment includes `/usr/local/lib/kiosk` in LBU when the directory exists. The installer does not create missing wrappers or grant Admin permissions. On a restored Pi, check the live files and the saved overlay separately. Use the actual archive path if the hostname or LBU medium differs.

```sh
ls -l /usr/local/lib/kiosk/deploy.sh /usr/local/lib/kiosk/reboot.sh /etc/doas.d/99-kiosk.conf
archive="/media/mmcblk0p2/$(hostname).apkovl.tar.gz"
tar -tzf "$archive" | grep -E '(^|/)(usr/local/lib/kiosk/(deploy|reboot)\.sh|etc/doas\.d/99-kiosk\.conf)$'
```

Expect all three paths. If live files are missing, repeat the [one-time setup](#one-time-setup-on-the-pi). If they exist only on the running system, run `lbu include /usr/local/lib/kiosk`, review `lbu status`, then run `lbu commit && sync` and check the archive again before rebooting.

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

On each OpenRC start, `kiosk` loads `hid-multitouch` and refreshes udev input events before launching Cage. A quiet udev queue can precede the ILITEK driver change. The service checks for the `touch` capability in `libinput list-devices` after each refresh. It tries up to five times, waiting two seconds between attempts. If no touchscreen appears, it warns and continues so the display remains usable. Run `sh KioskOS/tests/test_touchscreen.sh` from the repository root to simulate immediate, late and missing touch input.

After deploying, test a tap immediately after reboot, before reconnecting USB or restarting services. If touch fails, run `libinput debug-events` as root and tap the screen. Press Ctrl+C, then try `rc-service kiosk restart` and compare. LBU saves files, so a manual udev refresh alone does not persist across reboots.

If a restored backup displays the booth but ignores taps, run these checks as root. A growing restart count with `libinput initialization failed, no input devices` indicates Cage exited before Chromium could start.

```sh
tail -50 /tmp/kiosk-error.log
grep WLR /usr/local/bin/start-kiosk
dmesg | grep -iE '222a|hid-multitouch'
libinput list-devices
grep -n '222a' /etc/udev/rules.d/90-kiosk-no-cursor.rules
```

If `libinput list-devices` is empty at boot but a manual refresh restores touch, check `rc-update show | grep udev` and `rc-service udev-trigger status`. A running udev daemon alone does not ensure boot devices were processed. To restore the Alpine runlevels between sessions, run the following as root.

```sh
setup-devd udev && apk cache sync
rc-update show | grep udev
rc-service udev-trigger status
libinput list-devices
lbu status
```

Review the changes and run `lbu commit && sync` on success. Reboot and check touch before any manual refresh. If the runlevels were already correct but the trigger service was stopped, check the boot output for failures.

To repeat the refresh on an older image without changing files, run these commands between sessions and test touch again.

```sh
modprobe hid-multitouch
udevadm control --reload-rules
udevadm trigger --subsystem-match=input --action=add
udevadm settle --timeout=5
rc-service kiosk restart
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

## Test a branch on the Pi

Use a root shell on the configured diskless Pi over SSH or a local console, between sessions. The web service restarts, which disconnects the browser-based admin terminal. Only build a trusted checkout. The installer runs the checkout’s build scripts as root.

```sh
(
    set -eu
    work=$(mktemp -d /tmp/kiosk-test.XXXXXX)
    trap 'rm -rf "$work"' EXIT
    git clone --depth 1 --single-branch --branch add-functionality-to-upload-images-after-being-offline \
        https://github.com/RedberryProducts/photo-kiosk.git "$work/repo"
    cd "$work/repo"
    git log -1 --oneline
    grep -q -- '--temporary)' KioskOS/install-kiosk.sh || { echo 'Update the branch installer first'; exit 1; }
    sh KioskOS/install-kiosk.sh --build --temporary
)
```

The check prevents older installers from silently ignoring the options and rebooting. With the updated checkout already on the Pi, just run the final installer command from the repository root.

| Command from the checkout | App source | Result |
| --- | --- | --- |
| `sh KioskOS/install-kiosk.sh` | Latest GitHub release | Save with LBU and reboot |
| `sh KioskOS/install-kiosk.sh --build` | Current checkout | Save with LBU and reboot |
| `sh KioskOS/install-kiosk.sh --build --temporary` | Current checkout | Restart the running app and browser only |
| `sh KioskOS/install-kiosk.sh --temporary` | Latest GitHub release | Restart the running app and browser only |

The build runs on the Pi using its detected architecture. Use a clean, disposable checkout. The build replaces `KioskWebApp/node_modules` and `public/build`. Alpine needs internet access, recent Node.js/npm and Go 1.27 or a working Go toolchain download. Build dependencies are installed as a temporary APK group and removed after compilation. Go and npm caches use the mounted data partition when available and otherwise use `/tmp`. Check free RAM and disk space before building on diskless Alpine.

Temporary mode leaves the installed `.env`, queued photos, OpenRC scripts and sensor service in place. It checks `http://127.0.0.1:8080/up` before starting the browser and restores the previous files if startup fails. **Reboot without running `lbu commit` to return to the saved installation.** An intervening LBU commit can persist the test build. Use a persistent install for OS changes.

## Build a release asset

From the repository root with Go 1.27 and Node/npm installed, substitute the desired release version.

```sh
sh KioskOS/build-kiosk.sh 1.1.1
```

Attach `KioskOS/kiosk-webapp-1.1.1-linux-arm64.tar.gz` to the GitHub release. Set `GOARCH=amd64` to build the VM asset. Each release should contain exactly one asset per supported architecture named `kiosk-webapp-MAJOR.MINOR.PATCH-linux-ARCH.tar.gz`. The archive contains the Laravel Go executable `kiosk` (installed as `app` for OpenRC) and `public/` including `public/build/manifest.json` at its root. The OS files and device credentials stay separate.
