//go:build !linux

package deploy

import (
	"context"
	"errors"
)

// Start does nothing here, so a developer's machine never installs a release.
func Start(context.Context) error {
	return errors.New("deploying needs Linux")
}
