package scheduler

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const TaskName = "contest-guard-auto-unlock"

// ScheduleAutoUnlock registers a one-time Windows Scheduled Task running as SYSTEM
// to invoke `<exePath> unlock` at the exact target timestamp (FR-06, NFR-04).
func ScheduleAutoUnlock(unlockAt time.Time) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to resolve executable path for scheduler: %w", err)
	}
	absExe, err := filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute executable path: %w", err)
	}

	// Ensure any stale task with the same name is removed before creating a new one.
	_ = DeleteAutoUnlock()

	// Using PowerShell New-ScheduledTaskTrigger avoids locale-specific MM/DD/YYYY vs DD/MM/YYYY date-format errors on international Windows installs (e.g., es-MX).
	isoTime := unlockAt.Format("2006-01-02T15:04:05")
	psScript := fmt.Sprintf(`
$ErrorActionPreference = 'Stop'
$action = New-ScheduledTaskAction -Execute '%s' -Argument 'unlock'
$timeTrigger = New-ScheduledTaskTrigger -Once -At ([DateTime]::Parse('%s'))
$bootTrigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId 'SYSTEM' -LogonType ServiceAccount -RunLevel Highest
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable
Register-ScheduledTask -TaskName '%s' -Action $action -Trigger @($timeTrigger, $bootTrigger) -Principal $principal -Settings $settings -Force | Out-Null
`, escapePS(absExe), isoTime, TaskName)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to register scheduled unlock task: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// DeleteAutoUnlock removes the contest-guard-auto-unlock scheduled task if it exists (FR-07).
func DeleteAutoUnlock() error {
	psScript := fmt.Sprintf(`Unregister-ScheduledTask -TaskName '%s' -Confirm:$false -ErrorAction SilentlyContinue`, TaskName)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to delete scheduled unlock task: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func escapePS(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
