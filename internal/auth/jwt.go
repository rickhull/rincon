package auth

import (
  "crypto"
  "crypto/rsa"
  "crypto/sha256"
  "crypto/x509"
  "encoding/base64"
  "encoding/json"
  "encoding/pem"
  "fmt"
  "io"
  "net/http"
  "os"
  "strconv"
  "strings"
  "time"

  "github.com/rickhull/rincon/internal/cli"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

func b64url(data []byte) string {
  return base64.RawURLEncoding.EncodeToString(data)
}

// BuildAppJWT constructs an RS256 JWT for GitHub App authentication.
func BuildAppJWT(clientID, pemPath string) (string, error) {
  keyData, err := os.ReadFile(pemPath)
  if err != nil {
    return "", cli.FatalMissing.With(fmt.Sprintf("readable pem file (%s): %v", pemPath, err))
  }

  block, _ := pem.Decode(keyData)
  if block == nil {
    return "", fmt.Errorf("failed to decode PEM block")
  }

  var privKey *rsa.PrivateKey
  privKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
  if err != nil {
    key, err2 := x509.ParsePKCS8PrivateKey(block.Bytes)
    if err2 != nil {
      return "", fmt.Errorf("failed to parse private key: %v (pkcs1: %v)", err2, err)
    }
    var ok bool
    privKey, ok = key.(*rsa.PrivateKey)
    if !ok {
      return "", fmt.Errorf("private key is not RSA")
    }
  }

  now := time.Now().Unix()
  iat := now - 60
  exp := now + 540

  header := b64url([]byte(`{"alg":"RS256","typ":"JWT"}`))
  payload := b64url([]byte(fmt.Sprintf(`{"iat":%d,"exp":%d,"iss":"%s"}`, iat, exp, clientID)))

  signingInput := fmt.Sprintf("%s.%s", header, payload)
  hashed := sha256.Sum256([]byte(signingInput))
  sig, err := rsa.SignPKCS1v15(nil, privKey, crypto.SHA256, hashed[:])
  if err != nil {
    return "", fmt.Errorf("failed to sign JWT: %v", err)
  }

  return fmt.Sprintf("%s.%s.%s", header, payload, b64url(sig)), nil
}

func apiBase(host string) string {
  if host == "" || host == "github.com" {
    return "https://api.github.com"
  }
  return "https://" + host + "/api/v3"
}

// ResolveInstallationID looks up the GitHub App installation ID for a repo.
func ResolveInstallationID(jwt, host, repo string) (string, error) {
  if repo == "" {
    return "", cli.FatalMissing.With("repo=OWNER/REPO (or set RINCON_REPO)")
  }
  base := apiBase(host)
  url := fmt.Sprintf("%s/repos/%s/installation", base, repo)

  req, _ := http.NewRequest("GET", url, nil)
  req.Header.Set("Authorization", "Bearer "+jwt)
  req.Header.Set("Accept", "application/vnd.github+json")

  resp, err := httpClient.Do(req)
  if err != nil {
    return "", fmt.Errorf("HTTP request failed: %v", err)
  }
  defer resp.Body.Close()

  body, _ := io.ReadAll(resp.Body)
  if resp.StatusCode != 200 {
    return "", fmt.Errorf("GitHub API returned %d: %s", resp.StatusCode, string(body))
  }

  var result struct {
    ID int64 `json:"id"`
  }
  if err := json.Unmarshal(body, &result); err != nil {
    return "", fmt.Errorf("JSON parse error: %v", err)
  }

  if result.ID == 0 {
    return "", cli.FatalBadResponse.With(fmt.Sprintf("installation id missing for repo=%s", repo))
  }
  return strconv.FormatInt(result.ID, 10), nil
}

// MintToken obtains an installation access token, using cache when possible.
// repo overrides RINCON_REPO/config when resolving an installation ID.
func MintToken(repo string) (string, error) {
  if os.Getenv("RINCON_TOKEN_REFRESH") != "1" {
    if cached, err := ReadCachedToken(); err == nil {
      return cached, nil
    }
  }

  // Load app environment from config file
  appEnv, err := loadAppEnv()
  if err != nil {
    return "", err
  }

  clientID := appEnv["RINCON_GH_CLIENT_ID"]
  pemPath := resolvePEMPath(appEnv)
  host := appEnv["RINCON_HOST"]
  if host == "" {
    host = "github.com"
  }
  if repo == "" {
    repo = appEnv["RINCON_REPO"]
  }

  if clientID == "" {
    return "", cli.FatalMissing.With("RINCON_GH_CLIENT_ID")
  }

  jwt, err := BuildAppJWT(clientID, pemPath)
  if err != nil {
    return "", err
  }

  installationID := appEnv["RINCON_GH_INSTALLATION_ID"]
  if installationID == "" {
    installationID, err = ResolveInstallationID(jwt, host, repo)
    if err != nil {
      return "", err
    }
  }

  base := apiBase(host)
  url := fmt.Sprintf("%s/app/installations/%s/access_tokens", base, installationID)

  req, _ := http.NewRequest("POST", url, nil)
  req.Header.Set("Authorization", "Bearer "+jwt)
  req.Header.Set("Accept", "application/vnd.github+json")

  resp, err := httpClient.Do(req)
  if err != nil {
    return "", fmt.Errorf("HTTP request failed: %v", err)
  }
  defer resp.Body.Close()

  body, _ := io.ReadAll(resp.Body)
  if resp.StatusCode < 200 || resp.StatusCode >= 300 {
    return "", fmt.Errorf("GitHub API returned %d: %s", resp.StatusCode, string(body))
  }

  var result struct {
    Token     string `json:"token"`
    ExpiresAt string `json:"expires_at"`
  }
  if err := json.Unmarshal(body, &result); err != nil {
    return "", fmt.Errorf("JSON parse error: %v", err)
  }

  if result.Token == "" {
    return "", cli.FatalBadResponse.With("token missing from GitHub response")
  }

  var expEpoch int64
  if result.ExpiresAt != "" {
    if t, err := time.Parse(time.RFC3339, result.ExpiresAt); err == nil {
      expEpoch = t.Unix()
    }
  }
  if expEpoch == 0 {
    expEpoch = time.Now().Unix() + 3300
  }

  _ = WriteCachedToken(result.Token, expEpoch)

  return result.Token, nil
}

func resolvePEMPath(appEnv map[string]string) string {
  if p := appEnv["RINCON_GH_APP_PEM_FILE"]; p != "" {
    return p
  }
  return pemFilePath()
}

// EnsureToken returns a valid token, preferring GH_TOKEN env, then minting.
func EnsureToken() (string, error) {
  if token := os.Getenv("GH_TOKEN"); token != "" {
    return token, nil
  }
  if token := os.Getenv("GITHUB_TOKEN"); token != "" {
    return token, nil
  }
  return MintToken("")
}

// loadAppEnv reads the rincon config file and returns a map of KEY=VALUE pairs.
func loadAppEnv() (map[string]string, error) {
  envFile := configFilePath()

  data, err := os.ReadFile(envFile)
  if err != nil {
    return nil, cli.FatalMissing.With(fmt.Sprintf("appenv=%s: %v", envFile, err))
  }

  env := make(map[string]string)
  for _, line := range strings.Split(string(data), "\n") {
    line = strings.TrimSpace(line)
    if line == "" || strings.HasPrefix(line, "#") {
      continue
    }
    if idx := strings.IndexByte(line, '='); idx > 0 {
      key := line[:idx]
      val := strings.Trim(line[idx+1:], `"'`)
      env[key] = val
    }
  }

  // Overlay with current environment for any RINCON_* vars
  for _, kv := range os.Environ() {
    if strings.HasPrefix(kv, "RINCON_") {
      if idx := strings.IndexByte(kv, '='); idx > 0 {
        env[kv[:idx]] = kv[idx+1:]
      }
    }
  }

  return env, nil
}

// parseEpoch parses a string as a Unix epoch.
func parseEpoch(s string) (int64, error) {
  return strconv.ParseInt(s, 10, 64)
}
