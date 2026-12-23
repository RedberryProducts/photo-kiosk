//go:build !linux

package printer

func status(int) string {
	return "unavailable: Linux only"
}
