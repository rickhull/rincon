package capabilities

import (
  "embed"
  "fmt"

  "github.com/rickhull/rincon/internal/cli"
)

//go:embed prompts/*.txt
var promptsFS embed.FS

// LoadPrompt returns the embedded prompt template for the named capability.
// Returns FatalNotFound when no prompts/<name>.txt exists.
func LoadPrompt(name string) (string, error) {
  data, err := promptsFS.ReadFile("prompts/" + name + ".txt")
  if err != nil {
    return "", cli.FatalNotFound.With(fmt.Sprintf("prompt=%s", name))
  }
  return string(data), nil
}
