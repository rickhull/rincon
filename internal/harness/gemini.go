package harness

import (
  "encoding/json"
  "fmt"
  "io"
  "os"
  "path/filepath"
)

type geminiSettings struct {
  Security *geminiSecurity `json:"security,omitempty"`
}

type geminiSecurity struct {
  Auth *geminiAuth `json:"auth,omitempty"`
}

type geminiAuth struct {
  SelectedType string `json:"selectedType,omitempty"`
}

// GeminiSettingsPath returns the path to .gemini/settings.json relative to repoPath.
func GeminiSettingsPath(repoPath string) string {
  return filepath.Join(repoPath, ".gemini", "settings.json")
}

// ReadGeminiAuthType reads the security.auth.selectedType value from a Gemini
// settings file. Returns "" if the file or field is absent. Returns an error
// only if the file exists but cannot be decoded as JSON.
func ReadGeminiAuthType(path string) (string, error) {
  data, err := os.ReadFile(path)
  if os.IsNotExist(err) {
    return "", nil
  }
  if err != nil {
    return "", err
  }
  var s geminiSettings
  if err := json.Unmarshal(data, &s); err != nil {
    return "", err
  }
  if s.Security != nil && s.Security.Auth != nil {
    return s.Security.Auth.SelectedType, nil
  }
  return "", nil
}

// WriteGeminiAuthType writes security.auth.selectedType = "gemini-api-key" to
// the Gemini settings file at path. Creates parent directories as needed.
// Preserves other fields if the file already exists.
func WriteGeminiAuthType(path string) error {
  settings := make(map[string]interface{})

  data, err := os.ReadFile(path)
  if err == nil {
    if err := json.Unmarshal(data, &settings); err != nil {
      return err
    }
  }

  security, _ := settings["security"].(map[string]interface{})
  if security == nil {
    security = make(map[string]interface{})
  }
  auth, _ := security["auth"].(map[string]interface{})
  if auth == nil {
    auth = make(map[string]interface{})
  }
  auth["selectedType"] = "gemini-api-key"
  security["auth"] = auth
  settings["security"] = security

  out, err := json.MarshalIndent(settings, "", "  ")
  if err != nil {
    return err
  }

  if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
    return err
  }
  return os.WriteFile(path, out, 0644)
}

// EnableGemini checks the project-local Gemini settings. If already set to
// "api-key", reports success without writing. Otherwise writes the setting.
func EnableGemini(repoPath string, out io.Writer) error {
  path := GeminiSettingsPath(repoPath)
  current, err := ReadGeminiAuthType(path)
  if err != nil {
    return fmt.Errorf("reading gemini settings: %w", err)
  }

  if current == "gemini-api-key" {
    fmt.Fprintf(out, "gemini: already set to gemini-api-key (%s)\n", path)
    return nil
  }

  if err := WriteGeminiAuthType(path); err != nil {
    return fmt.Errorf("writing gemini settings: %w", err)
  }

  fmt.Fprintf(out, "gemini: set auth to gemini-api-key (%s)\n", path)
  return nil
}
