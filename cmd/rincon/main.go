package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/rickhull/rincon/internal/adapter"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/auth"
	"github.com/rickhull/rincon/internal/diagnostics"
	"github.com/rickhull/rincon/internal/forge"
	"github.com/rickhull/rincon/internal/harness"
)

type actionHandler func(*cli.Config, *json.Encoder) int

var actionHandlers = map[string]actionHandler{
	"tools":        runTools,
	"diagnostics":  runDiagnostics,
	"mint_token":   runMintToken,
	"shell":        runShell,
	"setup_wizard": runSetupWizard,
	"ensure_setup": runEnsureSetup,
	"start_over":   runStartOver,
	"create":       runCreate,
	"comment":      runComment,
	"read":         runRead,
	"list":         runList,
	"select":       runSelect,
	"update":       runUpdate,
	"label":        runLabel,
	"close":        runClose,
	"reopen":       runReopen,
	"verify_auth":  runVerifyAuth,
	"verify_git":   runVerifyGit,
	"verify_repo":  runVerifyRepo,
	"verify_label": runVerifyLabel,
	"verify_all":   runVerifyAll,
	"list_repos":   runListRepos,
	"run":          runHarnessTask,
	"run_check":    runHarnessCheck,
}

var routeActions = map[string]bool{
	"create": true, "comment": true, "read": true, "list": true,
	"select": true, "update": true, "label": true, "close": true,
	"reopen": true, "verify": true, "verify_auth": true,
	"verify_git": true, "verify_repo": true, "verify_label": true,
	"verify_all": true, "list_repos": true,
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(cli.Usage())
		return 0
	}

	action := args[0]
	rest := args[1:]

	if action == "forge" {
		return forge.Run(rest, os.Stdout, os.Stderr)
	}

	if action == "token" {
		return runToken(rest)
	}

	switch action {
	case "auth":
		if len(rest) == 0 || strings.Contains(rest[0], "=") {
			fmt.Fprintf(os.Stderr, "rincon: %s: subcommand for auth\n", cli.FatalMissing)
			return 1
		}
		sub := rest[0]
		rest = rest[1:]
		normalized, err := cli.NormalizeAction("auth", sub)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		action = normalized


	case "run":
		if len(rest) > 0 && rest[0] == "check" {
			rest = rest[1:]
			action = "run_check"
		}
	}

	_, cfg, err := cli.ParseArgs(append([]string{action}, rest...))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if !cli.IsWord(action) {
		fmt.Fprintf(os.Stderr, "rincon: %s: action=%s\n", cli.FatalBadArg, action)
		return 1
	}

	handler, ok := actionHandlers[action]
	if !ok {
		fmt.Fprintf(os.Stderr, "rincon: %s: action=%s\n", cli.FatalUnsupported, action)
		return 1
	}

	if routeActions[action] {
		if err := forge.ResolveDefaults(&cfg); err != nil {
			return fail(err)
		}
	}

	return handler(&cfg, json.NewEncoder(os.Stdout))
}

func getAdapter(cfg *cli.Config) adapter.Adapter {
	a, err := adapter.NewAdapter(cfg, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return a
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, err)
	return 1
}

func runTools(_ *cli.Config, _ *json.Encoder) int {
	diagnostics.PrintTools(os.Stdout)
	return 0
}

func runDiagnostics(cfg *cli.Config, _ *json.Encoder) int {
	diagnostics.PrintDiagnostics(os.Stdout, cfg)
	return 0
}

func runMintToken(cfg *cli.Config, _ *json.Encoder) int {
	token, err := auth.MintToken(cfg.Repo)
	if err != nil {
		return fail(err)
	}
	fmt.Println(token)
	return 0
}

