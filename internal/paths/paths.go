package paths

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
)

const appName = "rincon"

func userHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

func xdgOrFallback(envKey string, fallback string) string {
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	home := userHome()
	if home == "" {
		return fallback
	}
	return filepath.Join(home, fallback)
}

// ConfigDir returns $XDG_CONFIG_HOME/rincon (or ~/.config/rincon).
func ConfigDir() string {
	return filepath.Join(xdgOrFallback("XDG_CONFIG_HOME", ".config"), appName)
}

// DataDir returns $XDG_DATA_HOME/rincon (or ~/.local/share/rincon).
func DataDir() string {
	return filepath.Join(xdgOrFallback("XDG_DATA_HOME", ".local/share"), appName)
}

// CacheDir returns $XDG_CACHE_HOME/rincon (or ~/.cache/rincon).
func CacheDir() string {
	return filepath.Join(xdgOrFallback("XDG_CACHE_HOME", ".cache"), appName)
}

func projectKey(root string) string {
	if root == "" {
		cwd, err := os.Getwd()
		if err == nil {
			root = cwd
		}
	}
	abs := root
	if a, err := filepath.Abs(root); err == nil {
		abs = a
	}
	sum := sha1.Sum([]byte(abs))
	return hex.EncodeToString(sum[:8])
}

// ProjectDataDir returns a stable per-project data directory under XDG data.
func ProjectDataDir(root string) string {
	return filepath.Join(DataDir(), "projects", projectKey(root))
}

// ProjectOutcomeDir returns the project outcomes directory.
func ProjectOutcomeDir(root string) string {
	return filepath.Join(ProjectDataDir(root), "outcomes")
}

// EnsureDir creates dir (and parents) if missing.
func EnsureDir(dir string, mode os.FileMode) error {
	return os.MkdirAll(dir, mode)
}

// EnsureParent creates the parent directory for path if missing.
func EnsureParent(path string, mode os.FileMode) error {
	return EnsureDir(filepath.Dir(path), mode)
}
