#!/bin/sh
# Builds Cage without a mouse cursor into /usr/local/bin/cage-no-cursor, which start-kiosk prefers over the
# packaged Cage. The touchscreen also reports itself as a mouse, so the stock Cage draws a cursor.
set -eu
target=/usr/local/bin/cage-no-cursor
version=0.3.1
# The checksum Alpine's cage package uses for the same archive.
sha512=b220767df979e4315233643d8285c9a26925684f95ef1d0c3ad87e05042598c33e630ba960a5569e3ee971a2e86ff0f44ac7361f03dcc5dee78995faa8fa1189

# It stops starting when an Alpine upgrade replaces the wlroots library it was built against.
if [ "$("$target" -v 2>/dev/null)" = "Cage version $version" ]; then
    echo "Cage without a cursor is already installed."
    exit 0
fi

work=$(mktemp -d /tmp/cage-build.XXXXXX)
trap 'apk del -q .cage-build || true; rm -rf "$work"' EXIT
echo "Building Cage $version without a cursor..."
curl --fail --silent --show-error --location --proto '=https' \
    --connect-timeout 15 --max-time 120 --retry 3 -o "$work/cage.tar.gz" \
    "https://github.com/cage-kiosk/cage/archive/refs/tags/v$version.tar.gz"
echo "$sha512  $work/cage.tar.gz" | sha512sum -c -
apk add -q --no-cache --virtual .cage-build gcc musl-dev meson wlroots0.20-dev wayland-protocols
tar -xzf "$work/cage.tar.gz" -C "$work"
cd "$work/cage-$version"

# Show no image wherever Cage draws its own cursor or the browser's. Touch and mouse input still work.
sed -i -E 's/wlr_cursor_set_(xcursor|surface)\(seat->cursor,.*\);/wlr_cursor_unset_image(seat->cursor);/' seat.c
if grep -qE 'wlr_cursor_set_(xcursor|surface)' seat.c || [ "$(grep -c wlr_cursor_unset_image seat.c)" != 3 ]; then
    echo "Cage's cursor code has changed. Update the edit in this script." >&2
    exit 1
fi
meson setup build --buildtype=release -Dman-pages=disabled
meson compile -C build
strip build/cage
./build/cage -v
install -m 755 build/cage "$target"
