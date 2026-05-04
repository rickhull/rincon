package auth

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/rickhull/rincon/internal/paths"
)

// TokenCachePath returns the path to the token cache file.
func TokenCachePath() string {
	if p := os.Getenv("RINCON_TOKEN_FILE"); p != "" {
		return p
	}
	return filepath.Join(paths.ConfigDir(), "token")
}

// ReadCachedToken reads a cached token if present and not expiring within 60s.
// Returns the token string or an error.
func ReadCachedToken() (string, error) {
	f := TokenCachePath()
	data, err := os.ReadFile(f)
	if err != nil {
		return "", err
	}
	lines := strings.SplitN(strings.TrimRight(string(data), "\n"), "\n", 2)
	if len(lines) < 2 {
		return "", fmt.Errorf("cache file malformed")
	}
	token := lines[0]
	expStr := strings.TrimSpace(lines[1])

	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil {
		return "", fmt.Errorf("cache expiry not a number: %s", expStr)
	}
	now := time.Now().Unix()
	if exp <= now+60 {
		return "", fmt.Errorf("token expired or expiring within 60s")
	}
	if token == "" {
		return "", fmt.Errorf("cached token is empty")
	}
	return token, nil
}

// WriteCachedToken atomically writes a token and its expiry epoch to the cache file.
func WriteCachedToken(token string, expEpoch int64) error {
	f := TokenCachePath()
	if err := paths.EnsureParent(f, 0o700); err != nil {
		return err
	}

	tmp := f + ".tmp"
	oldUmask := syscall.Umask(0077)
	err := os.WriteFile(tmp, []byte(fmt.Sprintf("%s\n%d\n", token, expEpoch)), 0600)
	syscall.Umask(oldUmask)
	if err != nil {
		return err
	}
	return os.Rename(tmp, f)
}
