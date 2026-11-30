package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	StateFileName  = "state.json"
	BackupFileName = "hosts.bak"
)

// LockState stores active contest metadata in %ProgramData%\contest-guard\state.json.
type LockState struct {
	Active                bool      `json:"active"`
	Mode                  string    `json:"mode"`
	Profile               string    `json:"profile,omitempty"`
	AllowDomains          []string  `json:"allow_domains,omitempty"`
	BlockDomains          []string  `json:"block_domains,omitempty"`
	LockedAt              time.Time `json:"locked_at"`
	UnlockAt              time.Time `json:"unlock_at"`
	OriginalOutboundBlock bool      `json:"original_outbound_block"`
}

// DataDir returns %ProgramData%\contest-guard (defaulting to C:\ProgramData\contest-guard).
func DataDir() string {
	progData := os.Getenv("ProgramData")
	if progData == "" {
		progData = `C:\ProgramData`
	}
	return filepath.Join(progData, "contest-guard")
}

func StatePath() string {
	return filepath.Join(DataDir(), StateFileName)
}

func HostsBackupPath() string {
	return filepath.Join(DataDir(), BackupFileName)
}

func EnsureDataDir() error {
	return os.MkdirAll(DataDir(), 0755)
}

// Load reads the current state.json. Returns (nil, nil) if no lock state file exists.
func Load() (*LockState, error) {
	data, err := os.ReadFile(StatePath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var st LockState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("corrupted state file %s: %w", StatePath(), err)
	}
	return &st, nil
}

// Save atomically writes state.json via a temporary file rename.
func Save(st *LockState) error {
	if err := EnsureDataDir(); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize state: %w", err)
	}

	tmpPath := StatePath() + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write temporary state file: %w", err)
	}
	if err := os.Rename(tmpPath, StatePath()); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to finalize state file: %w", err)
	}
	return nil
}

// Remove deletes state.json during unlock.
func Remove() error {
	err := os.Remove(StatePath())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to remove state file: %w", err)
	}
	return nil
}
