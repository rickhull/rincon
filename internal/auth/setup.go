package auth

import (
  "bufio"
  _ "embed"
  "fmt"
  "io"
  "os"
  "path/filepath"
  "regexp"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
)

//go:embed example.config
var exampleConfig string

// configDir returns the rincon configuration directory.
func configDir() string {
  homeDir, _ := os.UserHomeDir()
  xdgHome := os.Getenv("XDG_CONFIG_HOME")
  if xdgHome == "" {
    xdgHome = filepath.Join(homeDir, ".config")
  }
  return filepath.Join(xdgHome, "rincon")
}

// configFilePath returns the path to the rincon config file.
func configFilePath() string {
  if p := os.Getenv("RINCON_ENV_FILE"); p != "" {
    return p
  }
  return filepath.Join(configDir(), "rincon.config")
}

// pemFilePath returns the default PEM file path.
func pemFilePath() string {
  if p := os.Getenv("RINCON_GH_APP_PEM_FILE"); p != "" {
    return p
  }
  return filepath.Join(configDir(), "rincon.pem")
}

// configVal reads a single key's value from the config file.
// Returns "" if the file or key does not exist.
func configVal(key string) string {
  cfgPath := configFilePath()
  data, err := os.ReadFile(cfgPath)
  if err != nil {
    return ""
  }
  prefix := key + "="
  for _, line := range strings.Split(string(data), "\n") {
    if strings.HasPrefix(line, prefix) {
      return strings.TrimPrefix(line, prefix)
    }
  }
  return ""
}

// readKey finds a KEY=VALUE line in a string and returns the value.
func readKey(content, key string) string {
  prefix := key + "="
  for _, line := range strings.Split(content, "\n") {
    if strings.HasPrefix(line, prefix) {
      return strings.TrimPrefix(line, prefix)
    }
  }
  return ""
}

// readKeyFromFile reads a KEY=VALUE line from any file.
func readKeyFromFile(path, key string) string {
  data, err := os.ReadFile(path)
  if err != nil {
    return ""
  }
  return readKey(string(data), key)
}

// accum writes a KEY=VALUE line to the config file atomically.
// If the file exists, it replaces any existing line starting with KEY=.
func accum(key, value string) error {
  cfgPath := configFilePath()
  cfgDir := filepath.Dir(cfgPath)
  if err := os.MkdirAll(cfgDir, 0700); err != nil {
    return err
  }

  var lines []string
  data, err := os.ReadFile(cfgPath)
  if err == nil {
    for _, line := range strings.Split(string(data), "\n") {
      if !strings.HasPrefix(line, key+"=") && line != "" {
        lines = append(lines, line)
      }
    }
  }

  lines = append(lines, fmt.Sprintf("%s=%s", key, value))
  content := strings.Join(lines, "\n") + "\n"

  tmpPath := cfgPath + ".tmp"
  if err := os.WriteFile(tmpPath, []byte(content), 0600); err != nil {
    return err
  }
  return os.Rename(tmpPath, cfgPath)
}

func prompt(in *bufio.Reader, out io.Writer, label, defaultVal string) (string, error) {
  fmt.Fprintln(out)
  if defaultVal != "" {
    fmt.Fprintf(out, "%s [%s] > ", label, defaultVal)
  } else {
    fmt.Fprintf(out, "%s > ", label)
  }

  line, err := in.ReadString('\n')
  if err != nil && len(line) == 0 {
    return "", err
  }
  input := strings.TrimRight(line, "\n\r")

  if input == "" && defaultVal != "" {
    return defaultVal, nil
  }
  return input, nil
}

