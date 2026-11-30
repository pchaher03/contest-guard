//go:build !windows

package cli

import "fmt"

func requireAdmin() error {
	return fmt.Errorf("contest-guard can only modify system firewall and hosts rules on Windows")
}
