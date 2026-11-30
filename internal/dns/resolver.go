package dns

import (
	"fmt"
	"net"
	"strings"
)

// ResolveDomains resolves a list of domain names (or raw IPs) into unique IPv4/IPv6 strings.
func ResolveDomains(domains []string) ([]string, error) {
	seen := make(map[string]struct{})
	var resolved []string

	for _, raw := range domains {
		target := strings.ToLower(strings.TrimSpace(raw))
		if target == "" {
			continue
		}

		// If the user passed a raw IP or CIDR directly, keep it as-is.
		if ip := net.ParseIP(target); ip != nil {
			if _, ok := seen[target]; !ok {
				seen[target] = struct{}{}
				resolved = append(resolved, target)
			}
			continue
		}

		ips, err := net.LookupIP(target)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve %q: %w", target, err)
		}

		for _, ip := range ips {
			ipStr := ip.String()
			if _, ok := seen[ipStr]; !ok {
				seen[ipStr] = struct{}{}
				resolved = append(resolved, ipStr)
			}
		}
	}

	return resolved, nil
}
