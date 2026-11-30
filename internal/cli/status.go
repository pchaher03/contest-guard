package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/pchaher03/contest-guard/internal/firewall"
	"github.com/pchaher03/contest-guard/internal/state"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current lock status, active rules, and scheduled unlock time",
	RunE: func(cmd *cobra.Command, args []string) error {
		st, err := state.Load()
		if err != nil {
			return err
		}

		ruleCount, ruleErr := firewall.CountActiveRules()

		if st == nil || !st.Active {
			fmt.Println("Status: UNLOCKED (no active contest lock found)")
			if ruleErr == nil && ruleCount > 0 {
				fmt.Printf("  Warning:     %d orphaned contest_guard_rule_* firewall rules detected (run 'contest-guard unlock' to clean up)\n", ruleCount)
			}
			return nil
		}

		remaining := time.Until(st.UnlockAt).Round(time.Second)
		fmt.Printf("Status: LOCKED\n")
		fmt.Printf("  Mode:        %s\n", st.Mode)
		if st.Profile != "" {
			fmt.Printf("  Profile:     %s\n", st.Profile)
		}
		fmt.Printf("  Locked at:   %s\n", st.LockedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("  Unlock at:   %s (%s remaining)\n", st.UnlockAt.Format("2006-01-02 15:04:05"), remaining)
		if ruleErr == nil {
			fmt.Printf("  Active rules:%d (contest_guard_rule_*)\n", ruleCount)
		}
		if len(st.AllowDomains) > 0 {
			fmt.Printf("  Allowed:     %s\n", strings.Join(st.AllowDomains, ", "))
		}
		if len(st.BlockDomains) > 0 {
			fmt.Printf("  Blocked:     %s\n", strings.Join(st.BlockDomains, ", "))
		}
		return nil
	},
}
