package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/rickhull/rincon/internal/adapter"
	"github.com/rickhull/rincon/internal/auth"
	"github.com/rickhull/rincon/internal/capabilities"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
	"github.com/rickhull/rincon/internal/diagnostics"
	"github.com/rickhull/rincon/internal/forge"
	"github.com/rickhull/rincon/internal/harness"
)

type actionHandler func(*cli.Config, *json.Encoder) int

var actionHandlers = map[cli.ActionName]actionHandler{
	cli.ActionTools:        runTools,
	cli.ActionDiagnostics:  runDiagnostics,
	cli.ActionCapabilities: runCapabilities,
	cli.ActionForge:         runForge,
	cli.ActionEnableForge:  runEnableForge,
	cli.ActionDisableForge: runDisableForge,
	cli.ActionDetectForge:  runDetectForge,
	cli.ActionInitForge:    runInitForge,
	cli.ActionUpdateForge:  runUpdateForge,
	cli.ActionMintToken:   runMintToken,
	cli.ActionShell:       runShell,
	cli.ActionSetupWizard: runSetupWizard,
	cli.ActionEnsureSetup: runEnsureSetup,
	cli.ActionStartOver:   runStartOver,
	cli.ActionCreate:      runCreate,
	cli.ActionComment:     runComment,
	cli.ActionRead:        runRead,
	cli.ActionList:        runList,
	cli.ActionSelect:      runSelect,
	cli.ActionUpdate:      runUpdate,
	cli.ActionLabel:       runLabel,
	cli.ActionCreateLabel: runCreateLabel,
	cli.ActionClose:       runClose,
	cli.ActionReopen:      runReopen,
	cli.ActionVerifyAuth:  runVerifyAuth,
	cli.ActionVerifyGit:   runVerifyGit,
	cli.ActionVerifyRepo:  runVerifyRepo,
	cli.ActionVerifyLabel: runVerifyLabel,
	cli.ActionVerifyAll:   runVerifyAll,
	cli.ActionListRepos:   runListRepos,
	cli.ActionRun:          runHarnessTask,
	cli.ActionRunCheck:     runHarnessCheck,
	cli.ActionDo:           runDo,
	cli.ActionEnableGemini: runEnableGemini,
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(cli.Usage())
		return 0
	}

	action := cli.ActionName(args[0])
	rest := args[1:]

	// "run check" → run_check
	if action == cli.ActionRun && len(rest) > 0 && rest[0] == "check" {
		action = cli.ActionRunCheck
		rest = rest[1:]
	}

	if action == "" {
		return 0
	}
	if action == cli.ActionToken {
		return runToken(rest)
	}

	_, cfg, err := cli.ParseArgs(append([]string{string(action)}, rest...))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if !cli.IsWord(string(action)) {
		fmt.Fprintf(os.Stderr, "rincon: %s: action=%s\n", cli.FatalBadArg, action)
		return 1
	}

	handler, ok := actionHandlers[action]
	if !ok {
		fmt.Fprintf(os.Stderr, "rincon: %s: action=%s\n", cli.FatalUnsupported, action)
		return 1
	}
	if shouldResolveForgeDefaults(action) {
		if err := forge.ResolveDefaults(&cfg); err != nil {
			return fail(err)
		}
	}

	return handler(&cfg, json.NewEncoder(os.Stdout))
}

