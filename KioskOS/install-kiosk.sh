#!/bin/sh
set -eu
cd "$(dirname "$0")"
dest=/home/kiosk/kiosk-web
source_env=/home/kiosk/.env
build=no
temporary=no
for option do
    case "$option" in
        --build) build=yes ;;
        --temporary) temporary=yes ;;
        --help|-h)
            echo "Usage: $0 [--build] [--temporary]"
            echo "  --build      Build KioskWebApp from this checkout instead of downloading a release."
            echo "  --temporary  Update only the running diskless kiosk until reboot. Skip LBU."
            exit 0 ;;
        *) echo "Unknown option: $option. See --help." >&2; exit 1 ;;
    esac
done

if [ "$build" = yes ]; then
    for file in build-kiosk.sh ../KioskWebApp/go.mod ../KioskWebApp/package-lock.json; do
        if [ ! -r "$file" ]; then
            echo "Missing $file. Use a complete checkout of the branch you want to build." >&2
            exit 1
        fi
    done
fi
if [ "$temporary" = yes ]; then
    # Keep the running app's configuration, including its actual photo queue path.
    source_env=$dest/.env
    if [ ! -x "$dest/app" ] || [ ! -d "$dest/public" ] || [ -L "$dest" ] ||
        [ "$(stat -c %u "$dest")" != 0 ] || ! rc-service kiosk-web status >/dev/null ||
        ! rc-service kiosk status >/dev/null; then
        echo "Temporary installs require a configured, running kiosk." >&2
        exit 1
    fi
fi

# Paths are relative to KioskOS in the checkout and absolute on the Pi.
set -- /etc/init.d/kiosk-web /etc/init.d/kiosk /etc/init.d/bootsplash \
    /etc/init.d/kiosk-sensor /usr/local/bin/kiosk_sensor.py \
    /etc/udev/rules.d/90-kiosk-sensor.rules /etc/modules-load.d/kiosk-sensor.conf \
    /etc/udev/rules.d/90-photo-camera.rules /etc/udev/rules.d/90-kiosk-no-cursor.rules \
    /usr/local/bin/start-kiosk /etc/chromium/policies/managed/kiosk.json
for file do
    if [ ! -f ".$file" ] || [ ! -r ".$file" ]; then
        echo "Missing or unreadable $PWD$file. Run the installer from a complete KioskOS checkout." >&2
        exit 1
    fi
done
if ! grep -Fxq "directory=$dest" etc/init.d/kiosk-web; then
    echo "The installer and kiosk-web service disagree on the app directory." >&2
    exit 1
fi
id kiosk >/dev/null
if [ -L "$source_env" ] || [ ! -f "$source_env" ] || [ ! -s "$source_env" ]; then
    echo "Provide a non-empty regular file at $source_env before deploying." >&2
    exit 1
fi

case "$(uname -m)" in
    aarch64|arm64) arch=arm64 ;;
    x86_64) arch=amd64 ;;
    *) echo "Unsupported CPU architecture" >&2; exit 1 ;;
esac

if [ "$temporary" = no ]; then
    # Keep the diskless boot cache in sync even when all packages are installed.
    echo "Installing kiosk dependencies..."
    apk add doas git curl jq ca-certificates \
        chromium cage xwayland seatd dbus mesa-dri-gallium font-dejavu \
        eudev libinput libinput-udev libinput-tools \
        gphoto2 libusb python3
    # Restored overlays can have udev installed but no coldplug at boot.
    for service in sysinit/udev sysinit/udev-trigger sysinit/udev-settle default/udev-postmount; do
        if [ ! -x "/etc/runlevels/$service" ]; then
            setup-devd udev
            break
        fi
    done
    apk cache sync
fi

work=$(mktemp -d /home/.kiosk-install.XXXXXX)
tools=
scratch=
cleanup() {
    if [ -n "$tools" ]; then apk del "$tools" || echo "Remove $tools manually." >&2; fi
    if [ -n "$scratch" ]; then rm -rf "$scratch"; fi
    rm -rf "$work"
}
trap cleanup EXIT
api=https://api.github.com/repos/RedberryProducts/photo-kiosk/releases/latest
download() {
    curl --fail --silent --show-error --location --proto '=https' \
        --connect-timeout 15 --max-time 300 --retry 3 -o "$2" "$1"
}

if [ "$build" = yes ]; then
    echo "Building this checkout for linux-$arch..."
    # Keep build tools out of the diskless boot overlay. Prefer the data
    # partition for compiler caches since /tmp lives in RAM on the Pi.
    cache_root=/tmp
    if mountpoint -q /media/mmcblk0p2; then cache_root=/media/mmcblk0p2; fi
    scratch=$(mktemp -d "$cache_root/.kiosk-build.XXXXXX")
    apk add --no-cache --virtual ".kiosk-build-$$" go nodejs npm
    tools=.kiosk-build-$$
    TMPDIR="$scratch" GOPATH="$scratch/go" GOCACHE="$scratch/go-build" \
        npm_config_cache="$scratch/npm" GOTOOLCHAIN=auto GOARCH="$arch" \
        sh ./build-kiosk.sh --stage "$work/release"
    apk del "$tools"
    tools=
    rm -rf "$scratch"
    scratch=
