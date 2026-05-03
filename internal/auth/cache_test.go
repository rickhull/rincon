package auth

import (
  "fmt"
  "os"
  "path/filepath"
  "testing"
  "time"
)

func TestReadCachedTokenValid(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_TOKEN_FILE", filepath.Join(dir, "token"))
  cachePath := TokenCachePath()

  futureExp := time.Now().Unix() + 3600
  os.WriteFile(cachePath, []byte("gh_test_token\n"+fmt.Sprintf("%d\n", futureExp)), 0600)

  token, err := ReadCachedToken()
  if err != nil {
    t.Fatal(err)
  }
  if token != "gh_test_token" {
    t.Errorf("token = %q, want gh_test_token", token)
  }
}

func TestReadCachedTokenExpired(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_TOKEN_FILE", filepath.Join(dir, "token"))
  cachePath := TokenCachePath()

  pastExp := time.Now().Unix() - 100
  os.WriteFile(cachePath, []byte("gh_old_token\n"+fmt.Sprintf("%d\n", pastExp)), 0600)

  _, err := ReadCachedToken()
  if err == nil {
    t.Fatal("expected error for expired token")
  }
}

func TestReadCachedTokenMalformed(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_TOKEN_FILE", filepath.Join(dir, "token"))
  cachePath := TokenCachePath()

  os.WriteFile(cachePath, []byte("token-only\n"), 0600)

  _, err := ReadCachedToken()
  if err == nil {
    t.Fatal("expected error for malformed token cache")
  }
}

func TestReadCachedTokenExpiringSoon(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_TOKEN_FILE", filepath.Join(dir, "token"))
  cachePath := TokenCachePath()

  soonExp := time.Now().Unix() + 30
  os.WriteFile(cachePath, []byte("gh_soon_token\n"+fmt.Sprintf("%d\n", soonExp)), 0600)

  _, err := ReadCachedToken()
  if err == nil {
    t.Fatal("expected error for soon-expiring token")
  }
}

func TestReadCachedTokenMissing(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_TOKEN_FILE", filepath.Join(dir, "nonexistent"))

  _, err := ReadCachedToken()
  if err == nil {
    t.Fatal("expected error for missing file")
  }
}

func TestWriteCachedToken(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_TOKEN_FILE", filepath.Join(dir, "token"))

  err := WriteCachedToken("gh_new_token", time.Now().Unix()+3600)
  if err != nil {
    t.Fatal(err)
  }

  data, err := os.ReadFile(TokenCachePath())
  if err != nil {
    t.Fatal(err)
  }
  if !contains(string(data), "gh_new_token") {
    t.Errorf("cache file should contain token, got: %s", data)
  }

  fi, _ := os.Stat(TokenCachePath())
  if fi.Mode().Perm()&0077 != 0 {
    t.Errorf("cache file should be 0600, got %o", fi.Mode().Perm())
  }
}

func contains(s, sub string) bool {
  return len(s) >= len(sub) && (s == sub || len(sub) == 0 || containsHelper(s, sub))
}

func containsHelper(s, sub string) bool {
  for i := 0; i <= len(s)-len(sub); i++ {
    if s[i:i+len(sub)] == sub {
      return true
    }
  }
  return false
}