func confirm(in *bufio.Reader, out io.Writer, label string) error {
  fmt.Fprintln(out)
  fmt.Fprintf(out, "%s [Y/n] > ", label)

  line, err := in.ReadString('\n')
  if err != nil && len(line) == 0 {
    return fmt.Errorf("failed to read input")
  }
  answer := strings.TrimSpace(strings.ToLower(strings.TrimRight(line, "\n\r")))
  if answer == "" {
    answer = "y"
  }

  switch answer {
  case "y", "yes":
    return nil
  default:
    fmt.Fprintln(out, "Sorry, you are a very bad wizard!")
    cfgPath := configFilePath()
    if data, err := os.ReadFile(cfgPath); err == nil {
      fmt.Fprintln(out)
      fmt.Fprintln(out, "Partial config:")
      out.Write(data)
      fmt.Fprintf(out, "\nTo clean: rm %s\n", cfgPath)
    }
    return cli.FatalBadArg.With("user aborted")
  }
}

func pause(in *bufio.Reader, out io.Writer, label string) error {
  fmt.Fprintf(out, "\n%s -- press enter to continue > ", label)
  in.ReadString('\n')
  return nil
}

var fingerprintRe = regexp.MustCompile(`^SHA256:[A-Za-z0-9+/=]+$`)