else
    download "$api" "$work/release.json" || {
        echo "Cannot retrieve the latest GitHub release. Check connectivity and release availability." >&2
        exit 1
    }
    jq -e --arg arch "$arch" '
        [.assets[] | select(.name | test("^kiosk-webapp-[0-9]+[.][0-9]+[.][0-9]+-linux-" + $arch + "[.]tar[.]gz$"))]
        | if length == 1 then .[0] else error("Expected one kiosk-webapp release asset for linux-" + $arch) end
    ' "$work/release.json" > "$work/asset.json"
    echo "Downloading $(jq -r .name "$work/asset.json")"
    url=$(jq -er .browser_download_url "$work/asset.json")
    download "$url" "$work/release.tar.gz"
    digest=$(jq -r '.digest // empty' "$work/asset.json")
    if [ -n "$digest" ]; then
        echo "${digest#sha256:}  $work/release.tar.gz" | sha256sum -c -
    fi
    mkdir "$work/release"
    tar -xzf "$work/release.tar.gz" -C "$work/release"
fi
release=$work/release
if [ ! -f "$release/kiosk" ] || [ ! -f "$release/public/build/manifest.json" ]; then
    echo "Release must contain kiosk and public/build/manifest.json" >&2
    exit 1
fi

chmod 755 "$release/kiosk"
chmod -R a+rX "$release/public"

if [ "$temporary" = yes ]; then
    # Both directories are on /home. Keep the old app until the new one is healthy.
    rollback() {
        rc-service kiosk-web stop || true
        if [ -f "$work/old-app" ]; then mv -f "$work/old-app" "$dest/app"; fi
        if [ -d "$work/old-public" ]; then
            if [ -d "$dest/public" ]; then mv "$dest/public" "$work/failed-public"; fi
            mv "$work/old-public" "$dest/public"
        fi
        rc-service kiosk-web start
        rc-service kiosk start
        cleanup
    }
    rc-service kiosk stop
    trap rollback EXIT
    rc-service kiosk-web stop
    mv "$dest/app" "$work/old-app"
    mv "$dest/public" "$work/old-public"
    mv "$release/kiosk" "$dest/app"
    mv "$release/public" "$dest/public"
    rc-service kiosk-web start
    curl -fsS --retry 10 --retry-connrefused --retry-delay 1 --max-time 3 \
        http://127.0.0.1:8080/up >/dev/null
    rc-service kiosk start
    trap cleanup EXIT
    echo "Temporary installation running. Reboot without lbu commit to restore the saved version."
    exit 0
fi

if ! grep -q '^kiosk-sensor:' /etc/group; then
    addgroup -S kiosk-sensor
fi
id kiosk-sensor >/dev/null 2>&1 || adduser -S -D -H -G kiosk-sensor -s /sbin/nologin kiosk-sensor
if ! grep -q '^kiosk-web:' /etc/group; then
    addgroup -S kiosk-web
fi
id kiosk-web >/dev/null 2>&1 || adduser -S -D -H -G kiosk-web -s /sbin/nologin kiosk-web
if ! grep -q '^camera:' /etc/group; then
    addgroup -S camera
fi
if ! id -Gn kiosk-web | grep -qw camera; then
    addgroup kiosk-web camera
fi
if ! id -Gn kiosk-web | grep -qw lp; then
    addgroup kiosk-web lp
fi
umask 022
# Chromium can write its home, but cannot replace the root-owned app directory.
chown root:kiosk /home/kiosk
chmod 1771 /home/kiosk
if [ -L "$dest" ] || { [ -e "$dest" ] && [ "$(stat -c %u "$dest")" != 0 ]; }; then
    echo "Expected a root-owned directory at $dest" >&2
    exit 1
fi
mkdir -p "$dest"
chown root:kiosk-web "$dest"
chmod 750 "$dest"
install -m 640 -g kiosk-web "$source_env" "$work/.env"
# Keep queued images on the data partition, outside the app and LBU overlay.
# Operators who choose another location provision that directory themselves.
if ! grep -Eq '^[[:space:]]*PHOTO_QUEUE_DIR[[:space:]]*=' "$source_env"; then
    queue=/media/mmcblk0p2/photo-queue
    if ! mountpoint -q /media/mmcblk0p2 || [ -L "$queue" ]; then
        echo "Mount the data partition or configure PHOTO_QUEUE_DIR in $source_env." >&2
        exit 1
    fi
    mkdir -p "$queue"
    chown kiosk-web:kiosk-web "$queue"
    chmod 700 "$queue"
    printf '\nPHOTO_QUEUE_DIR=%s\n' "$queue" >> "$work/.env"
fi
mv "$release/kiosk" "$dest/app"
if [ -d "$dest/public" ]; then
    mv "$dest/public" "$work/old-public"
fi
mv "$release/public" "$dest/public"
mv "$work/.env" "$dest/.env"

for file do
    case "$file" in
        /etc/init.d/*|/usr/local/bin/*) mode=755 ;;
        *) mode=644 ;;
    esac
    install -D -m "$mode" ".$file" "$file"
done

rc-update add kiosk-web default
rc-update add kiosk-sensor default
rc-update add kiosk default
# Diskless Alpine can exclude custom init scripts from the boot overlay.
lbu include /home/kiosk "$@"
# Preserve the optional Admin terminal wrappers on restored installations.
if [ -d /usr/local/lib/kiosk ]; then
    lbu include /usr/local/lib/kiosk
fi
echo "Saving the deployment with LBU..."
lbu commit
sync
echo "Deployment saved. Rebooting..."
reboot
