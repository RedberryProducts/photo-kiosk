# Interface
setup-interfaces
rc-service networking restart
rc-update add networking boot
setup-dns

# Setup
setup-ntp
setup-timezone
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
chown kiosk:kiosk /home/kiosk
chmod 700 /home/kiosk

# Check seatd. If not exists, check service and start again
ls -l /run/seatd.sock


# Create kisk page html
mkdir -p /opt/dashboard
nano /opt/dashboard/index.html



# Create kiosk launcher
mkdir -p /usr/local/bin
nano /usr/local/bin/start-kiosk

# make kiosk script executable
chmod +x /usr/local/bin/start-kiosk

apk add xwayland libinput libinput-udev eudev seatd libinput-tools
# Try launching it manually
su -s /bin/sh kiosk -c /usr/local/bin/start-kiosk

# If it fails because of virtual GPU acceleration, try adding this and chromium argument: --disable-gpu
export WLR_RENDERER=pixman



#Automatically launch at boot
nano /etc/init.d/kiosk
chmod +x /etc/init.d/kiosk
rc-update add kiosk default

# To troubleshoot
cat /tmp/kiosk-error.log


# Add everything to LBU
lbu include /opt/dashboard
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

# Let the "camera" group open the Canon on USB, and put the user that runs the kiosk web app in it
# (replace <app-user> with that user).
addgroup -S camera
addgroup <app-user> camera
# etc/udev/rules.d/90-photo-camera.rules from this repo:
nano /etc/udev/rules.d/90-photo-camera.rules
udevadm control --reload
udevadm trigger --subsystem-match=usb

# Check: the camera is found, and the app user can take a photo.
gphoto2 --auto-detect
su -s /bin/sh <app-user> -c 'gphoto2 --capture-image-and-download --stdout > /tmp/test.jpg'

# The launcher now opens the booth (http://localhost:8010/?camera=dslr) and the Chromium policy allows it.
lbu include /etc/udev/rules.d/90-photo-camera.rules
apk cache sync
lbu commit