func shouldResolveForgeDefaults(action cli.ActionName) bool {
	switch action {
	case cli.ActionCreate, cli.ActionComment, cli.ActionRead, cli.ActionList, cli.ActionSelect,
		cli.ActionUpdate, cli.ActionLabel, cli.ActionCreateLabel, cli.ActionClose, cli.ActionReopen,
		cli.ActionVerifyAuth, cli.ActionVerifyGit, cli.ActionVerifyRepo,
		cli.ActionVerifyLabel, cli.ActionVerifyAll, cli.ActionListRepos:
		return true
	default:
		return false
	}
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

func runForge(cfg *cli.Config, _ *json.Encoder) int {
	items, err := filterForges(cfg)
	if err != nil {
		return fail(err)
	}

	if cfg.Forge != "" {
		if len(items) == 0 {
			fmt.Fprintf(os.Stderr, "rincon: unknown forge: %s\n", cfg.Forge)
			return 1
		}
		printForgeDetail(items[0])
		return 0
	}

	for _, item := range items {
		cliName := string(item.CLI)
		if cliName == "" {
			cliName = "-"
		}
		fmt.Fprintf(os.Stdout, "%s: %s (%s)\n", item.Key, item.Hostname, cliName)
	}
	return 0
}

func filterForges(cfg *cli.Config) ([]forge.Metadata, error) {
	items, err := forge.All()
	if err != nil {
		return nil, err
	}

	var enabledSet map[string]bool
	if cfg.Filter == "enabled" {
		enabled, _ := forge.Enabled()
		enabledSet = make(map[string]bool, len(enabled))
		for _, k := range enabled {
			enabledSet[k] = true
		}
	}

	var filtered []forge.Metadata
	for _, item := range items {
		if cfg.Forge != "" && item.Key != cfg.Forge {
			continue
		}
		if cfg.CLI != "" && item.CLI != cfg.CLI {
			continue
		}
		if cfg.Host != "" && item.Hostname != cfg.Host {
			continue
		}
		if enabledSet != nil && !enabledSet[string(item.Key)] {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered, nil
}

func printForgeDetail(item forge.Metadata) {
	fmt.Fprintf(os.Stdout, "%s.hostname=%s\n", item.Key, item.Hostname)
	if item.Name != "" {
		fmt.Fprintf(os.Stdout, "%s.name=%s\n", item.Key, item.Name)
	}
	if item.CLI != "" {
		fmt.Fprintf(os.Stdout, "%s.cli=%s\n", item.Key, item.CLI)
	}
}

func runDetectForge(_ *cli.Config, _ *json.Encoder) int {
	candidates, err := diagnostics.DetectForge()
	if err != nil {
		return fail(err)
	}
	switch len(candidates) {
	case 0:
		fmt.Fprintln(os.Stderr, "rincon: no known forge found in git remotes")
		return 1
	case 1:
		fmt.Fprintln(os.Stdout, "detected (unambiguous):")
	default:
		fmt.Fprintf(os.Stdout, "detected (%d candidates, selected by priority):\n", len(candidates))
	}
	sel := diagnostics.SelectForge(candidates)
	fmt.Fprintf(os.Stdout, "  remote:   %s\n", sel.Remote)
	fmt.Fprintf(os.Stdout, "  url:      %s\n", sel.URL)
	fmt.Fprintf(os.Stdout, "  forge:    %s\n", sel.Forge.Key)
	fmt.Fprintf(os.Stdout, "  repo:     %s\n", sel.Repo)
	fmt.Fprintln(os.Stdout, "")
	fmt.Fprintln(os.Stdout, "proposed [forge] for .rincon.toml:")
	fmt.Fprintf(os.Stdout, "  forge = %q\n", sel.Forge.Key)
	fmt.Fprintf(os.Stdout, "  repo  = %q\n", sel.Repo)
	return 0
}

func runInitForge(_ *cli.Config, _ *json.Encoder) int {
	candidates, err := diagnostics.DetectForge()
	if err != nil {
		return fail(err)
	}
	if len(candidates) == 0 {
		fmt.Fprintln(os.Stderr, "rincon: no known forge found in git remotes; use update_forge to set manually")
		return 1
	}
	sel := diagnostics.SelectForge(candidates)

	cfg, err := config.Read(config.Filename)
	if err != nil {
		return fail(err)
	}
	if cfg.Forge == nil {
		cfg.Forge = &config.ForgeConfig{}
	}
	cfg.Forge.Forge = string(sel.Forge.Key)
	cfg.Forge.Repo = sel.Repo

	if err := config.Write(config.Filename, cfg); err != nil {
		return fail(err)
	}
	fmt.Fprintf(os.Stdout, "wrote [forge] to %s\n", config.Filename)
	fmt.Fprintf(os.Stdout, "  forge = %q\n", cfg.Forge.Forge)
	fmt.Fprintf(os.Stdout, "  repo  = %q\n", cfg.Forge.Repo)
	return 0
}

func runUpdateForge(cfg *cli.Config, _ *json.Encoder) int {
	rcfg, err := config.Read(config.Filename)
	if err != nil {
		return fail(err)
	}
	if rcfg.Forge == nil {
		rcfg.Forge = &config.ForgeConfig{}
	}
	if cfg.Forge != "" {
		rcfg.Forge.Forge = string(cfg.Forge)
	}
	if cfg.Host != "" {
		rcfg.Forge.Hostname = cfg.Host
	}
	if cfg.CLI != "" {
		rcfg.Forge.CLI = string(cfg.CLI)
	}
	if cfg.Repo != "" {
		rcfg.Forge.Repo = cfg.Repo
	}
	if cfg.Label != "" {
		rcfg.Forge.Label = cfg.Label
	}
	if err := config.Write(config.Filename, rcfg); err != nil {
		return fail(err)
	}
	fmt.Fprintf(os.Stdout, "updated [forge] in %s\n", config.Filename)
	return 0
}

func runEnableForge(cfg *cli.Config, _ *json.Encoder) int {
	if cfg.Forge == "" {
		fmt.Fprintln(os.Stderr, "rincon: forge= required for enable_forge")
		return 1
	}
	if err := forge.Enable(string(cfg.Forge)); err != nil {
		return fail(err)
	}
	return 0
}

func runDisableForge(cfg *cli.Config, _ *json.Encoder) int {
	if cfg.Forge == "" {
		fmt.Fprintln(os.Stderr, "rincon: forge= required for disable_forge")
		return 1
	}
	if err := forge.Disable(string(cfg.Forge)); err != nil {
		return fail(err)
	}
	return 0
}

func runDiagnostics(cfg *cli.Config, _ *json.Encoder) int {
	diagnostics.PrintDiagnostics(os.Stdout, cfg)
	return 0
}

func runCapabilities(_ *cli.Config, _ *json.Encoder) int {
	capabilities.PrintReport(os.Stdout, capabilities.Probe())
	return 0
}

func runMintToken(cfg *cli.Config, _ *json.Encoder) int {
	if cfg.CLI != "" && cfg.CLI != cli.CLIGitHub {
		return fail(fmt.Errorf("mint_token requires cli=gh"))
	}
	token, err := auth.MintToken(cfg.Repo)
	if err != nil {
		return fail(err)
	}
	fmt.Println(token)
	return 0
}

// runToken handles `rincon token forge=<forge> value=<token>` or `rincon token cli=<cli> value=<token>`.
func runToken(args []string) int {
	_, cfg, err := cli.ParseArgs(append([]string{string(cli.ActionToken)}, args...))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	var forgeKey string
	if cfg.Forge != "" {
		forgeKey = cfg.Forge.String()
	} else if cfg.CLI != "" {
		// Look up forge by CLI name
		keys, err := forge.KeysByField(forge.FieldCLI, cfg.CLI.String())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if len(keys) == 0 {
			fmt.Fprintf(os.Stderr, "no forge found for cli=%s\n", cfg.CLI.String())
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

func runShell(cfg *cli.Config, _ *json.Encoder) int {
	if cfg.CLI != "" && cfg.CLI != cli.CLIGitHub {
		return fail(fmt.Errorf("shell requires cli=gh"))
	}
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

func runCreateLabel(cfg *cli.Config, _ *json.Encoder) int {
	if err := getAdapter(cfg).CreateLabel(); err != nil {
		return fail(err)
	}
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

func runDo(cfg *cli.Config, _ *json.Encoder) int {
	if err := harness.RunDo(cfg, os.Stdout); err != nil {
		return fail(err)
	}
	return 0
}

func runEnableGemini(cfg *cli.Config, _ *json.Encoder) int {
	repoPath := cfg.RepoPath
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}
	if err := harness.EnableGemini(repoPath, os.Stdout); err != nil {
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
