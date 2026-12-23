#!/bin/sh
# Exercise the OpenRC pre-start check without touching host devices.
set -eu
cd "$(dirname "$0")"
. ../etc/init.d/kiosk

modprobe() { test "$1" = hid-multitouch; }
sleep() { test "$1" = 2; }
ewarn() { warned=yes; }
udevadm() {
    case "$*" in
        'control --reload-rules') return 0 ;;
        'trigger --subsystem-match=input --action=add') count=$((count + 1)) ;;
        'settle --timeout=2') return 0 ;;
        *) exit 1 ;;
    esac
}
timeout() {
    test "$*" = "2 libinput list-devices" || exit 1
    echo "Capabilities:     pointer"
    if [ "$count" -ge "$ready" ]; then
        echo "Capabilities:     touch"
    fi
}

for ready in 1 3 6; do
    count=0
    warned=no
    refresh_touchscreen
    if [ "$ready" -le 5 ]; then
        test "$count" = "$ready"
        test "$warned" = no
    else
        test "$count" = 5
        test "$warned" = yes
    fi
done