// runToken handles `rincon token forge=<forge> value=<token>` or `rincon token cli=<cli> value=<token>`.
func runToken(args []string) int {
	_, cfg, err := cli.ParseArgs(append([]string{"token"}, args...))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	var forgeKey string
	if cfg.Forge != "" {
		forgeKey = cfg.Forge
	} else if cfg.CLI != "" {
		// Look up forge by CLI name
		keys, err := forge.KeysByField("cli", cfg.CLI)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if len(keys) == 0 {
			fmt.Fprintf(os.Stderr, "no forge found for cli=%s\n", cfg.CLI)
			return 1
		}
		forgeKey = keys[0]
	} else {
		fmt.Fprintln(os.Stderr, "usage: rincon token forge=<forge> value=<token>")
		fmt.Fprintln(os.Stderr, "       or: rincon token cli=<cli> value=<token>")
		return 1
	}

	if cfg.Value == "" {
		fmt.Fprintln(os.Stderr, "value is required")
		return 1
	}

	if err := auth.StoreToken(forgeKey, cfg.Value, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func runShell(_ *cli.Config, _ *json.Encoder) int {
	token, err := auth.EnsureToken()
	if err != nil {
		return fail(err)
	}
	os.Setenv("GH_TOKEN", token)
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	return execShell(shell)
}

func runSetupWizard(_ *cli.Config, _ *json.Encoder) int {
	if err := auth.SetupWizard(os.Stdin, os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func runEnsureSetup(_ *cli.Config, _ *json.Encoder) int {
	if err := auth.EnsureSetup(os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func runStartOver(_ *cli.Config, _ *json.Encoder) int {
	if err := auth.StartOver(os.Stdin, os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func runCreate(cfg *cli.Config, enc *json.Encoder) int {
	a := getAdapter(cfg)
	if cfg.DryRun == 1 {
		_ = enc.Encode(a.DryRunCreate())
		return 0
	}
	url, err := a.Create()
	if err != nil {
		return fail(err)
	}
	fmt.Println(url)
	return 0
}

func runComment(cfg *cli.Config, enc *json.Encoder) int {
	a := getAdapter(cfg)
	if cfg.DryRun == 1 {
		_ = enc.Encode(a.DryRunComment())
		return 0
	}
	url, err := a.Comment()
	if err != nil {
		return fail(err)
	}
	fmt.Println(url)
	return 0
}

func runRead(cfg *cli.Config, enc *json.Encoder) int {
	m, err := getAdapter(cfg).Read()
	if err != nil {
		return fail(err)
	}
	_ = enc.Encode(m)
	return 0
}

func runList(cfg *cli.Config, enc *json.Encoder) int {
	arr, err := getAdapter(cfg).List()
	if err != nil {
		return fail(err)
	}
	_ = enc.Encode(arr)
	return 0
}

func runSelect(cfg *cli.Config, enc *json.Encoder) int {
	m, err := getAdapter(cfg).Select()
	if err != nil {
		return fail(err)
	}
	if m == nil {
		return 0
	}
	_ = enc.Encode(m)
	return 0
}

func runUpdate(cfg *cli.Config, _ *json.Encoder) int {
	if err := getAdapter(cfg).Update(); err != nil {
		return fail(err)
	}
	return 0
}

func runLabel(cfg *cli.Config, _ *json.Encoder) int {
	if err := getAdapter(cfg).Label(); err != nil {
		return fail(err)
	}
	return 0
}

func runClose(cfg *cli.Config, _ *json.Encoder) int {
	if err := getAdapter(cfg).Close(); err != nil {
		return fail(err)
	}
	return 0
}

func runReopen(cfg *cli.Config, _ *json.Encoder) int {
	if err := getAdapter(cfg).Reopen(); err != nil {
		return fail(err)
	}
	return 0
}

func runVerifyAuth(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc.Encode(getAdapter(cfg).VerifyAuth())
	return 0
}

func runVerifyGit(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc.Encode(getAdapter(cfg).VerifyGit())
	return 0
}

func runVerifyRepo(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc.Encode(getAdapter(cfg).VerifyRepo())
	return 0
}

func runVerifyLabel(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc.Encode(getAdapter(cfg).VerifyLabel())
	return 0
}

func runVerifyAll(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc.Encode(getAdapter(cfg).VerifyAll())
	return 0
}

func runListRepos(cfg *cli.Config, enc *json.Encoder) int {
	repos, err := getAdapter(cfg).ListRepos()
	if err != nil {
		return fail(err)
	}
	_ = enc.Encode(repos)
	return 0
}

func runHarnessTask(cfg *cli.Config, _ *json.Encoder) int {
	if err := harness.RunTask(cfg); err != nil {
		return fail(err)
	}
	return 0
}

func runHarnessCheck(cfg *cli.Config, _ *json.Encoder) int {
	if err := harness.RunCheck(cfg, os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func execShell(shell string) int {
	cmd := exec.Command(shell)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		return 1
	}
	return 0
}
