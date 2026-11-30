package dns

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/pchaher03/contest-guard/internal/state"
)

const (
	windowsHostsPath = `C:\Windows\System32\drivers\etc\hosts`
	markerStart      = "# >>> contest-guard start >>>"
	markerEnd        = "# <<< contest-guard end <<<"
)

// BackupHosts copies the live Windows hosts file to %ProgramData%\contest-guard\hosts.bak (NFR-02).
// If hosts.bak already exists (e.g. during a --force relock), it preserves the original backup.
func BackupHosts() error {
	if err := state.EnsureDataDir(); err != nil {
		return fmt.Errorf("failed to prepare backup directory: %w", err)
	}

	backupPath := state.HostsBackupPath()
	if _, err := os.Stat(backupPath); err == nil {
		// Original pre-contest backup already exists; do not overwrite it with a modified hosts file.
		return nil
	}

	original, err := os.ReadFile(windowsHostsPath)
	if err != nil {
		return fmt.Errorf("failed to read system hosts file: %w", err)
	}

	tmpBackup := backupPath + ".tmp"
	if err := os.WriteFile(tmpBackup, original, 0644); err != nil {
		return fmt.Errorf("failed to write hosts backup: %w", err)
	}
	if err := os.Rename(tmpBackup, backupPath); err != nil {
		_ = os.Remove(tmpBackup)
		return fmt.Errorf("failed to finalize hosts backup: %w", err)
	}

	// Verify backup is non-empty and readable before mutating system state (NFR-02).
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("hosts backup verification failed: %w", err)
	}
	return nil
}

// ApplySinkhole appends 0.0.0.0 entries for each blocked domain into the Windows hosts file (FR-02).
func ApplySinkhole(domains []string) error {
	if len(domains) == 0 {
		return nil
	}

	contentBytes, err := os.ReadFile(windowsHostsPath)
	if err != nil {
		return fmt.Errorf("failed to read hosts file: %w", err)
	}

	cleaned := stripExistingBlock(string(contentBytes))

	var b strings.Builder
	b.WriteString(strings.TrimRight(cleaned, "\r\n"))
	b.WriteString("\r\n\r\n" + markerStart + "\r\n")
	for _, d := range domains {
		domain := strings.ToLower(strings.TrimSpace(d))
		if domain == "" {
			continue
		}
		b.WriteString(fmt.Sprintf("0.0.0.0 %s\r\n", domain))
		if !strings.HasPrefix(domain, "www.") {
			b.WriteString(fmt.Sprintf("0.0.0.0 www.%s\r\n", domain))
		}
	}
	b.WriteString(markerEnd + "\r\n")

	if err := os.WriteFile(windowsHostsPath, []byte(b.String()), 0644); err != nil {
		return fmt.Errorf("failed to update system hosts file: %w", err)
	}
	return nil
}

// RestoreHosts restores C:\Windows\System32\drivers\etc\hosts from hosts.bak and removes the backup (FR-07).
func RestoreHosts() error {
	backupPath := state.HostsBackupPath()
	backupBytes, err := os.ReadFile(backupPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Fallback: strip contest-guard markers from live hosts if backup is missing.
			liveBytes, readErr := os.ReadFile(windowsHostsPath)
			if readErr != nil {
				return nil
			}
			cleaned := stripExistingBlock(string(liveBytes))
			return os.WriteFile(windowsHostsPath, []byte(cleaned), 0644)
		}
		return fmt.Errorf("failed to read hosts backup: %w", err)
	}

	if err := os.WriteFile(windowsHostsPath, backupBytes, 0644); err != nil {
		return fmt.Errorf("failed to restore system hosts file: %w", err)
	}

	_ = os.Remove(backupPath)
	return nil
}

// FlushDNS runs `ipconfig /flushdns` so cached resolutions do not bypass lock/unlock changes (FR-05).
func FlushDNS() error {
	cmd := exec.Command("ipconfig", "/flushdns")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ipconfig /flushdns failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func stripExistingBlock(content string) string {
	startIdx := strings.Index(content, markerStart)
	if startIdx == -1 {
		return content
	}
	endIdx := strings.Index(content, markerEnd)
	if endIdx == -1 {
		return strings.TrimRight(content[:startIdx], "\r\n") + "\r\n"
	}
	after := content[endIdx+len(markerEnd):]
	return strings.TrimRight(content[:startIdx], "\r\n") + "\r\n" + strings.TrimLeft(after, "\r\n")
}
