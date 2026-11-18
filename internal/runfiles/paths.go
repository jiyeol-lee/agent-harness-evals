// Package runfiles locates runner records independently of a trial's private environment.
package runfiles

import (
	"fmt"
	"os"
	"path/filepath"
)

const TempRoot = "/tmp/agentic-coding-tool"

func DataHome() (string, error) {
	if data := os.Getenv("XDG_DATA_HOME"); data != "" {
		if !filepath.IsAbs(data) {
			return "", fmt.Errorf("XDG_DATA_HOME must be absolute")
		}
		return filepath.Clean(data), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local/share"), nil
}

func RunDir(data, id string) string {
	return filepath.Join(data, "agentic-coding-tool", "runs", id)
}

func ValidID(id string) bool {
	return filepath.IsLocal(id) && filepath.Base(id) == id && id != "."
}

// A temporary alias can disappear on reboot. Older runs only have the
// temporary directory. Never mix its transcripts with another run's results.
func Records(tmp, id string) (string, error) {
	if !ValidID(id) {
		return "", fmt.Errorf("invalid run ID %q", id)
	}
	data, err := DataHome()
	if err != nil {
		return "", err
	}
	current := filepath.Join(RunDir(data, id), "records")
	legacy := filepath.Join(tmp, "evals-"+id)
	info, err := os.Stat(current)
	if os.IsNotExist(err) {
		return legacy, nil
	}
	if err != nil {
		return "", err
	}
	other, err := os.Stat(legacy)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if err == nil && !os.SameFile(info, other) {
		return "", fmt.Errorf("conflicting records for %s and %s", current, legacy)
	}
	return current, nil
}
