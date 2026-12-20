//go:build !linux && !darwin

package secretfile

import "errors"

func checkFileACL(_, _, _ int, secret bool) error {
	if !secret {
		return nil
	}
	return errors.New("POSIX ACL inspection is unavailable on this platform")
}
