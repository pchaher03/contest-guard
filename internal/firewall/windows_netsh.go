package firewall

import (
	"fmt"
	"os/exec"
	"strings"
)

const rulePrefix = "contest_guard_rule_"

// SetDefaultOutboundBlock sets all Windows Firewall profiles (Domain, Private, Public)
// to either Block (true) or Allow (false) for outbound connections.
func SetDefaultOutboundBlock(block bool) error {
	policy := "allowoutbound"
	if block {
		policy = "blockoutbound"
	}

	cmd := exec.Command("netsh", "advfirewall", "set", "allprofiles", "firewallpolicy", "blockinbound,"+policy)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set outbound firewall policy (%s): %w (%s)",
			policy, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// AddAllowIPRule creates a tagged outbound allow rule for a specific IP address.
func AddAllowIPRule(index int, ip string) error {
	name := fmt.Sprintf("%sallow_%d", rulePrefix, index)
	cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+name,
		"dir=out",
		"action=allow",
		"remoteip="+ip,
		"enable=yes",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add allow rule for %s: %w (%s)", ip, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// AddAllowDNSRules allows outbound UDP/TCP port 53 so DNS queries still work in strict mode (FR-01).
func AddAllowDNSRules() error {
	for _, proto := range []string{"UDP", "TCP"} {
		name := fmt.Sprintf("%sallow_dns_%s", rulePrefix, strings.ToLower(proto))
		cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
			"name="+name,
			"dir=out",
			"action=allow",
			"protocol="+proto,
			"remoteport=53",
			"enable=yes",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to add DNS (%s) allow rule: %w (%s)", proto, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// AddBlockIPRule creates a tagged outbound block rule for a specific IP address (FR-02).
func AddBlockIPRule(index int, ip string) error {
	name := fmt.Sprintf("%sblock_%d", rulePrefix, index)
	cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+name,
		"dir=out",
		"action=block",
		"remoteip="+ip,
		"enable=yes",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to add block rule for %s: %w (%s)", ip, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// CountActiveRules returns the number of active Windows Defender Firewall rules
// created by contest-guard (matching DisplayName prefix contest_guard_rule_*).
func CountActiveRules() (int, error) {
	psCmd := fmt.Sprintf(`@(Get-NetFirewallRule -DisplayName '%s*' -ErrorAction SilentlyContinue).Count`, rulePrefix)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psCmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("failed to count active firewall rules: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	var count int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(out)), "%d", &count); err != nil {
		return 0, fmt.Errorf("unexpected rule count output %q: %w", strings.TrimSpace(string(out)), err)
	}
	return count, nil
}

// RemoveAllRules deletes every firewall rule starting with contest_guard_rule_ (FR-07).
func RemoveAllRules() error {
	psCmd := fmt.Sprintf(`Get-NetFirewallRule -DisplayName '%s*' -ErrorAction SilentlyContinue | Remove-NetFirewallRule`, rulePrefix)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psCmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to remove contest-guard firewall rules: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
