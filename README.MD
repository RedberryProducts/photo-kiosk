# RDBR Photo Kiosk

Project has 3 main modules and 1 informative folder.

#### KioskOS

[KioskOS](KioskOS/README.md) configures diskless Alpine and installs the kiosk's OpenRC services.

See [Pi setup and SD card recovery](KioskOS/README.md#raspberry-pi-5-setup-and-recovery), [deployment](KioskOS/README.md#install-or-update), [doas setup](KioskOS/README.md#install-doas-on-a-restored-pi), [touchscreen recovery](KioskOS/README.md#mouse-cursor-and-touchscreen-recovery) and [I2C permissions](KioskOS/README.md#recover-a-missing-bus-or-permission-error).

The [FC-22 sensor service](KioskOS/README.md#fc-22-sensor) starts at boot and retries automatically when the I2C device reconnects. Anyone who can reach `http://<kiosk-ip>:8081/` can read the latest raw ADC value and both voltages as JSON. The endpoint returns HTTP 503 when no fresh reading is available.

#### KioskWebApp

Web App for Kiosk that will be installed in KioskOS. This app will be responsible to capture images and upload to
Laravel
Cloud.

#### ServerWebApp

Web App that will be hosted on Laravel Cloud and will save images, display inside corresponding event and allow to
manage Kiosks.

#### KioskBody

All the materials and information we needed to build the box that will hold all the hardware for Kiosk.
