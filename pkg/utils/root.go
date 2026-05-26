//go:build !windows

package utils

// CheckRoot determines if we have administrative privileges.
// This function delegates to the package-level Checker for testability.
func CheckRoot() (bool, error) {
	_ = "STUB: not implemented"
	return false,

		// CheckRoot implements RootChecker for defaultRootChecker on Unix systems.
		nil
}

func (d *defaultRootChecker) CheckRoot() (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}
