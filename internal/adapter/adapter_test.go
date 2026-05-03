package adapter

import (
  "testing"

  "github.com/rickhull/rincon/internal/cli"
)

func TestNewAdapterDispatch(t *testing.T) {
  cases := []struct {
    name string
    cli  string
    want string
  }{
    {name: "gh", cli: "gh", want: "GHAdapter"},
    {name: "glab", cli: "glab", want: "GLabAdapter"},
    {name: "fj", cli: "fj", want: "FJAdapter"},
    {name: "tea", cli: "tea", want: "TeaAdapter"},
  }

  cfg := cli.DefaultConfig()
  for _, tc := range cases {
    t.Run(tc.name, func(t *testing.T) {
      cfg.CLI = cli.CLIName(tc.cli)
      a, err := NewAdapter(&cfg, nil)
      if err != nil {
        t.Fatalf("NewAdapter(%q): %v", tc.cli, err)
      }
      switch tc.want {
      case "GHAdapter":
        if _, ok := a.(*GHAdapter); !ok {
          t.Fatalf("adapter = %T, want *GHAdapter", a)
        }
      case "GLabAdapter":
        if _, ok := a.(*GLabAdapter); !ok {
          t.Fatalf("adapter = %T, want *GLabAdapter", a)
        }
      case "FJAdapter":
        if _, ok := a.(*FJAdapter); !ok {
          t.Fatalf("adapter = %T, want *FJAdapter", a)
        }
      case "TeaAdapter":
        if _, ok := a.(*TeaAdapter); !ok {
          t.Fatalf("adapter = %T, want *TeaAdapter", a)
        }
      }
    })
  }
}

func TestNewAdapterUnsupported(t *testing.T) {
  cfg := cli.DefaultConfig()
  cfg.CLI = cli.CLIName("unknown")
  a, err := NewAdapter(&cfg, nil)
  if err == nil {
    t.Fatal("expected error for unsupported CLI")
  }
  if a != nil {
    t.Fatalf("adapter = %T, want nil", a)
  }
  if _, ok := err.(*UnsupportedError); !ok {
    t.Fatalf("error = %T, want *UnsupportedError", err)
  }
}
