package audit

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/palisade-dev/palisade/pkg/models"
)

// Logger writes hash-chained audit entries to a JSONL file.
type Logger struct {
	path     string
	lastHash string
	counter  int
	mu       sync.Mutex
}

// NewLogger opens or creates an audit log file and initializes state from existing entries.
func NewLogger(path string) (*Logger, error) {
	l := &Logger{path: path}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		var entry models.AuditEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		l.lastHash = entry.EntryHash
		l.counter++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan audit log: %w", err)
	}

	return l, nil
}

// Log appends an audit entry to the log with hash chaining.
func (l *Logger) Log(entry *models.AuditEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.counter++
	entry.EntryID = fmt.Sprintf("aud_%06d", l.counter)
	entry.Timestamp = time.Now().UTC()
	entry.PrevHash = l.lastHash
	entry.ComputeHash()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal audit entry: %w", err)
	}

	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open audit log for append: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write audit entry: %w", err)
	}

	l.lastHash = entry.EntryHash
	return nil
}

// Read returns audit entries filtered by time and event types.
func (l *Logger) Read(since time.Time, eventTypes []string) ([]models.AuditEntry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.Open(l.path)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()

	typeSet := make(map[string]bool, len(eventTypes))
	for _, t := range eventTypes {
		typeSet[t] = true
	}

	var entries []models.AuditEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		var entry models.AuditEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}
		if entry.Timestamp.Before(since) {
			continue
		}
		if len(typeSet) > 0 && !typeSet[string(entry.EventType)] {
			continue
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan audit log: %w", err)
	}

	return entries, nil
}

// Verify reads the entire log and checks hash chain integrity.
func (l *Logger) Verify() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.Open(l.path)
	if err != nil {
		return fmt.Errorf("open audit log: %w", err)
	}
	defer f.Close()

	var prevHash string
	lineNum := 0

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		lineNum++
		var entry models.AuditEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return fmt.Errorf("line %d: invalid JSON: %w", lineNum, err)
		}

		if entry.PrevHash != prevHash {
			return fmt.Errorf("line %d: prev_hash mismatch: expected %q, got %q", lineNum, prevHash, entry.PrevHash)
		}

		savedHash := entry.EntryHash
		entry.ComputeHash()
		if entry.EntryHash != savedHash {
			return fmt.Errorf("line %d: entry_hash mismatch: expected %q, got %q", lineNum, entry.EntryHash, savedHash)
		}

		prevHash = entry.EntryHash
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan audit log: %w", err)
	}

	return nil
}
