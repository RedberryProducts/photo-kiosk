// Package deploy installs the latest release on the kiosk machine.
package deploy

// The KioskOS script that installs the latest release. The doas rule on the kiosk must name this exact path.
const script = "/usr/local/lib/kiosk/deploy.sh"
