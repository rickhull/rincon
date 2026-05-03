// Package input handles capability input preparation for harness execution.
package input

import (
  "crypto/sha256"
  "encoding/hex"
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
  "strings"

  "github.com/rickhull/rincon/internal/adapter"
  "github.com/rickhull/rincon/internal/capabilities"
  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/config"
  "github.com/rickhull/rincon/internal/forge"
  iringit "github.com/rickhull/rincon/internal/git"
)

// Prepared represents capability input ready for the harness.
type Prepared struct {
  Body string
  Kind capabilities.InputKind
  Ref  string
  Hash string
}

// Prepare dispatches on the capability's declared input shape and returns
// the formatted input body, reference, and hash.
func Prepare(kind capabilities.InputKind, cfg *cli.Config, repoPath string) (Prepared, error) {
  switch kind {
  case capabilities.InputNone:
    return Prepared{Kind: capabilities.InputNone, Ref: "-", Hash: Hash(nil)}, nil
  case capabilities.InputFile:
    if cfg.File == "" {
      return Prepared{}, cli.FatalMissing.With("file=PATH")
    }
    data, err := os.ReadFile(cfg.File)
    if err != nil {
      return Prepared{}, cli.FatalNotFound.With(fmt.Sprintf("file=%s: %v", cfg.File, err))
    }
    return Prepared{Body: string(data), Kind: capabilities.InputFile, Ref: cfg.File, Hash: Hash(data)}, nil
  case capabilities.InputFiles:
    if cfg.Files == "" {
      return Prepared{}, cli.FatalMissing.With("files=PATH,PATH")
    }
    paths := strings.Split(cfg.Files, ",")
    var b strings.Builder
    var refs []string
    for _, p := range paths {
      p = strings.TrimSpace(p)
      if p == "" {
        continue
      }
      data, err := os.ReadFile(p)
      if err != nil {
        return Prepared{}, cli.FatalNotFound.With(fmt.Sprintf("file=%s: %v", p, err))
      }
      refs = append(refs, p)
      fmt.Fprintf(&b, "--- file: %s ---\n", p)
      b.Write(data)
      if len(data) > 0 && data[len(data)-1] != '\n' {
        b.WriteByte('\n')
      }
    }
    body := b.String()
    return Prepared{Body: body, Kind: capabilities.InputFiles, Ref: strings.Join(refs, ","), Hash: Hash([]byte(body))}, nil
  case capabilities.InputDiff:
    base := cfg.DiffBase
    if base == "" {
      defaultBranch, err := iringit.DefaultBranch(repoPath)
      if err != nil {
        return Prepared{}, cli.FatalBadArg.With(fmt.Sprintf("default branch: %v", err))
      }
      base = defaultBranch
    }
    head := cfg.DiffHead
    if head == "" {
      head = "HEAD"
    }
    out, err := exec.Command("git", "-C", repoPath, "diff", base+"..."+head).Output()
    if err != nil {
      return Prepared{}, cli.FatalBadArg.With(fmt.Sprintf("git diff %s...%s: %v", base, head, err))
    }
    return Prepared{Body: string(out), Kind: capabilities.InputDiff, Ref: base + "..." + head, Hash: Hash(out)}, nil
  case capabilities.InputArtifact:
    return PrepareArtifact(cfg, repoPath)
  default:
    return Prepared{}, cli.FatalUnsupported.With(fmt.Sprintf("input=%s", kind))
  }
}

// PrepareArtifact fetches a forge artifact (currently an issue) and formats
// its title, state, labels, and body as the prompt input. The artifact
// reference is supplied via cfg.ID; the rest of the forge coordinates are
// read from .rincon.toml just like the issue-output path.
func PrepareArtifact(cfg *cli.Config, repoPath string) (Prepared, error) {
  if cfg.ID == "" {
    return Prepared{}, cli.FatalMissing.With("id=NUMBER")
  }
  if err := ApplyRepoForgeConfig(cfg, repoPath); err != nil {
    return Prepared{}, err
  }
  if err := forge.ResolveDefaults(cfg); err != nil {
    return Prepared{}, err
  }
  if cfg.Artifact == "" || cfg.Artifact == cli.ArtifactPullRequest {
    cfg.Artifact = cli.ArtifactIssue
  }
  a, err := adapter.NewAdapter(cfg, nil)
  if err != nil {
    return Prepared{}, err
  }
  art, err := a.Read()
  if err != nil {
    return Prepared{}, cli.FatalUnavailable.With(fmt.Sprintf("read artifact %s#%s: %v", cfg.Repo, cfg.ID, err))
  }
  body := FormatArtifact(art)
  ref := cfg.Repo + "#" + cfg.ID
  return Prepared{
    Body: body,
    Kind: capabilities.InputArtifact,
    Ref:  ref,
    Hash: Hash([]byte(body)),
  }, nil
}

// FormatArtifact formats a forge artifact's title, state, labels, and body
// as input text for a capability.
func FormatArtifact(a *adapter.Artifact) string {
  var b strings.Builder
  if a.Title != "" {
    fmt.Fprintf(&b, "Title: %s\n", a.Title)
  }
  if a.State != "" {
    fmt.Fprintf(&b, "State: %s\n", a.State)
  }
  if len(a.Labels) > 0 {
    fmt.Fprintf(&b, "Labels: %s\n", strings.Join(a.Labels, ", "))
  }
  if a.URL != "" {
    fmt.Fprintf(&b, "URL: %s\n", a.URL)
  }
  b.WriteString("\n")
  b.WriteString(a.Body)
  if a.Body != "" && !strings.HasSuffix(a.Body, "\n") {
    b.WriteByte('\n')
  }
  return b.String()
}

// ResolveTimeout returns the effective timeout in seconds for a capability
// using the priority: capability override, harness config, CLI config, default.
func ResolveTimeout(capabilityTimeout int, hc *config.HarnessConfig, cfgTimeout int) int {
  if capabilityTimeout > 0 {
    return capabilityTimeout
  }
  if hc != nil && hc.TimeoutSeconds > 0 {
    return hc.TimeoutSeconds
  }
  if cfgTimeout > 0 {
    return cfgTimeout
  }
  return 900
}

// Hash returns a SHA-256 hash of the input data as a hex string.
func Hash(data []byte) string {
  sum := sha256.Sum256(data)
  return "sha256:" + hex.EncodeToString(sum[:])
}

// ApplyRepoForgeConfig applies the forge config from .rincon.toml to the CLI config.
func ApplyRepoForgeConfig(cfg *cli.Config, repoPath string) error {
  rc, err := config.Read(filepath.Join(repoPath, config.Filename))
  if err != nil {
    return cli.FatalBadArg.With(fmt.Sprintf("reading %s: %v", config.Filename, err))
  }
  if rc.Forge == nil {
    return cli.FatalMissing.With("[forge] in .rincon.toml")
  }
  if cfg.Repo == "" {
    cfg.Repo = rc.Forge.Repo
  }
  if cfg.Label == "" {
    cfg.Label = rc.Forge.Label
  }
  if cfg.Host == "" {
    cfg.Host = rc.Forge.Hostname
  }
  if cfg.CLI == "" && rc.Forge.CLI != "" {
    cfg.CLI = cli.CLIName(rc.Forge.CLI)
  }
  if cfg.Forge == "" && rc.Forge.Forge != "" {
    cfg.Forge = cli.ForgeKey(rc.Forge.Forge)
  }
  return nil
}
