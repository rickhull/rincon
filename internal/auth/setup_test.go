package auth

import (
  "bufio"
  "bytes"
  "os"
  "path/filepath"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func setupTestConfig(t *testing.T) string {
  t.Helper()
  dir := t.TempDir()
  cfgPath := filepath.Join(dir, "rincon.config")
  t.Setenv("RINCON_ENV_FILE", cfgPath)
  t.Setenv("RINCON_GH_APP_PEM_FILE", filepath.Join(dir, "rincon.pem"))
  return dir
}

func TestConfigValEmpty(t *testing.T) {
  setupTestConfig(t)
  got := configVal("ANY_KEY")
  if got != "" {
    t.Errorf("configVal on missing file: got %q, want empty", got)
  }
}

func TestConfigValPresent(t *testing.T) {
  dir := setupTestConfig(t)
  cfgPath := filepath.Join(dir, "rincon.config")
  os.WriteFile(cfgPath, []byte("RINCON_GH_CLIENT_ID=Iv1.abc\nRINCON_GH_APP_NAME=TestApp\n"), 0600)

  got := configVal("RINCON_GH_CLIENT_ID")
  if got != "Iv1.abc" {
    t.Errorf("configVal: got %q, want %q", got, "Iv1.abc")
  }

  got = configVal("RINCON_GH_APP_NAME")
  if got != "TestApp" {
    t.Errorf("configVal: got %q, want %q", got, "TestApp")
  }

  got = configVal("NONEXISTENT")
  if got != "" {
    t.Errorf("configVal for missing key: got %q, want empty", got)
  }
}

func TestAccumCreatesFile(t *testing.T) {
  dir := setupTestConfig(t)
  cfgPath := filepath.Join(dir, "rincon.config")

  if err := accum("RINCON_GH_APP_NAME", "TestApp"); err != nil {
    t.Fatal(err)
  }

  data, err := os.ReadFile(cfgPath)
  if err != nil {
    t.Fatal(err)
  }
  want := "RINCON_GH_APP_NAME=TestApp\n"
  if string(data) != want {
    t.Errorf("accum creates: got %q, want %q", string(data), want)
  }
}

func TestAccumUpdatesExisting(t *testing.T) {
  dir := setupTestConfig(t)
  cfgPath := filepath.Join(dir, "rincon.config")
  os.WriteFile(cfgPath, []byte("RINCON_GH_APP_NAME=Old\n"), 0600)

  if err := accum("RINCON_GH_CLIENT_ID", "Iv1.new"); err != nil {
    t.Fatal(err)
  }

  data, err := os.ReadFile(cfgPath)
  if err != nil {
    t.Fatal(err)
  }
  content := string(data)
  if !strings.Contains(content, "RINCON_GH_APP_NAME=Old") {
    t.Errorf("accum update: old key lost: %q", content)
  }
  if !strings.Contains(content, "RINCON_GH_CLIENT_ID=Iv1.new") {
    t.Errorf("accum update: new key missing: %q", content)
  }
}

func TestAccumReplacesKey(t *testing.T) {
  dir := setupTestConfig(t)
  cfgPath := filepath.Join(dir, "rincon.config")
  os.WriteFile(cfgPath, []byte("RINCON_GH_CLIENT_ID=old\n"), 0600)

  if err := accum("RINCON_GH_CLIENT_ID", "new"); err != nil {
    t.Fatal(err)
  }

  data, err := os.ReadFile(cfgPath)
  if err != nil {
    t.Fatal(err)
  }
  content := string(data)
  if strings.Contains(content, "=old") {
    t.Errorf("accum replace: old value still present: %q", content)
  }
  if !strings.Contains(content, "RINCON_GH_CLIENT_ID=new") {
    t.Errorf("accum replace: new value missing: %q", content)
  }
}

func TestPromptWithDefault(t *testing.T) {
  var out bytes.Buffer
  in := bufio.NewReader(strings.NewReader("\n")) // empty input

  got, err := prompt(in, &out, "Name", "DefaultName")
  if err != nil {
    t.Fatal(err)
  }
  if got != "DefaultName" {
    t.Errorf("prompt default: got %q, want %q", got, "DefaultName")
  }
}

func TestPromptWithoutDefault(t *testing.T) {
  var out bytes.Buffer
  in := bufio.NewReader(strings.NewReader("MyApp\n"))

  got, err := prompt(in, &out, "Name", "")
  if err != nil {
    t.Fatal(err)
  }
  if got != "MyApp" {
    t.Errorf("prompt no default: got %q, want %q", got, "MyApp")
  }
}

func TestConfirmYes(t *testing.T) {
  var out bytes.Buffer
  in := bufio.NewReader(strings.NewReader("y\n"))

  err := confirm(in, &out, "Continue?")
  if err != nil {
    t.Errorf("confirm yes: got error %v", err)
  }
}

func TestConfirmNo(t *testing.T) {
  setupTestConfig(t)
  var out bytes.Buffer
  in := bufio.NewReader(strings.NewReader("n\n"))

  err := confirm(in, &out, "Continue?")
  if err == nil {
    t.Fatal("confirm no: expected error, got nil")
  }
  fe, ok := err.(*cli.FatalError)
  if !ok {
    t.Fatalf("confirm no: expected FatalError, got %T: %v", err, err)
  }
  if fe.Code != cli.FatalBadArg {
    t.Errorf("confirm no: code=%q, want %q", fe.Code, cli.FatalBadArg)
  }
  if !bytes.Contains(out.Bytes(), []byte("bad wizard")) {
    t.Error("confirm no: missing 'bad wizard' message")
  }
}

func TestSetupWizardFull(t *testing.T) {
  dir := setupTestConfig(t)
  cfgPath := filepath.Join(dir, "rincon.config")
  pemPath := filepath.Join(dir, "rincon.pem")

  // Create the PEM file so chmod succeeds in step 9/10
  os.WriteFile(pemPath, []byte("fake"), 0600)

  // Scripted input for all 10 wizard steps:
  // 1: app name (empty -> default)
  // 2: homepage (empty -> default)
  // 3: confirm "Loaded?"
  // 4: confirm "Success?"
  // 5: client ID
  // 6: confirm "Downloaded?"
  // 6: fingerprint
  // 7: confirm "Installed?"
  // 8: installation ID
  // 9: confirm "In place?"
  input := strings.Join([]string{
    "",            // app name -> default
    "",            // homepage -> default
    "y",           // loaded
    "y",           // success
    "Iv1.test",    // client ID
    "y",           // downloaded
    "SHA256:abc=", // fingerprint
    "y",           // installed
    "12345",       // installation ID
    "y",           // in place
  }, "\n") + "\n"

  var out bytes.Buffer
  err := SetupWizard(strings.NewReader(input), &out)
  if err != nil {
    t.Fatalf("SetupWizard: %v\noutput:\n%s", err, out.String())
  }

  data, err := os.ReadFile(cfgPath)
  if err != nil {
    t.Fatal(err)
  }
  content := string(data)

  checks := []struct{ key, want string }{
    {"RINCON_GH_APP_NAME", "Rincon-agent"},
    {"RINCON_GH_APP_HOMEPAGE", "https://github.com/rickhull/rincon"},
    {"RINCON_GH_CLIENT_ID", "Iv1.test"},
    {"RINCON_GH_PEM_FINGERPRINT", "SHA256:abc="},
    {"RINCON_GH_INSTALLATION_ID", "12345"},
  }
  for _, c := range checks {
    line := c.key + "=" + c.want
    if !strings.Contains(content, line) {
      t.Errorf("config missing %q in:\n%s", line, content)
    }
  }

  if !strings.Contains(out.String(), "done") {
    t.Error("wizard output missing 'done'")
  }
}
