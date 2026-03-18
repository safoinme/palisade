package execute

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"syscall"
)

// dangerousFlags are flags that must be stripped from terraform commands
// to prevent bypassing Palisade's approval workflow.
var dangerousFlags = map[string]bool{
	"--auto-approve": true,
	"-auto-approve":  true,
	"--force":        true,
}

// stripDangerousFlags removes flags that could bypass safety controls.
func stripDangerousFlags(args []string) []string {
	filtered := make([]string, 0, len(args))
	for _, arg := range args {
		if !dangerousFlags[arg] {
			filtered = append(filtered, arg)
		}
	}
	return filtered
}

// RunTerraform executes a terraform command, capturing stdout and stderr separately.
// It strips dangerous flags like --auto-approve and --force.
func RunTerraform(bin string, dir string, args ...string) (stdout string, stderr string, exitCode int, err error) {
	args = stripDangerousFlags(args)

	cmd := exec.Command(bin, args...)
	cmd.Dir = dir

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err = cmd.Run()
	stdout = stdoutBuf.String()
	stderr = stderrBuf.String()

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = status.ExitStatus()
			} else {
				exitCode = 1
			}
			// Non-zero exit is not a Go error for our purposes — caller checks exitCode.
			err = nil
		}
		return
	}

	exitCode = 0
	return
}

// ComputeFileHash returns the hex-encoded SHA-256 hash of a file's contents.
func ComputeFileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
