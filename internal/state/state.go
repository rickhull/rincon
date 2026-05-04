// Package state stores per-repository Rincon runtime state.
package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/paths"
)

const (
	DirName  = "state"
	FileName = "state.json"
	LockName = "run.lock"
)

type State struct {
	LastTick  TickRecord        `json:"last_tick"`
	Processed map[string]string `json:"processed,omitempty"`
	LastRun   map[string]string `json:"last_run,omitempty"`
}

type TickRecord struct {
	CheckedAt  string `json:"checked_at"`
	Status     string `json:"status"`
	Source     string `json:"source,omitempty"`
	Capability string `json:"capability,omitempty"`
	Artifact   string `json:"artifact,omitempty"`
	ID         string `json:"id,omitempty"`
	URL        string `json:"url,omitempty"`
	Title      string `json:"title,omitempty"`
	Error      string `json:"error,omitempty"`
}

// Load reads state.json under the project data root. Returns a zero State
// (not an error) when the file does not exist.
func Load(root string) (*State, error) {
	dir, err := ensureDir(root)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		if os.IsNotExist(err) {
			return &State{}, nil
		}
		return nil, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Save writes state atomically to state.json under the project data root.
func Save(root string, s *State) error {
	dir, err := ensureDir(root)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, FileName+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, filepath.Join(dir, FileName))
}

// Record writes a tick record to state.json, preserving Processed and LastRun.
func Record(root string, rec TickRecord) error {
	s, err := Load(root)
	if err != nil {
		return err
	}
	if rec.CheckedAt == "" {
		rec.CheckedAt = time.Now().UTC().Format(time.RFC3339)
	}
	s.LastTick = rec
	return Save(root, s)
}

// MarkProcessed records that source:id has been processed.
func MarkProcessed(root, source, id string) error {
	s, err := Load(root)
	if err != nil {
		return err
	}
	if s.Processed == nil {
		s.Processed = make(map[string]string)
	}
	s.Processed[ProcessedKey(source, id)] = time.Now().UTC().Format(time.RFC3339)
	return Save(root, s)
}

// MarkRun records that a capability was last run now.
func MarkRun(root, capability string) error {
	s, err := Load(root)
	if err != nil {
		return err
	}
	if s.LastRun == nil {
		s.LastRun = make(map[string]string)
	}
	s.LastRun[capability] = time.Now().UTC().Format(time.RFC3339)
	return Save(root, s)
}

// ResetCapability removes the last-run timestamp for a capability so it will
// be considered due on the next tick.
func ResetCapability(root, capability string) error {
	s, err := Load(root)
	if err != nil {
		return err
	}
	delete(s.LastRun, capability)
	return Save(root, s)
}

// ResetAll clears all processed and last-run state.
func ResetAll(root string) error {
	s, err := Load(root)
	if err != nil {
		return err
	}
	s.Processed = nil
	s.LastRun = nil
	return Save(root, s)
}

// IsProcessed reports whether source:id has been recorded as processed.
func (s *State) IsProcessed(source, id string) bool {
	if s.Processed == nil {
		return false
	}
	_, ok := s.Processed[ProcessedKey(source, id)]
	return ok
}

// IsFileProcessed reports whether a file should be skipped. Returns true when
// the file has a processed entry newer than reprocessAfter. Returns false
// when no entry exists, reprocessAfter is empty/zero, or the duration has
// elapsed.
func (s *State) IsFileProcessed(path, reprocessAfter string) bool {
	if s.Processed == nil {
		return false
	}
	key := "file:" + path
	ts, ok := s.Processed[key]
	if !ok {
		return false
	}
	if reprocessAfter == "" || reprocessAfter == "0" {
		return false
	}
	d, err := time.ParseDuration(reprocessAfter)
	if err != nil {
		return false
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return false
	}
	return time.Since(t) < d
}

// IsCapabilityDue reports whether a capability should run given its interval.
// Returns true when no last-run entry exists (never run), when interval is
// empty or "0" (always due), or when the interval has elapsed since last run.
func (s *State) IsCapabilityDue(capability, interval string) bool {
	if interval == "" || interval == "0" {
		return true
	}
	d, err := time.ParseDuration(interval)
	if err != nil {
		return true
	}
	if s.LastRun == nil {
		return true
	}
	ts, ok := s.LastRun[capability]
	if !ok {
		return true
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return true
	}
	return time.Since(t) >= d
}

// ProcessedKey returns the canonical map key for a processed work item.
func ProcessedKey(source, id string) string {
	return source + ":" + id
}

func TryLock(root string) (func(), error) {
	dir, err := ensureDir(root)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, LockName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if os.IsExist(err) {
		return nil, cli.FatalUnavailable.With("rincon run lock exists: " + path)
	}
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(f, "pid=%d\ncreated_at=%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return nil, err
	}
	return func() { _ = os.Remove(path) }, nil
}

func ensureDir(root string) (string, error) {
	if root == "" {
		var err error
		root, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	dir := filepath.Join(paths.ProjectDataDir(root), DirName)
	if err := paths.EnsureDir(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}
