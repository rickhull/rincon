package harness

import (
  "encoding/json"
  "os"
  "path/filepath"
  "testing"
)

func TestGeminiSettingsPath(t *testing.T) {
  got := GeminiSettingsPath("/repo")
  want := filepath.Join("/repo", ".gemini", "settings.json")
  if got != want {
    t.Errorf("GeminiSettingsPath(/repo) = %q, want %q", got, want)
  }
}

func TestReadGeminiAuthTypeMissing(t *testing.T) {
  got, err := ReadGeminiAuthType("/nonexistent/path/settings.json")
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if got != "" {
    t.Errorf("expected empty string for missing file, got %q", got)
  }
}

func TestReadGeminiAuthTypeOAuth(t *testing.T) {
  dir := t.TempDir()
  writeGeminiSettings(t, dir, "oauth-personal")
  path := GeminiSettingsPath(dir)

  got, err := ReadGeminiAuthType(path)
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if got != "oauth-personal" {
    t.Errorf("got %q, want %q", got, "oauth-personal")
  }
}

func TestReadGeminiAuthTypeAPIKey(t *testing.T) {
  dir := t.TempDir()
  writeGeminiSettings(t, dir, "gemini-api-key")
  path := GeminiSettingsPath(dir)

  got, err := ReadGeminiAuthType(path)
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if got != "gemini-api-key" {
    t.Errorf("got %q, want %q", got, "gemini-api-key")
  }
}

func TestReadGeminiAuthTypeEmptyAuth(t *testing.T) {
  dir := t.TempDir()
  path := GeminiSettingsPath(dir)
  os.MkdirAll(filepath.Dir(path), 0755)
  os.WriteFile(path, []byte(`{"ui": {"showMemoryUsage": true}}`), 0644)

  got, err := ReadGeminiAuthType(path)
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if got != "" {
    t.Errorf("expected empty string for absent auth field, got %q", got)
  }
}

func TestWriteGeminiAuthTypeCreatesFile(t *testing.T) {
  dir := t.TempDir()
  path := GeminiSettingsPath(dir)

  if err := WriteGeminiAuthType(path); err != nil {
    t.Fatalf("WriteGeminiAuthType: %v", err)
  }

  got, err := ReadGeminiAuthType(path)
  if err != nil {
    t.Fatalf("ReadGeminiAuthType after write: %v", err)
  }
  if got != "gemini-api-key" {
    t.Errorf("got %q, want %q", got, "gemini-api-key")
  }
  info, err := os.Stat(filepath.Dir(path))
  if err != nil {
    t.Fatal(err)
  }
  if got := info.Mode().Perm(); got != 0700 {
    t.Errorf(".gemini dir mode = %o, want 700", got)
  }
}

func TestWriteGeminiAuthTypeRejectsInvalidJSON(t *testing.T) {
  dir := t.TempDir()
  path := GeminiSettingsPath(dir)
  if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(path, []byte(`{"security":`), 0644); err != nil {
    t.Fatal(err)
  }
  if err := WriteGeminiAuthType(path); err == nil {
    t.Fatal("expected invalid JSON error")
  }
  raw, err := os.ReadFile(path)
  if err != nil {
    t.Fatal(err)
  }
  if string(raw) != `{"security":` {
    t.Fatalf("invalid JSON file was modified: %q", raw)
  }
}

func TestWriteGeminiAuthTypePreservesFields(t *testing.T) {
  dir := t.TempDir()
  path := GeminiSettingsPath(dir)
  os.MkdirAll(filepath.Dir(path), 0755)

  original := map[string]interface{}{
    "security": map[string]interface{}{
      "auth": map[string]interface{}{
        "selectedType": "oauth-personal",
      },
    },
    "ui": map[string]interface{}{
      "showModelInfoInChat": true,
    },
  }
  data, _ := json.MarshalIndent(original, "", "  ")
  os.WriteFile(path, data, 0644)

  if err := WriteGeminiAuthType(path); err != nil {
    t.Fatalf("WriteGeminiAuthType: %v", err)
  }

  // Verify auth changed
  got, _ := ReadGeminiAuthType(path)
  if got != "gemini-api-key" {
    t.Errorf("auth type = %q, want %q", got, "gemini-api-key")
  }

  // Verify ui field preserved
  raw, _ := os.ReadFile(path)
  var result map[string]interface{}
  json.Unmarshal(raw, &result)
  ui, ok := result["ui"].(map[string]interface{})
  if !ok {
    t.Fatal("ui field missing or wrong type after write")
  }
  if ui["showModelInfoInChat"] != true {
    t.Errorf("ui.showModelInfoInChat not preserved: %v", ui["showModelInfoInChat"])
  }
}

func TestEnableGeminiAlreadySet(t *testing.T) {
  dir := t.TempDir()
  writeGeminiSettings(t, dir, "gemini-api-key")

  var out stringsBuilder
  err := EnableGemini(dir, &out)
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if !contains(out.String(), "already set") {
    t.Errorf("expected 'already set' in output, got %q", out.String())
  }
}

func TestEnableGeminiWrites(t *testing.T) {
  dir := t.TempDir()

  var out stringsBuilder
  err := EnableGemini(dir, &out)
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  if !contains(out.String(), "set auth to gemini-api-key") {
    t.Errorf("expected 'set auth to gemini-api-key' in output, got %q", out.String())
  }

  got, _ := ReadGeminiAuthType(GeminiSettingsPath(dir))
  if got != "gemini-api-key" {
    t.Errorf("auth type after enable = %q, want %q", got, "gemini-api-key")
  }
}

func writeGeminiSettings(t *testing.T, dir, authType string) {
  t.Helper()
  path := GeminiSettingsPath(dir)
  os.MkdirAll(filepath.Dir(path), 0755)
  s := map[string]interface{}{
    "security": map[string]interface{}{
      "auth": map[string]interface{}{
        "selectedType": authType,
      },
    },
  }
  data, err := json.MarshalIndent(s, "", "  ")
  if err != nil {
    t.Fatal(err)
  }
  if err := os.WriteFile(path, data, 0644); err != nil {
    t.Fatal(err)
  }
}

type stringsBuilder struct{ data []byte }

func (b *stringsBuilder) Write(p []byte) (int, error) {
  b.data = append(b.data, p...)
  return len(p), nil
}
func (b *stringsBuilder) String() string { return string(b.data) }

func contains(s, substr string) bool { return len(s) >= len(substr) && searchString(s, substr) }

func searchString(s, substr string) bool {
  for i := 0; i <= len(s)-len(substr); i++ {
    if s[i:i+len(substr)] == substr {
      return true
    }
  }
  return false
}
