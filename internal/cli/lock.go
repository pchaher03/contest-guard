package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/pchaher03/contest-guard/internal/config"
	"github.com/pchaher03/contest-guard/internal/dns"
	"github.com/pchaher03/contest-guard/internal/firewall"
	"github.com/pchaher03/contest-guard/internal/scheduler"
	"github.com/pchaher03/contest-guard/internal/state"
	"github.com/spf13/cobra"
)

type lockOptions struct {
	mode       string
	allow      string
	block      string
	until      string
	duration   string
	profile    string
	configFile string
	force      bool
}

var lockOpts lockOptions

var lockCmd = &cobra.Command{
	Use:   "lock",
	Short: "Lock down network access until a scheduled time",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return requireAdmin()
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		unlockAt, err := resolveUnlockTime(lockOpts.until, lockOpts.duration, time.Now())
		if err != nil {
			return err
		}

		if lockOpts.profile == "" && lockOpts.mode != "strict" && lockOpts.mode != "blocklist" {
			return fmt.Errorf("invalid --mode %q: must be 'strict' or 'blocklist'", lockOpts.mode)
		}

		// Re-entrancy protection (NFR-03)
		existing, err := state.Load()
		if err != nil {
			return err
		}
		if existing != nil && existing.Active && !lockOpts.force {
			return fmt.Errorf("a contest lock is already active (until %s); run 'contest-guard unlock' first or pass --force",
				existing.UnlockAt.Format("2006-01-02 15:04:05"))
		}

		mode := lockOpts.mode
		allowList := parseDomainCSV(lockOpts.allow)
		blockList := parseDomainCSV(lockOpts.block)

		// Load preset profile if --profile is specified (FR-04)
		if lockOpts.profile != "" {
			prof, _, err := config.LoadProfile(lockOpts.profile, lockOpts.configFile)
			if err != nil {
				return err
			}
			mode = prof.Mode
			allowList = append(prof.AllowDomains, allowList...)
			blockList = append(prof.BlockDomains, blockList...)
		}

		// Validate domain inputs and resolve target IPs BEFORE mutating hosts or firewall rules
		var targetIPs []string
		switch mode {
		case "strict":
			if len(allowList) == 0 {
				return fmt.Errorf("--allow is required in strict mode (e.g. --allow \"codeforces.com,cdn.codeforces.com\")")
			}
			targetIPs, err = dns.ResolveDomains(allowList)
			if err != nil {
				return fmt.Errorf("failed to resolve allowed domains: %w", err)
			}
		case "blocklist":
			if len(blockList) == 0 {
				return fmt.Errorf("--block is required in blocklist mode (e.g. --block \"chatgpt.com,stackoverflow.com\")")
			}
			targetIPs, err = dns.ResolveDomains(blockList)
			if err != nil {
				return fmt.Errorf("failed to resolve blocked domains: %w", err)
			}
		}

		// Atomic hosts backup before any mutation (NFR-02)
		if err := dns.BackupHosts(); err != nil {
			return err
		}

		// Apply mode-specific hosts sinkhole and Windows Firewall rules (FR-01, FR-02)
		switch mode {
		case "strict":
			if err := firewall.ApplyStrict(targetIPs); err != nil {
				_ = dns.RestoreHosts()
				return err
			}
		case "blocklist":
			if err := dns.ApplySinkhole(blockList); err != nil {
				_ = dns.RestoreHosts()
				return err
			}
			if err := firewall.ApplyBlocklist(targetIPs); err != nil {
				_ = dns.RestoreHosts()
				return err
			}
		}

		// Flush DNS resolver cache so cached entries cannot bypass the lock (FR-05)
		if err := dns.FlushDNS(); err != nil {
			_ = firewall.RestoreDefault(false)
			_ = dns.RestoreHosts()
			return err
		}

		// Register Windows Scheduled Tasks for persistent, reboot-safe auto-unlock (FR-06, NFR-04)
		if err := scheduler.ScheduleAutoUnlock(unlockAt); err != nil {
			_ = firewall.RestoreDefault(false)
			_ = dns.RestoreHosts()
			_ = dns.FlushDNS()
			return err
		}

		lockState := &state.LockState{
			Active:                true,
			Mode:                  mode,
			Profile:               lockOpts.profile,
			AllowDomains:          allowList,
			BlockDomains:          blockList,
			LockedAt:              time.Now(),
			UnlockAt:              unlockAt,
			OriginalOutboundBlock: false,
		}
		if err := state.Save(lockState); err != nil {
			return err
		}

		fmt.Printf("Contest lock ACTIVE (%s mode)\n", lockState.Mode)
		if lockState.Profile != "" {
			fmt.Printf("  Profile:          %s\n", lockState.Profile)
		}
		fmt.Printf("  Unlock scheduled: %s (task: %s)\n", lockState.UnlockAt.Format("2006-01-02 15:04:05"), scheduler.TaskName)
		if len(allowList) > 0 {
			fmt.Printf("  Allowed domains:  %s (%d IPs)\n", strings.Join(allowList, ", "), len(targetIPs))
		}
		if len(blockList) > 0 {
			fmt.Printf("  Blocked domains:  %s (%d IPs)\n", strings.Join(blockList, ", "), len(targetIPs))
		}
		return nil
	},
}

func init() {
	lockCmd.Flags().StringVar(&lockOpts.mode, "mode", "strict", "Isolation mode: 'strict' (allowlist) or 'blocklist'")
	lockCmd.Flags().StringVar(&lockOpts.allow, "allow", "", "Comma-separated domains to allow in strict mode")
	lockCmd.Flags().StringVar(&lockOpts.block, "block", "", "Comma-separated domains to block in blocklist mode")
	lockCmd.Flags().StringVar(&lockOpts.until, "until", "", "24-hour clock time to unlock (e.g. 14:00)")
	lockCmd.Flags().StringVar(&lockOpts.duration, "duration", "", "Relative duration to lock (e.g. 3h, 90m)")
	lockCmd.Flags().StringVar(&lockOpts.profile, "profile", "", "Preset profile name from profiles.json")
	lockCmd.Flags().StringVar(&lockOpts.configFile, "config", "", "Path to custom profiles.json file")
	lockCmd.Flags().BoolVar(&lockOpts.force, "force", false, "Overwrite an existing active lock")
}

// resolveUnlockTime parses either --until (HH:MM) or --duration and ensures the target time is in the future (FR-03).
func resolveUnlockTime(untilStr, durationStr string, now time.Time) (time.Time, error) {
	if untilStr == "" && durationStr == "" {
		return time.Time{}, fmt.Errorf("either --until (e.g. 14:00) or --duration (e.g. 3h) must be specified")
	}
	if untilStr != "" && durationStr != "" {
		return time.Time{}, fmt.Errorf("--until and --duration cannot be used together")
	}

	if durationStr != "" {
		d, err := time.ParseDuration(durationStr)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid --duration %q: %w", durationStr, err)
		}
		if d <= 0 {
			return time.Time{}, fmt.Errorf("--duration must be greater than 0")
		}
		return now.Add(d), nil
	}

	parsedClock, err := time.Parse("15:04", untilStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid --until %q: expected 24-hour HH:MM format (e.g. 17:30)", untilStr)
	}

	target := time.Date(
		now.Year(), now.Month(), now.Day(),
		parsedClock.Hour(), parsedClock.Minute(), 0, 0,
		now.Location(),
	)
	if !target.After(now) {
		return time.Time{}, fmt.Errorf("--until %s is not in the future (current time is %s)", untilStr, now.Format("15:04"))
	}
	return target, nil
}

func parseDomainCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
