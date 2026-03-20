package intercept

import (
	"strings"
)

// ParsedCommand represents a parsed shell command.
type ParsedCommand struct {
	Tool        string
	Subcommand  string
	Args        []string
	IsDangerous bool
	Flags       map[string]string
}

var dangerousFlags = map[string]bool{
	"--auto-approve":  true,
	"--force":         true,
	"-f":              true,
	"--grace-period=0": true,
}

// kubectlDangerousSubcommands lists kubectl subcommands that modify cluster state.
var kubectlDangerousSubcommands = map[string]bool{
	"apply":   true,
	"delete":  true,
	"replace": true,
	"patch":   true,
	"scale":   true,
	"drain":   true,
	"cordon":  true,
	"taint":   true,
}

// ParseCommand parses a shell command string into a ParsedCommand.
// It handles quoted arguments and pipes (only parses the first command in a pipeline).
func ParseCommand(cmd string) *ParsedCommand {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return &ParsedCommand{Flags: map[string]string{}}
	}

	// Take only the first command in a pipeline
	if idx := findPipeIndex(cmd); idx >= 0 {
		cmd = strings.TrimSpace(cmd[:idx])
	}

	tokens := tokenize(cmd)
	if len(tokens) == 0 {
		return &ParsedCommand{Flags: map[string]string{}}
	}

	pc := &ParsedCommand{
		Tool:  tokens[0],
		Flags: map[string]string{},
	}

	rest := tokens[1:]
	argStart := 0

	// Extract subcommand (first non-flag token)
	for i, t := range rest {
		if !strings.HasPrefix(t, "-") {
			pc.Subcommand = t
			argStart = i + 1
			break
		}
	}

	for i := argStart; i < len(rest); i++ {
		t := rest[i]
		if strings.HasPrefix(t, "-") {
			if eqIdx := strings.Index(t, "="); eqIdx >= 0 {
				pc.Flags[t[:eqIdx]] = t[eqIdx+1:]
			} else {
				pc.Flags[t] = ""
			}
			if dangerousFlags[t] || (strings.Contains(t, "=") && dangerousFlags[t[:strings.Index(t, "=")]]) {
				pc.IsDangerous = true
			}
		} else {
			pc.Args = append(pc.Args, t)
		}
	}

	// Also check flags before the subcommand
	for i := 0; i < argStart-1 && i < len(rest); i++ {
		t := rest[i]
		if strings.HasPrefix(t, "-") {
			if eqIdx := strings.Index(t, "="); eqIdx >= 0 {
				pc.Flags[t[:eqIdx]] = t[eqIdx+1:]
			} else {
				pc.Flags[t] = ""
			}
			if dangerousFlags[t] {
				pc.IsDangerous = true
			}
		}
	}

	if pc.Args == nil {
		pc.Args = []string{}
	}

	return pc
}

// findPipeIndex returns the index of the first unquoted pipe character, or -1.
func findPipeIndex(s string) int {
	inSingle := false
	inDouble := false
	for i, ch := range s {
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '|':
			if !inSingle && !inDouble {
				return i
			}
		}
	}
	return -1
}

// tokenize splits a command string into tokens, respecting quoted strings.
func tokenize(s string) []string {
	var tokens []string
	var current strings.Builder
	inSingle := false
	inDouble := false

	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '\'' && !inDouble:
			inSingle = !inSingle
		case ch == '"' && !inSingle:
			inDouble = !inDouble
		case ch == ' ' && !inSingle && !inDouble:
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}
