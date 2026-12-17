# Raspberry Pi — Alpine Linux Plymouth Boot Splash

For Alpine Linux in diskless mode. Run as root.

## 1. Install Plymouth

```sh
apk add plymouth plymouth-themes plymouth-drm plymouth-openrc-plugin bash
export PATH="$PATH:/usr/sbin"
```

## 2. Configure the theme

```sh
ls /usr/share/plymouth/themes
plymouth-set-default-theme -l
plymouth-set-default-theme spinner
plymouth-set-default-theme
```

## 3. Configure Raspberry Pi boot instead of GRUB

Locate the boot partition:

```sh
find /media /boot -name cmdline.txt 2>/dev/null
mount
```

Assuming a microSD card mounted at `/media/mmcblk0p1` (use `/media/sda1` for USB if applicable):

```sh
mount -o remount,rw /media/mmcblk0p1
nano /media/mmcblk0p1/cmdline.txt
```

Append these parameters to the existing line:

```text
quiet splash loglevel=0 logo.nologo vt.global_cursor_default=0 plymouth.ignore-serial-consoles rc_quiet
```

Keep all existing required Alpine boot parameters and keep everything on a single line. No GRUB timeout setting is necessary.

## 4. Disable the Raspberry Pi rainbow splash

```sh
nano /media/mmcblk0p1/usercfg.txt
```

Appent:

```ini
disable_splash=1
```

Ensure the KMS graphics overlay is enabled if supported by your Pi model and Alpine installation:

```ini
dtoverlay=vc4-kms-v3d-pi5
```

Do not duplicate an existing overlay section unnecessarily.

## 5. Configure Plymouth startup

```sh
nano /etc/init.d/bootsplash
```

Content:

```
#!/sbin/openrc-run

description="Graphical boot splash"

depend() {
    need devfs
    after udev udev-trigger mdev
    before networking kiosk
}

start() {
    plymouthd --mode=boot --tty=/dev/tty1
    plymouth show-splash
}

stop() {
    plymouth quit
}
```


```sh
chmod +x /etc/init.d/bootsplash
rc-update add bootsplash sysinit
```

## 6. Disable OpenRC output

```sh
nano /etc/rc.conf
```

```ini
rc_verbose="NO"
rc_logger="NO"
rc_nocolor="YES"
rc_quiet="YES"
```

## 7. Disable terminal login prompts

```sh
nano /etc/inittab
```

Comment out the `getty` entries. Verify SSH access first so you do not lose administrative access.

## 8. Persist diskless configuration

```sh
apk cache sync
lbu commit
sync
mount -o remount,ro /media/mmcblk0p1
reboot
```

## 9. Verify after reboot

```sh
cat /proc/cmdline
ls -l /dev/dri/
rc-service bootsplash status
```

For DRM rendering, a suitable `/dev/dri/card*` device must be available when Plymouth starts.

## GRUB vs. Raspberry Pi

| Configuration | PC (GRUB) | Raspberry Pi |
|---|---|---|
| Boot configuration | `grub.cfg` | `config.txt` |
| Kernel arguments | `linux` line | `cmdline.txt` |
| Boot timeout | `set timeout=0` | Not needed |
| Firmware rainbow screen | N/A | `disable_splash=1` |
| Plymouth configuration | Same | Same |
| OpenRC configuration | Same | Same |
| Diskless persistence | `lbu commit` | `lbu commit` |
| Typical boot partition | `/media/sda1` | `/media/mmcblk0p1` |

Plymouth started through OpenRC rather than the initramfs may leave a short black screen during early boot. The exact boot partition and DRM availability depend on your installation.
