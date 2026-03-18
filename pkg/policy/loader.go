package policy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadPolicies loads all .rego files from the given directory,
// skipping _test.rego files and subdirectories.
func LoadPolicies(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	policies := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".rego") {
			continue
		}
		if strings.HasSuffix(name, "_test.rego") {
			continue
		}

		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("reading policy %s: %w", name, err)
		}
		policies[name] = string(content)
	}

	return policies, nil
}
