package intercept

import (
	"fmt"
	"os"
	"path/filepath"
)

// InstallShims creates wrapper scripts in binDir for intercepted tools.
func InstallShims(binDir string) error {
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return fmt.Errorf("creating shim directory: %w", err)
	}

	palisadeBin, err := os.Executable()
	if err != nil {
		palisadeBin = "palisade"
	}

	for _, tool := range []string{"terraform", "tofu", "kubectl"} {
		script := GenerateShimScript(tool, palisadeBin)
		shimPath := filepath.Join(binDir, tool)
		if err := os.WriteFile(shimPath, []byte(script), 0o755); err != nil {
			return fmt.Errorf("writing %s shim: %w", tool, err)
		}
	}

	return nil
}

// UninstallShims removes wrapper scripts from binDir.
func UninstallShims(binDir string) error {
	for _, tool := range []string{"terraform", "tofu", "kubectl"} {
		shimPath := filepath.Join(binDir, tool)
		if err := os.Remove(shimPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("removing %s shim: %w", tool, err)
		}
	}
	return nil
}

// GenerateShimScript generates a shell wrapper script for the given tool.
func GenerateShimScript(tool string, palisadeBin string) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
# Palisade shim for %[1]s — routes dangerous commands through palisade
set -euo pipefail

PALISADE_BIN=%[2]q

# Find the real %[1]s binary (skip this shim)
find_real_binary() {
  local self
  self="$(cd "$(dirname "$0")" && pwd)/$(basename "$0")"
  IFS=: read -ra dirs <<< "$PATH"
  for dir in "${dirs[@]}"; do
    local candidate="$dir/%[1]s"
    if [[ -x "$candidate" && "$(cd "$(dirname "$candidate")" && pwd)/$(basename "$candidate")" != "$self" ]]; then
      echo "$candidate"
      return
    fi
  done
  echo "%[1]s"
}

REAL_BIN="$(find_real_binary)"

case "${1:-}" in
  apply|destroy|import|delete|replace|patch|scale|drain|cordon|taint)
    exec "$PALISADE_BIN" "$@"
    ;;
  plan)
    exec "$REAL_BIN" "$@"
    ;;
  *)
    exec "$REAL_BIN" "$@"
    ;;
esac
`, tool, palisadeBin)
}