// SetupWizard runs the interactive 10-step GitHub App setup wizard.
func SetupWizard(in io.Reader, out io.Writer) error {
  rd := bufio.NewReader(in)

  host := os.Getenv("RINCON_HOST")
  if host == "" {
    host = "github.com"
  }

  defaultAppName := configVal("RINCON_GH_APP_NAME")
  defaultHomepage := configVal("RINCON_GH_APP_HOMEPAGE")
  defaultClientID := configVal("RINCON_GH_CLIENT_ID")
  defaultInstallationID := configVal("RINCON_GH_INSTALLATION_ID")
  defaultFingerprint := configVal("RINCON_GH_PEM_FINGERPRINT")

  if defaultAppName == "" {
    defaultAppName = readKey(exampleConfig, "RINCON_GH_APP_NAME")
  }
  if defaultHomepage == "" {
    defaultHomepage = readKey(exampleConfig, "RINCON_GH_APP_HOMEPAGE")
  }
  if defaultAppName == "" {
    defaultAppName = "Rincon-agent"
  }
  if defaultHomepage == "" {
    defaultHomepage = "https://github.com/rickhull/rincon"
  }

  fmt.Fprintln(out)
  fmt.Fprintln(out, "=== Rincon GitHub App Resume Setup ===")
  fmt.Fprintln(out)
  fmt.Fprintln(out, "This wizard will guide you through three steps:")
  fmt.Fprintln(out, "  1. Register a GitHub App (produces a Client ID and a .pem key)")
  fmt.Fprintln(out, "  2. Install that app on your account (produces an Installation ID)")
  fmt.Fprintf(out, "  3. Save credentials to %s\n", configDir())
  fmt.Fprintln(out)

  // Step 1: App name
  appName, err := prompt(rd, out, "App name", defaultAppName)
  if err != nil {
    return err
  }
  if err := accum("RINCON_GH_APP_NAME", appName); err != nil {
    return err
  }

  // Step 2: Homepage URL
  homepage, err := prompt(rd, out, "Homepage URL", defaultHomepage)
  if err != nil {
    return err
  }
  if err := accum("RINCON_GH_APP_HOMEPAGE", homepage); err != nil {
    return err
  }

  // Step 3: Registration URL
  encodedName := strings.ReplaceAll(appName, " ", "+")
  encodedURL := strings.NewReplacer(":", "%3A", "/", "%2F").Replace(homepage)
  regURL := fmt.Sprintf(
    "https://%s/settings/apps/new?name=%s&url=%s&public=false&webhook_active=false&contents=write&issues=write&pull_requests=write&metadata=read",
    host, encodedName, encodedURL,
  )
  fmt.Fprintln(out)
  fmt.Fprintln(out, "Load this URL in your web browser (name, homepage, permissions are pre-filled):")
  fmt.Fprintln(out)
  fmt.Fprintf(out, "  %s\n", regURL)
  if err := confirm(rd, out, "Loaded?"); err != nil {
    return err
  }

  // Step 4: Submit the form
  fmt.Fprintln(out)
  fmt.Fprintln(out, "Verify these pre-filled values on the form:")
  fmt.Fprintln(out)
  fmt.Fprintf(out, "  App name:         %s\n", appName)
  fmt.Fprintf(out, "  Homepage URL:     %s\n", homepage)
  fmt.Fprintln(out, "  Webhook Active:   false")
  fmt.Fprintln(out, "  Public:           false")
  fmt.Fprintln(out)
  fmt.Fprintln(out, "  Permissions (Repository):")
  fmt.Fprintln(out, "    Contents:       Read & Write")
  fmt.Fprintln(out, "    Issues:         Read & Write")
  fmt.Fprintln(out, "    Pull requests:  Read & Write")
  fmt.Fprintln(out, "    Metadata:       Read-only")
  fmt.Fprintln(out)
  fmt.Fprintln(out, `Click "Create GitHub App".`)
  fmt.Fprintln(out, "If successful, you will land on a page showing: Client ID, App ID, Client secrets.")
  if err := confirm(rd, out, "Success?"); err != nil {
    return err
  }

  // Step 5: Client ID
  fmt.Fprintln(out, "The Client ID is shown near the top of the registration success page (e.g. Iv1.abc123def456).")
  clientID, err := prompt(rd, out, "Client ID", defaultClientID)
  if err != nil {
    return err
  }
  for clientID == "" {
    fmt.Fprintln(out, "Client ID is required.")
    clientID, err = prompt(rd, out, "Client ID", "")
    if err != nil {
      return err
    }
  }
  if err := accum("RINCON_GH_CLIENT_ID", clientID); err != nil {
    return err
  }

  // Step 6: Private key fingerprint
  fmt.Fprintln(out, `Scroll past "Client secrets" (not needed) to "Private keys" at the bottom.`)
  fmt.Fprintln(out, `Click "Generate a private key". A .pem file will download.`)
  if err := confirm(rd, out, "Downloaded?"); err != nil {
    return err
  }
  fmt.Fprintln(out, `Copy the SHA256 fingerprint shown for the new private key.`)
  fmt.Fprintln(out, `The entire line, starting with "SHA256:" and ending with "=".`)
  fingerprint, err := prompt(rd, out, "SHA256 fingerprint", defaultFingerprint)
  if err != nil {
    return err
  }
  fingerprint = strings.TrimSpace(fingerprint)
  if !fingerprintRe.MatchString(fingerprint) {
    return cli.FatalBadArg.With(`fingerprint must start with "SHA256:" and end with "="`)
  }
  if err := accum("RINCON_GH_PEM_FINGERPRINT", fingerprint); err != nil {
    return err
  }

  // Step 7: Install the app
  slug := strings.ToLower(strings.ReplaceAll(appName, " ", "-"))
  fmt.Fprintln(out)
  fmt.Fprintln(out, "Install the app on your account:")
  fmt.Fprintln(out)
  fmt.Fprintf(out, "  https://%s/settings/apps/%s\n\n", host, slug)
  fmt.Fprintln(out, `Click "Install App" in the left sidebar.`)
  fmt.Fprintln(out, `Click "Install" next to your account.`)
  fmt.Fprintln(out, "Choose repository access (all or select repos).")
  if err := confirm(rd, out, "Installed?"); err != nil {
    return err
  }

  // Step 8: Installation ID
  fmt.Fprintln(out, "The installation ID is not displayed in the UI.")
  fmt.Fprintln(out, "Find it from the URL:")
  fmt.Fprintln(out, `  Settings > Integrations > Applications > click "Configure"`)
  fmt.Fprintln(out, "  The browser URL will be: .../settings/installations/<ID>")
  fmt.Fprintln(out, "  That <ID> number is the installation ID.")
  installationID, err := prompt(rd, out, "Installation ID", defaultInstallationID)
  if err != nil {
    return err
  }
  for installationID == "" {
    fmt.Fprintln(out, "Installation ID is required.")
    installationID, err = prompt(rd, out, "Installation ID", "")
    if err != nil {
      return err
    }
  }
  if err := accum("RINCON_GH_INSTALLATION_ID", installationID); err != nil {
    return err
  }

  // Step 9: Place the .pem
  pemPath := pemFilePath()
  fmt.Fprintln(out, "Move the downloaded .pem file to:")
  fmt.Fprintln(out)
  fmt.Fprintf(out, "  %s\n\n", pemPath)
  fmt.Fprintf(out, "  mv ~/Downloads/*.pem %s\n", pemPath)
  if err := confirm(rd, out, "In place?"); err != nil {
    return err
  }
  os.Chmod(pemPath, 0600)

  // Step 10: Finalize
  cfgPath := configFilePath()
  os.Chmod(cfgPath, 0600)
  os.Chmod(pemPath, 0600)
  fmt.Fprintf(out, "Config written to %s\n", cfgPath)
  fmt.Fprintln(out, "done")
  return nil
}

