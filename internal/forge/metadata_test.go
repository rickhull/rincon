package forge

import (
  "os"
  "path/filepath"
  "strings"
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func TestEmbeddedMetadataLookup(t *testing.T) {
  item, ok, err := Lookup(cli.ForgeKey("github"))
  if err != nil {
    t.Fatal(err)
  }
  if !ok {
    t.Fatal("github metadata missing")
  }
  if item.Hostname != "github.com" || item.CLI != "gh" {
    t.Fatalf("github metadata = %+v", item)
  }
}

func TestCodebergUsesForgejoCLI(t *testing.T) {
  item, ok, err := Lookup(cli.ForgeKey("codeberg"))
  if err != nil {
    t.Fatal(err)
  }
  if !ok {
    t.Fatal("codeberg metadata missing")
  }
  if item.Hostname != "codeberg.org" || item.CLI != "fj" {
    t.Fatalf("codeberg metadata = %+v", item)
  }
}

func TestAllContainsExpectedForges(t *testing.T) {
  items, err := All()
  if err != nil {
    t.Fatal(err)
  }
  keys := map[string]bool{}
  for _, item := range items {
    keys[string(item.Key)] = true
  }
  for _, want := range []string{"github", "gitlab", "codeberg", "gitea"} {
    if !keys[want] {
      t.Errorf("missing forge key: %s", want)
    }
  }
}

func TestFieldLookup(t *testing.T) {
  item, ok, err := Lookup(cli.ForgeKey("github"))
  if err != nil || !ok {
    t.Fatal(err)
  }
  v, ok := Field(item, FieldCLI)
  if !ok || v != "gh" {
    t.Fatalf("Field(github, cli) = %q, ok=%v", v, ok)
  }
  _, ok = Field(item, FieldHostname)
  if !ok {
    t.Fatal("Field(github, hostname) should be ok")
  }
}

func TestKeysByField(t *testing.T) {
  keys, err := KeysByField(FieldCLI, "gh")
  if err != nil {
    t.Fatal(err)
  }
  if len(keys) != 1 || keys[0] != "github" {
    t.Fatalf("KeysByField(cli, gh) = %v", keys)
  }
}

func TestEnableDisable(t *testing.T) {
  dir := t.TempDir()
  t.Setenv("RINCON_CONFIG", filepath.Join(dir, "rincon.config"))

  if err := Enable("github.com"); err != nil {
    t.Fatal(err)
  }
  ok, err := Allowed("github")
  if err != nil {
    t.Fatal(err)
  }
  if !ok {
    t.Fatal("github should be allowed after enable")
  }

  data, err := os.ReadFile(filepath.Join(dir, "rincon.config"))
  if err != nil {
    t.Fatal(err)
  }
  if !strings.Contains(string(data), `RINCON_FORGES_ENABLED="github"`) {
    t.Fatalf("unexpected config: %s", data)
  }

  if err := Disable("github"); err != nil {
    t.Fatal(err)
  }
  ok, err = Allowed("github")
  if err != nil {
    t.Fatal(err)
  }
  if ok {
    t.Fatal("github should not be allowed after disable")
  }
}
