work=$(mktemp -d /tmp/kiosk-deploy.XXXXXX) || exit 1
trap 'rm -rf "$work"' EXIT
cd "$work" || exit 1
git clone https://github.com/RedberryProducts/photo-kiosk
cd photo-kiosk/KioskOS
./install-kiosk.sh