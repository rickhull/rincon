package auth

import (
  "crypto/rand"
  "crypto/rsa"
  "crypto/x509"
  "encoding/base64"
  "encoding/json"
  "encoding/pem"
  "fmt"
  "os"
  "path/filepath"
  "strings"
  "testing"
  "time"
)

func generateTestRSAKey(t *testing.T) *rsa.PrivateKey {
  t.Helper()
  key, err := rsa.GenerateKey(rand.Reader, 2048)
  if err != nil {
    t.Fatalf("generate RSA key: %v", err)
  }
  return key
}

func writeTestPEM(t *testing.T, key *rsa.PrivateKey) string {
  t.Helper()
  dir := t.TempDir()
  path := filepath.Join(dir, "test.pem")
  data := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
  os.WriteFile(path, data, 0600)
  return path
}

func TestBuildAppJWT(t *testing.T) {
  key := generateTestRSAKey(t)
  pemPath := writeTestPEM(t, key)

  jwt, err := BuildAppJWT("test-client-id", pemPath)
  if err != nil {
    t.Fatal(err)
  }

  parts := strings.Split(jwt, ".")
  if len(parts) != 3 {
    t.Fatalf("JWT should have 3 parts, got %d", len(parts))
  }

  // Decode header
  header, err := base64.RawURLEncoding.DecodeString(parts[0])
  if err != nil {
    t.Fatal(err)
  }
  var hdr map[string]any
  json.Unmarshal(header, &hdr)
  if hdr["alg"] != "RS256" {
    t.Errorf("alg = %v, want RS256", hdr["alg"])
  }

  // Decode payload
  payload, err := base64.RawURLEncoding.DecodeString(parts[1])
  if err != nil {
    t.Fatal(err)
  }
  var pay map[string]any
  json.Unmarshal(payload, &pay)
  if pay["iss"] != "test-client-id" {
    t.Errorf("iss = %v, want test-client-id", pay["iss"])
  }
}

func TestBuildAppJWTMissingPEM(t *testing.T) {
  _, err := BuildAppJWT("test-client-id", "/nonexistent/path.pem")
  if err == nil {
    t.Fatal("expected error for missing PEM file")
  }
}

func TestMintTokenCachedHit(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_TOKEN_FILE", filepath.Join(dir, "token"))

  futureExp := time.Now().Unix() + 3600
  os.WriteFile(filepath.Join(dir, "token"), []byte(fmt.Sprintf("cached_token\n%d\n", futureExp)), 0600)

  token, err := MintToken("")
  if err != nil {
    t.Fatal(err)
  }
  if token != "cached_token" {
    t.Errorf("token = %q, want cached_token", token)
  }
}

func TestLoadAppEnvMissing(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_ENV_FILE", filepath.Join(dir, "nonexistent"))
  _, err := loadAppEnv()
  if err == nil {
    t.Fatal("expected error for missing env file")
  }
}

func TestApiBase(t *testing.T) {
  if base := apiBase(""); base != "https://api.github.com" {
    t.Errorf("apiBase('') = %q", base)
  }
  if base := apiBase("github.com"); base != "https://api.github.com" {
    t.Errorf("apiBase('github.com') = %q", base)
  }
  if base := apiBase("ghes.example.com"); base != "https://ghes.example.com/api/v3" {
    t.Errorf("apiBase('ghes.example.com') = %q", base)
  }
}

func TestResolvePEMPath(t *testing.T) {
  t.Setenv("HOME", "/tmp/test-home")
  t.Setenv("XDG_CONFIG_HOME", "/tmp/test-config")

  if got := resolvePEMPath(map[string]string{"RINCON_GH_APP_PEM_FILE": "/tmp/custom.pem"}); got != "/tmp/custom.pem" {
    t.Fatalf("resolvePEMPath override = %q, want /tmp/custom.pem", got)
  }

  if got := resolvePEMPath(map[string]string{}); got != "/tmp/test-config/rincon/rincon.pem" {
    t.Fatalf("resolvePEMPath default = %q", got)
  }
}
