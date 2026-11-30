package cli

import (
	"fmt"
	"time"

	"github.com/pchaher03/contest-guard/internal/dns"
	"github.com/pchaher03/contest-guard/internal/firewall"
	"github.com/pchaher03/contest-guard/internal/scheduler"
	"github.com/pchaher03/contest-guard/internal/state"
	"github.com/spf13/cobra"
)

var unlockIfExpired bool

var unlockCmd = &cobra.Command{
	Use:   "unlock",
	Short: "Immediately remove all contest-guard restrictions and restore internet access",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return requireAdmin()
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		st, err := state.Load()
		if err != nil {
			return err
		}

		if unlockIfExpired {
			if st == nil || !st.Active {
				return nil
			}
			if time.Now().Before(st.UnlockAt) {
				return nil
			}
		}

		restoreOutboundBlock := false
		if st != nil {
			restoreOutboundBlock = st.OriginalOutboundBlock
		}

		if err := firewall.RestoreDefault(restoreOutboundBlock); err != nil {
			return err
		}
		if err := dns.RestoreHosts(); err != nil {
			return err
		}
		if err := dns.FlushDNS(); err != nil {
			return err
		}
		if err := state.Remove(); err != nil {
			return err
		}
		if err := scheduler.DeleteAutoUnlock(); err != nil {
			return err
		}

		fmt.Println("Contest lock REMOVED. Firewall rules, hosts file, DNS cache, and scheduled task restored.")
		return nil
	},
}

func init() {
	unlockCmd.Flags().BoolVar(&unlockIfExpired, "if-expired", false, "Only unlock if the scheduled unlock timestamp has already passed")
}
