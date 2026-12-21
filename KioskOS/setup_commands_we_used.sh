# Interface
setup-interfaces
rc-service networking restart
rc-update add networking boot
setup-dns

# Setup
setup-ntp
setup-ntp busybox
setup-apkrepos
setup-sshd


# Install packages and Create the persistent partition
apk add --no-cache parted e2fsprogs

parted -s -a optimal /dev/mmcblk0 mkpart primary ext4 137MB 100%
partprobe /dev/mmcblk0

mkfs.ext4 -L alpine-data /dev/mmcblk0p2

# Mount persistent storage
mkdir -p /media/mmcblk0p2

mount /dev/mmcblk0p2 /media/mmcblk0p2

echo '/dev/mmcblk0p2 /media/mmcblk0p2 ext4 defaults,noatime 0 2' >> /etc/fstab

# Configure APK cache
mkdir -p /media/mmcblk0p2/cache

setup-apkcache

apk update
apk cache sync

# Set LBU destination. Alpine automatically searches apkvol
setup-lbu mmcblk0p2
setup-keymap

# Inlcude root in LBU
lbu include /root

#---- Parallels Commands we used-----
# Enable community repos
setup-apkrepos -c -1


apk add \
    chromium \
    cage \
    seatd \
    mesa-dri-gallium \
    font-dejavu \
    dbus \
    eudev \
    nano

# Configure device management:
setup-devd udev

# Enable services:
rc-update add dbus default
rc-update add seatd default

rc-service dbus start
rc-service seatd start


# Check whether system exposes a compatible graphics device:
# Ideally, you should see something similar to: card0, renderD128
# On raspberry pi 5, I needed to run this command
cat > /media/mmcblk0p1/usercfg.txt <<'EOF'
# Raspberry Pi 5 graphics
dtoverlay=vc4-kms-v3d-pi5
EOF
#reboot
ls -la /dev/dri/



# Never run Chromium as root or disable its sandbox. Create new user
adduser -D -s /sbin/nologin kiosk

addgroup kiosk video
addgroup kiosk input
addgroup kiosk seat

# Fix kiosk user permissions
mkdir -p /home/kiosk
chown root:kiosk /home/kiosk
chmod 1771 /home/kiosk

# Check seatd. If not exists, check service and start again
ls -l /run/seatd.sock


apk add curl jq ca-certificates xwayland libinput libinput-udev eudev seatd libinput-tools

# Install the Go application, browser launcher, policy and OpenRC services
# using KioskOS/README.md. The installer commits LBU and reboots automatically.

# To troubleshoot
cat /tmp/kiosk-error.log /tmp/kiosk-web-error.log


# Add everything to LBU
lbu include /etc/init.d/kiosk-web
lbu include /usr/local/bin/start-kiosk
lbu include /home/kiosk
lbu include /etc/init.d/kiosk
lbu include /etc/chromium/policies/

apk cache sync

lbu commit
sync


#---- DSLR camera (Canon EOS 1200D) for the booth -----
# gphoto2 drives the camera; the kiosk web app runs it for the preview and the photos.
apk add gphoto2

# Let the "camera" group open the Canon on USB, and put the kiosk-web user (created by install-kiosk.sh) in it.
addgroup -S camera
addgroup kiosk-web camera
# etc/udev/rules.d/90-photo-camera.rules from this repo:
nano /etc/udev/rules.d/90-photo-camera.rules
udevadm control --reload
udevadm trigger --subsystem-match=usb

# Check: the camera is found, and the app user can take a photo.
gphoto2 --auto-detect
su -s /bin/sh kiosk-web -c 'gphoto2 --capture-image-and-download --stdout > /tmp/test.jpg'
rc-service kiosk-web restart

# The launcher opens the booth with the DSLR (http://127.0.0.1:8080/?camera=dslr).
lbu include /etc/udev/rules.d/90-photo-camera.rules
apk cache sync
lbu commit
