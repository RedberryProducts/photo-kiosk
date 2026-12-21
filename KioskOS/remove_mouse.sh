#!/bin/sh
# Alpine 3.25: hide Cage's pointer without disabling mouse or touch events.
set -eu
launcher=/usr/local/bin/start-kiosk
binary=/usr/local/bin/cage-no-cursor
theme=/usr/share/icons/invisible
conf=/etc/conf.d/kiosk
[ "$(id -u)" = 0 ] || { echo 'Run as root.' >&2; exit 1; }
grep -Eq 'dbus-run-session -- (cage|/usr/local/bin/cage-no-cursor|"\$compositor") -- chromium' "$launcher" || {
    echo "Unrecognized Cage launcher: $launcher" >&2
    exit 1
}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"
curl -fsSL --proto '=https' https://github.com/cage-kiosk/cage/archive/refs/tags/v0.3.1.tar.gz -o cage.tar.gz
# Same source and digest as the Alpine 3.25 Cage package.
echo 'b220767df979e4315233643d8285c9a26925684f95ef1d0c3ad87e05042598c33e630ba960a5569e3ee971a2e86ff0f44ac7361f03dcc5dee78995faa8fa1189  cage.tar.gz' | sha512sum -c -
tar xzf cage.tar.gz
cd cage-0.3.1
# Clear the initial image and the image requested by a Wayland client.
sed -i -e 's/wlr_cursor_set_xcursor(seat->cursor, .*);/wlr_cursor_unset_image(seat->cursor);/' \
       -e 's/wlr_cursor_set_surface(seat->cursor, .*);/wlr_cursor_unset_image(seat->cursor);/' seat.c
[ "$(grep -c 'wlr_cursor_unset_image(seat->cursor)' seat.c)" = 3 ]

apk add --no-cache --virtual .kiosk-cage-build build-base meson wlroots0.20-dev wayland-protocols
trap 'apk del .kiosk-cage-build; rm -rf "$work"' EXIT
meson setup build --buildtype=release --wrap-mode=nofallback -Dman-pages=disabled
meson compile -C build -j 2
apk del .kiosk-cage-build
trap 'rm -rf "$work"' EXIT
build/cage -v
install -m 755 build/cage "$binary.new"
mv -f "$binary.new" "$binary"

# Remove only the previous script's settings and cursor files.
if [ -f "$conf" ] && grep -qx 'export XCURSOR_THEME=invisible' "$conf"; then
    sed -i '/^export XCURSOR_THEME=invisible$/d; /^export XCURSOR_SIZE=24$/d' "$conf"
    if ! grep -q '[^[:space:]]' "$conf"; then
        lbu include -r "$conf"
        rm -f "$conf"
    fi
fi
lbu include -r "$theme"
if [ -d "$theme/cursors" ]; then
    for name in default arrow pointer hand1 hand2 crosshair text xterm wait progress help move grab grabbing not-allowed zoom-in zoom-out watch left_ptr_watch; do
        file=$theme/cursors/$name
        if [ "$(readlink "$file" || true)" = left_ptr ]; then rm -f "$file"; fi
    done
    rm -f "$theme/cursors/left_ptr"
    rmdir "$theme/cursors" "$theme" 2>/dev/null || true
fi
sed -i 's|dbus-run-session -- cage -- chromium|dbus-run-session -- /usr/local/bin/cage-no-cursor -- chromium|' "$launcher"
lbu include "$binary" "$launcher"
lbu commit
sync
reboot
