package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pchaher03/contest-guard/internal/state"
)

type Profile struct {
	Mode         string   `json:"mode"`
	AllowDomains []string `json:"allow_domains,omitempty"`
	BlockDomains []string `json:"block_domains,omitempty"`
}

type ProfilesFile struct {
	Profiles map[string]Profile `json:"profiles"`
}

// LoadProfile locates profiles.json and returns the named preset configuration (FR-04).
func LoadProfile(profileName string, customPath string) (*Profile, string, error) {
	path, err := findProfilesFile(customPath)
	if err != nil {
		return nil, "", err
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read %s: %w", path, err)
	}

	var parsed ProfilesFile
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, "", fmt.Errorf("invalid JSON in %s: %w", path, err)
	}

	prof, ok := parsed.Profiles[profileName]
	if !ok {
		available := make([]string, 0, len(parsed.Profiles))
		for k := range parsed.Profiles {
			available = append(available, k)
		}
		return nil, "", fmt.Errorf("profile %q not found in %s (available: %s)",
			profileName, path, strings.Join(available, ", "))
	}

	prof.Mode = strings.ToLower(strings.TrimSpace(prof.Mode))
	if prof.Mode != "strict" && prof.Mode != "blocklist" {
		return nil, "", fmt.Errorf("profile %q has invalid mode %q: must be 'strict' or 'blocklist'", profileName, prof.Mode)
	}
	if prof.Mode == "strict" && len(prof.AllowDomains) == 0 {
		return nil, "", fmt.Errorf("strict profile %q must specify at least one domain in allow_domains", profileName)
	}
	if prof.Mode == "blocklist" && len(prof.BlockDomains) == 0 {
		return nil, "", fmt.Errorf("blocklist profile %q must specify at least one domain in block_domains", profileName)
	}

	return &prof, path, nil
}

func findProfilesFile(customPath string) (string, error) {
	if strings.TrimSpace(customPath) != "" {
		if _, err := os.Stat(customPath); err != nil {
			return "", fmt.Errorf("config file %q not found: %w", customPath, err)
		}
		return customPath, nil
	}

	var candidates []string
	if exePath, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), "profiles.json"))
	}
	candidates = append(candidates, "profiles.json")
	candidates = append(candidates, filepath.Join(state.DataDir(), "profiles.json"))

	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("profiles.json not found (searched executable directory, current directory, and %s)", state.DataDir())
}
