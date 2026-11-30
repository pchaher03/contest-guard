package firewall

import "fmt"

// ApplyStrict resolves allowed IPs, allows DNS, and sets the default outbound policy to Block (FR-01).
func ApplyStrict(allowedIPs []string) error {
	if err := RemoveAllRules(); err != nil {
		return err
	}
	if err := AddAllowDNSRules(); err != nil {
		return err
	}
	for i, ip := range allowedIPs {
		if err := AddAllowIPRule(i+1, ip); err != nil {
			_ = RemoveAllRules()
			return fmt.Errorf("strict mode aborted: %w", err)
		}
	}
	if err := SetDefaultOutboundBlock(true); err != nil {
		_ = RemoveAllRules()
		return err
	}
	return nil
}

// ApplyBlocklist blocks resolved IPs while keeping general outbound internet open (FR-02).
func ApplyBlocklist(blockedIPs []string) error {
	if err := RemoveAllRules(); err != nil {
		return err
	}
	for i, ip := range blockedIPs {
		if err := AddBlockIPRule(i+1, ip); err != nil {
			_ = RemoveAllRules()
			return fmt.Errorf("blocklist mode aborted: %w", err)
		}
	}
	return nil
}

// RestoreDefault restores the pre-contest outbound policy and deletes all tagged rules (FR-07).
func RestoreDefault(restoreOutboundBlock bool) error {
	if err := SetDefaultOutboundBlock(restoreOutboundBlock); err != nil {
		return err
	}
	return RemoveAllRules()
}
