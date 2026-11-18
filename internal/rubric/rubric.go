// Package rubric ties a recorded trial to the scenario the agent was given
// and the obligations that were in force before the run.
package rubric

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Fingerprint(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, entry := range entries {
		name := entry.Name()
		if name != "scenario.json" && name != "checks.md" && name != "setup.sh" && !(strings.HasPrefix(name, "prompt") && strings.HasSuffix(name, ".md")) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%q %x\n", name, sha256.Sum256(data))
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
