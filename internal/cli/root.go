package cli

import (
	"github.com/spf13/cobra"
)

// Version can be overridden at build time via:
// go build -ldflags="-s -w -X github.com/pchaher03/contest-guard/internal/cli.Version=v0.1.0"
var Version = "v0.1.0"

var rootCmd = &cobra.Command{
	Use:     "contest-guard",
	Version: Version,
	Short:   "Lock down Windows lab machines for competitive programming contests",
	Long: `contest-guard configures Windows Defender Firewall, local DNS rules, and
Windows Task Scheduler to isolate lab computers during competitive programming
contests and automatically restore internet access on schedule.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.SetVersionTemplate("contest-guard {{.Version}}\n")
	rootCmd.AddCommand(lockCmd)
	rootCmd.AddCommand(unlockCmd)
	rootCmd.AddCommand(statusCmd)
}
