package auth

import (
  "fmt"
  "io"

  "github.com/rickhull/rincon/internal/cli"
  "github.com/rickhull/rincon/internal/forge"
)

// cliTokenEnv maps CLI names to the env var that holds their access token.
// Multiple forges may use the same CLI and share a token slot,
// since a rincon instance targets only one forge.
var cliTokenEnv = map[string]string{
  "glab": "GITLAB_TOKEN",
}

// StoreToken persists a forge token in rincon.config.
// It resolves the forge key to the correct environment variable and writes the value via accum().
func StoreToken(forgeKey, value string, out io.Writer) error {
  item, ok, err := forge.Lookup(cli.ForgeKey(forgeKey))
  if err != nil {
    return err
  }
  if !ok {
    return fmt.Errorf("unknown forge: %s", forgeKey)
  }

  envVar, ok := cliTokenEnv[item.CLI.String()]
  if !ok {
    return fmt.Errorf("token storage not supported for cli=%s (forge=%s)", item.CLI.String(), item.Key.String())
  }

  if err := accum(envVar, value); err != nil {
    return fmt.Errorf("write config: %w", err)
  }

  fmt.Fprintf(out, "stored %s in %s\n", envVar, configFilePath())
  return nil
}
