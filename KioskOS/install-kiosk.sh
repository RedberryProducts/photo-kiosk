#!/bin/sh
set -eu
cd "$(dirname "$0")"
mount=/media/mmcblk0p2
dest=$mount/kiosk-web
mountpoint -q "$mount" || { echo "$mount must be mounted" >&2; exit 1; }
id kiosk >/dev/null

case "$(uname -m)" in
    aarch64|arm64) arch=arm64 ;;
    x86_64) arch=amd64 ;;
    *) echo "Unsupported CPU architecture" >&2; exit 1 ;;
esac

work=$(mktemp -d "$mount/.kiosk-install.XXXXXX")
trap 'rm -rf "$work"' EXIT
api=https://api.github.com/repos/RedberryProducts/photo-kiosk/releases/latest
download() {
    curl --fail --silent --show-error --location --proto '=https' \
        --connect-timeout 15 --max-time 300 --retry 3 -o "$2" "$1"
}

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
release=$work/release
if [ ! -f "$release/kiosk" ] || [ ! -f "$release/public/build/manifest.json" ]; then
    echo "Release must contain kiosk and public/build/manifest.json" >&2
    exit 1
fi

if ! grep -q '^kiosk-web:' /etc/group; then
    addgroup -S kiosk-web
fi
id kiosk-web >/dev/null 2>&1 || adduser -S -D -H -G kiosk-web -s /sbin/nologin kiosk-web
umask 022
mkdir -p "$dest"
chmod 755 "$release/kiosk"
chmod -R a+rX "$release/public"
mv "$release/kiosk" "$dest/app"
if [ -d "$dest/public" ]; then
    mv "$dest/public" "$work/old-public"
fi
mv "$release/public" "$dest/public"
if [ ! -f "$dest/.env" ]; then
    key=$(su -s /bin/sh kiosk-web -c "cd $dest && ./app key:generate --show")
    [ -n "$key" ]
    umask 027
    sed "s|^APP_KEY=.*|APP_KEY=$key|" .env.example > "$dest/.env"
    umask 022
fi
chown root:kiosk-web "$dest/.env"
chmod 640 "$dest/.env"

install -m 755 etc/init.d/kiosk-web /etc/init.d/kiosk-web
install -m 755 etc/init.d/kiosk /etc/init.d/kiosk
install -D -m 755 usr/local/bin/start-kiosk /usr/local/bin/start-kiosk
policy=etc/chromium/policies/managed/kiosk.json
install -D -m 644 "$policy" "/$policy"

rc-update add kiosk-web default
rc-update add kiosk default
# Diskless Alpine can exclude custom init scripts from the boot overlay.
lbu include /etc/init.d/kiosk-web /etc/init.d/kiosk /usr/local/bin/start-kiosk "/$policy"
rc-service kiosk-web restart
rc-service kiosk restart
