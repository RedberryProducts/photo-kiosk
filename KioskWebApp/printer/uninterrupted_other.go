//go:build !linux

package printer

func uninterrupted(call func() error) error {
	return call()
}
