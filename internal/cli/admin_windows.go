//go:build windows

package cli

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// requireAdmin verifies that the current process has elevated Administrator privileges (NFR-01).
func requireAdmin() error {
	if !windows.GetCurrentProcessToken().IsElevated() {
		return fmt.Errorf("administrator privileges are required; please run PowerShell or Command Prompt as Administrator")
	}
	return nil
}
