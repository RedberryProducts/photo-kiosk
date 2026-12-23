package printer

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// LPGETSTATUS from the kernel's linux/lp.h.
const lpGetStatus = 0x060b

// status asks the usblp driver for the printer's port status, without sending it any print data.
func status(fd int) string {
	bits, err := unix.IoctlGetInt(fd, lpGetStatus)
	if err != nil {
		return "unavailable: " + err.Error()
	}

	return fmt.Sprintf("0x%02x paper_out=%t selected=%t error=%t", bits, bits&0x20 != 0, bits&0x10 != 0, bits&0x08 == 0)
}