// EnsureSetup checks that config and PEM are in place; if not, launches SetupWizard.
func EnsureSetup(out io.Writer) error {
  cfgPath := configFilePath()
  pemPath := pemFilePath()

  fmt.Fprintf(out, "ensure_setup forge=github\n\n")
  fmt.Fprintf(out, "config: %s\n", cfgPath)

  if _, err := os.Stat(cfgPath); err != nil {
    fmt.Fprintln(out, "  not found -- launching setup_wizard")
    fmt.Fprintln(out)
    return SetupWizard(os.Stdin, out)
  }
  fmt.Fprintf(out, "  found\n\n")

  hardFail := false
  for _, key := range []string{"RINCON_GH_CLIENT_ID", "RINCON_GH_INSTALLATION_ID"} {
    val := configVal(key)
    if val == "" {
      fmt.Fprintf(out, "ERROR: %s is empty\n", key)
      hardFail = true
    } else {
      fmt.Fprintf(out, "ok:   %s\n", key)
    }
  }

  if hardFail {
    fmt.Fprintf(out, "\nEdit %s and rerun: bin/rincon ensure_setup\n", cfgPath)
    return cli.FatalMissing.With("config incomplete")
  }

  fmt.Fprintf(out, "\npem:    %s\n", pemPath)
  if _, err := os.Stat(pemPath); err != nil {
    fmt.Fprintf(out, "  ERROR: not found -- place it at %s\n", pemPath)
    return cli.FatalNotFound.With(fmt.Sprintf("pem file not found: %s", pemPath))
  }
  fmt.Fprintln(out, "  found")

  os.Chmod(cfgPath, 0600)
  os.Chmod(pemPath, 0600)
  fmt.Fprintln(out, "\nok: forge=github ready")
  return nil
}

// StartOver clears existing config/PEM/token after confirmation, then launches SetupWizard.
func StartOver(in io.Reader, out io.Writer) error {
  cfgPath := configFilePath()
  pemPath := pemFilePath()
  tokPath := filepath.Join(configDir(), "token")

  cfgExists := false
  pemExists := false
  if _, err := os.Stat(cfgPath); err == nil {
    cfgExists = true
  }
  if _, err := os.Stat(pemPath); err == nil {
    pemExists = true
  }

  if cfgExists || pemExists {
    fmt.Fprintln(out, "Existing state found:")
    if cfgExists {
      fmt.Fprintf(out, "  %s\n", cfgPath)
    }
    if pemExists {
      fmt.Fprintf(out, "  %s\n", pemPath)
    }
    rd := bufio.NewReader(in)
    if err := confirm(rd, out, "Clear and start over?"); err != nil {
      return err
    }
  }

  for _, f := range []string{cfgPath, pemPath, tokPath} {
    if _, err := os.Stat(f); err == nil {
      fmt.Fprintf(out, "rm %s\n", f)
      os.Remove(f)
    }
  }

  return SetupWizard(in, out)
}
