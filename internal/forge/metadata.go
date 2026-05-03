package forge

import (
  "bufio"
  "embed"
  "fmt"
  "os"
  "path/filepath"
  "sort"
  "strings"

  "github.com/rickhull/rincon/internal/cli"
)

//go:embed forges.config
var embeddedConfig embed.FS

type Metadata struct {
  Key      cli.ForgeKey `json:"key"`
  Hostname string       `json:"hostname"`
  Name     string       `json:"name"`
  CLI      cli.CLIName  `json:"cli"`
}

func All() ([]Metadata, error) {
  data, err := embeddedConfig.ReadFile("forges.config")
  if err != nil {
    return nil, err
  }
  return parseConfig(string(data))
}

func parseConfig(data string) ([]Metadata, error) {
  byKey := map[string]*Metadata{}
  scanner := bufio.NewScanner(strings.NewReader(data))
  for scanner.Scan() {
    line := strings.TrimSpace(scanner.Text())
    if line == "" || strings.HasPrefix(line, "#") {
      continue
    }
    keyField, value, ok := strings.Cut(line, "=")
    if !ok {
      return nil, fmt.Errorf("bad forge config line: %s", line)
    }
    key, field, ok := strings.Cut(keyField, ".")
    if !ok || key == "" || field == "" {
      return nil, fmt.Errorf("bad forge config key: %s", keyField)
    }
    m := byKey[key]
    if m == nil {
      m = &Metadata{Key: cli.ForgeKey(key)}
      byKey[key] = m
    }
    switch field {
    case "hostname":
      m.Hostname = value
    case "name":
      m.Name = value
    case "cli":
      m.CLI = cli.CLIName(value)
    }
  }
  if err := scanner.Err(); err != nil {
    return nil, err
  }

  items := make([]Metadata, 0, len(byKey))
  for _, m := range byKey {
    items = append(items, *m)
  }
  sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
  return items, nil
}

func Lookup(key cli.ForgeKey) (Metadata, bool, error) {
  items, err := All()
  if err != nil {
    return Metadata{}, false, err
  }
  for _, item := range items {
    if item.Key == key {
      return item, true, nil
    }
  }
  return Metadata{}, false, nil
}

func LookupHostname(hostname string) (Metadata, bool, error) {
  items, err := All()
  if err != nil {
    return Metadata{}, false, err
  }
  for _, item := range items {
    if item.Hostname == hostname {
      return item, true, nil
    }
  }
  return Metadata{}, false, nil
}

func ResolveKey(input string) (Metadata, bool, error) {
  if item, ok, err := Lookup(cli.ForgeKey(input)); err != nil || ok {
    return item, ok, err
  }
  return LookupHostname(input)
}

func Field(item Metadata, field FieldName) (string, bool) {
  switch field {
  case FieldHostname:
    return item.Hostname, item.Hostname != ""
  case FieldDisplayName:
    return item.Name, item.Name != ""
  case FieldCLI:
    return item.CLI.String(), item.CLI != ""
  default:
    return "", false
  }
}

func KeysByField(field FieldName, value string) ([]string, error) {
  items, err := All()
  if err != nil {
    return nil, err
  }
  var keys []string
  for _, item := range items {
    if got, ok := Field(item, field); ok && got == value {
      keys = append(keys, item.Key.String())
    }
  }
  return keys, nil
}

func enabledConfigPath() string {
  if p := os.Getenv("RINCON_CONFIG"); p != "" {
    return p
  }
  homeDir, _ := os.UserHomeDir()
  xdgHome := os.Getenv("XDG_CONFIG_HOME")
  if xdgHome == "" {
    xdgHome = filepath.Join(homeDir, ".config")
  }
  return filepath.Join(xdgHome, "rincon", "rincon.config")
}

func Enabled() ([]string, error) {
  data, err := os.ReadFile(enabledConfigPath())
  if os.IsNotExist(err) {
    return nil, nil
  }
  if err != nil {
    return nil, err
  }
  for _, line := range strings.Split(string(data), "\n") {
    if strings.HasPrefix(line, "RINCON_FORGES_ENABLED=") {
      value := strings.TrimPrefix(line, "RINCON_FORGES_ENABLED=")
      value = strings.Trim(value, `"'`)
      return strings.Fields(value), nil
    }
  }
  return nil, nil
}

func Allowed(input string) (bool, error) {
  item, ok, err := ResolveKey(input)
  if err != nil || !ok {
    return false, err
  }
  enabled, err := Enabled()
  if err != nil {
    return false, err
  }
  for _, key := range enabled {
    if key == item.Key.String() {
      return true, nil
    }
  }
  return false, nil
}

func SetEnabled(keys []string) error {
  path := enabledConfigPath()
  if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
    return err
  }
  data, err := os.ReadFile(path)
  if err != nil && !os.IsNotExist(err) {
    return err
  }
  value := strings.Join(keys, " ")
  var lines []string
  written := false
  for _, line := range strings.Split(string(data), "\n") {
    if line == "" {
      continue
    }
    if strings.HasPrefix(line, "RINCON_FORGES_ENABLED=") {
      if !written {
        lines = append(lines, fmt.Sprintf("RINCON_FORGES_ENABLED=\"%s\"", value))
        written = true
      }
      continue
    }
    lines = append(lines, line)
  }
  if !written {
    lines = append(lines, fmt.Sprintf("RINCON_FORGES_ENABLED=\"%s\"", value))
  }
  return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0600)
}

func Enable(input string) error {
  item, ok, err := ResolveKey(input)
  if err != nil {
    return err
  }
  if !ok {
    return fmt.Errorf("unknown forge: %s", input)
  }
  enabled, err := Enabled()
  if err != nil {
    return err
  }
  for _, key := range enabled {
    if key == item.Key.String() {
      return nil
    }
  }
  return SetEnabled(append(enabled, item.Key.String()))
}

func Disable(input string) error {
  item, ok, err := ResolveKey(input)
  if err != nil {
    return err
  }
  if !ok {
    return fmt.Errorf("unknown forge: %s", input)
  }
  enabled, err := Enabled()
  if err != nil {
    return err
  }
  kept := enabled[:0]
  for _, key := range enabled {
    if key != item.Key.String() {
      kept = append(kept, key)
    }
  }
  return SetEnabled(kept)
}
