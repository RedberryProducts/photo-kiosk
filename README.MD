# RDBR Photo Kiosk

Project has 3 main modules and 1 informative folder.

#### KioskOS

Here we manage OS level configurations. Current config (lbu commited) .tar.gz, GPIO configs for alcohol sensor, etc.

#### KioskWebApp

Web App for Kiosk that will be installed in KioskOS. This app will be responsible to capture images and upload to
Laravel
Cloud.

#### ServerWebApp

Web App that will be hosted on Laravel Cloud and will save images, display inside corresponding event and allow to
manage Kiosks.

#### KioskBody

All the materials and information we needed to build the box that will hold all the hardware for Kiosk.