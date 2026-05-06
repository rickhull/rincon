package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rickhull/rincon/internal/adapter"
	"github.com/rickhull/rincon/internal/auth"
	"github.com/rickhull/rincon/internal/calibration"
	"github.com/rickhull/rincon/internal/capabilities"
	"github.com/rickhull/rincon/internal/cli"
	"github.com/rickhull/rincon/internal/config"
	"github.com/rickhull/rincon/internal/diagnostics"
	"github.com/rickhull/rincon/internal/forge"
	"github.com/rickhull/rincon/internal/harness"
	"github.com/rickhull/rincon/internal/paths"
	"github.com/rickhull/rincon/internal/project"
	"github.com/rickhull/rincon/internal/provider"
	"github.com/rickhull/rincon/internal/queue"
	"github.com/rickhull/rincon/internal/readiness"
	"github.com/rickhull/rincon/internal/route"
	"github.com/rickhull/rincon/internal/state"
)

type actionHandler func(*cli.Config, *json.Encoder) int

var actionHandlers = map[cli.ActionName]actionHandler{
	cli.ActionTools:         runTools,
	cli.ActionStatus:        runStatus,
	cli.ActionDiagnostics:   runDiagnostics,
	cli.ActionCapabilities:  runCapabilities,
	cli.ActionForge:         runForge,
	cli.ActionEnableForge:   runEnableForge,
	cli.ActionDisableForge:  runDisableForge,
	cli.ActionDetectForge:   runDetectForge,
	cli.ActionInit:          runInit,
	cli.ActionInitForge:     runInitForge,
	cli.ActionUpdateForge:   runUpdateForge,
	cli.ActionMintToken:     runMintToken,
	cli.ActionShell:         runShell,
	cli.ActionSetupWizard:   runSetupWizard,
	cli.ActionEnsureSetup:   runEnsureSetup,
	cli.ActionStartOver:     runStartOver,
	cli.ActionCreate:        runCreate,
	cli.ActionComment:       runComment,
	cli.ActionRead:          runRead,
	cli.ActionList:          runList,
	cli.ActionSelect:        runSelect,
	cli.ActionUpdate:        runUpdate,
	cli.ActionLabel:         runLabel,
	cli.ActionCreateLabel:   runCreateLabel,
	cli.ActionClose:         runClose,
	cli.ActionReopen:        runReopen,
	cli.ActionVerifyAuth:    runVerifyAuth,
	cli.ActionVerifyGit:     runVerifyGit,
	cli.ActionVerifyRepo:    runVerifyRepo,
	cli.ActionVerifyLabel:   runVerifyLabel,
	cli.ActionVerifyAll:     runVerifyAll,
	cli.ActionReachability:  runReachability,
	cli.ActionListRepos:     runListRepos,
	cli.ActionRun:           runHarnessTask,
	cli.ActionRunCheck:      runHarnessCheck,
	cli.ActionTick:          runTick,
	cli.ActionTickReset:     runTickReset,
	cli.ActionDo:            runDo,
	cli.ActionProviders:     runProviders,
	cli.ActionModels:        runModels,
	cli.ActionModelsRefresh: runModelsRefresh,
	cli.ActionEnableGemini:  runEnableGemini,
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

	// "models refresh" → models_refresh
	if action == cli.ActionModels && len(rest) > 0 && rest[0] == "refresh" {
		action = cli.ActionModelsRefresh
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
	if err := applyProjectConfig(&cfg); err != nil {
		return fail(err)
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
		cli.ActionVerifyLabel, cli.ActionVerifyAll, cli.ActionListRepos, cli.ActionTick:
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
	var fatalErr *cli.FatalError
	if errors.As(err, &fatalErr) {
		switch fatalErr.Code {
		case cli.FatalBadArg:
			return 2
		case cli.FatalMissing:
			return 3
		case cli.FatalNotFound:
			return 4
		case cli.FatalUnsupported:
			return 5
		case cli.FatalUnavailable:
			return 6
		case cli.FatalBadResponse:
			return 7
		case cli.FatalEmptyOutput:
			return 8
		default:
			return 1
		}
	}
	return 1
}

func printTSV(w io.Writer, headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i := range headers {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			if len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	fmt.Fprintln(w, joinPaddedRow(headers, widths))
	for _, row := range rows {
		fmt.Fprintln(w, joinPaddedRow(row, widths))
	}
}

func joinPaddedRow(row []string, widths []int) string {
	out := make([]string, len(widths))
	for i := range widths {
		cell := ""
		if i < len(row) {
			cell = row[i]
		}
		out[i] = cell + strings.Repeat(" ", widths[i]-len(cell))
	}
	return strings.Join(out, "\t")
}

func applyProjectConfig(cfg *cli.Config) error {
	p, err := project.Discover(".")
	if err != nil {
		return cli.FatalBadArg.With(fmt.Sprintf("discovering project: %v", err))
	}
	cfg.ProjectRoot = p.Root
	cfg.ConfigPath = p.ConfigPath
	cfg.ConfigFound = p.ConfigFound
	cfg.GitRoot = p.GitRoot
	if cfg.RepoPath == "" && p.Root != "" {
		cfg.RepoPath = p.Root
	}
	if !p.ConfigFound {
		return nil
	}

	rc, err := config.Read(p.ConfigPath)
	if err != nil {
		return cli.FatalBadArg.With(fmt.Sprintf("reading %s: %v", p.ConfigPath, err))
	}
	cfg.RinconConfig = rc
	return applyConfigDefaults(cfg, rc, p.Root)
}

func applyConfigDefaults(cfg *cli.Config, rc *config.RinconConfig, root string) error {
	defaults := cli.DefaultConfig()
	if rc.Forge != nil {
		if cfg.Forge == "" && rc.Forge.Forge != "" {
			cfg.Forge = cli.ForgeKey(rc.Forge.Forge)
		}
		if cfg.Repo == "" && rc.Forge.Repo != "" {
			cfg.Repo = rc.Forge.Repo
		}
		if cfg.Host == "" && rc.Forge.Hostname != "" {
			cfg.Host = rc.Forge.Hostname
		}
		if cfg.CLI == "" && rc.Forge.CLI != "" {
			cfg.CLI = cli.CLIName(rc.Forge.CLI)
		}
		if cfg.Label == defaults.Label && rc.Forge.Label != "" {
			cfg.Label = rc.Forge.Label
		}
	}

	if rc.Issues != nil {
		if cfg.QueueSelector == "" && rc.Issues.Selector != "" {
			cfg.QueueSelector = rc.Issues.Selector
		}
		if cfg.Label == defaults.Label && rc.Issues.Label != "" {
			cfg.Label = rc.Issues.Label
		}
		if cfg.State == defaults.State && rc.Issues.State != "" {
			state, err := cli.ParseStateKind(rc.Issues.State)
			if err != nil {
				return err
			}
			cfg.State = state
		}
		if cfg.Limit == defaults.Limit && rc.Issues.Limit > 0 {
			cfg.Limit = rc.Issues.Limit
		}
	}
	return nil
}

func projectPath(root, path string) string {
	if path == "" || filepath.IsAbs(path) || root == "" {
		return path
	}
	return filepath.Join(root, path)
}

func runTools(_ *cli.Config, _ *json.Encoder) int {
	printTools(os.Stdout, readiness.ProbeTools(readiness.ToolNames), "not found")
	return 0
}

func printTools(w *os.File, tools map[string]readiness.ToolStatus, missingText string) {
	for _, name := range readiness.ToolNames {
		printTool(w, tools[name], missingText)
	}
}

func printTool(w *os.File, tool readiness.ToolStatus, missingText string) {
	if tool.Available {
		fmt.Fprintf(w, "%s: %s\n", tool.Name, tool.Path)
	} else {
		fmt.Fprintf(w, "%s: %s\n", tool.Name, missingText)
	}
}

// runStatus prints a one-screen readiness summary: harnesses on PATH,
// provider keys present, forge wiring, and capabilities by tier and
// state. With verbose=1, the full reachability matrix is appended.
//
// Aggregator only: this command does no new probes. It composes
// existing probe functions so a new operator can answer "am I set up?"
// without correlating four other actions.
func runStatus(cfg *cli.Config, _ *json.Encoder) int {
	snap := readiness.Local(cfg)

	fmt.Fprintln(os.Stdout, "Rincon Status")
	fmt.Fprintln(os.Stdout)

	printProjectStatus(os.Stdout, snap.Project)

	hOK, hMiss := snap.HarnessCounts()
	fmt.Fprintf(os.Stdout, "[harnesses]    %d/%d on PATH",
		len(hOK), len(capabilities.HarnessNames))
	if len(hMiss) > 0 {
		fmt.Fprintf(os.Stdout, " (missing: %s)", strings.Join(hMiss, ", "))
	}
	fmt.Fprintln(os.Stdout)

	keyOK, keyMiss := snap.ProviderKeyCounts()
	fmt.Fprintf(os.Stdout, "[provider keys] %d/%d set",
		len(keyOK), len(capabilities.ProviderKeys))
	if len(keyMiss) > 0 {
		fmt.Fprintf(os.Stdout, " (missing: %s)", strings.Join(keyMiss, ", "))
	}
	fmt.Fprintln(os.Stdout)

	printForgeStatus(os.Stdout, cfg)

	fmt.Fprintln(os.Stdout, "[capabilities]")
	printCapabilitySummary(os.Stdout, snap)

	if cfg.Verbose {
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "[reachability]")
		report, err := diagnostics.Reachability(cfg)
		if err != nil {
			fmt.Fprintf(os.Stdout, "  (reachability unavailable: %v)\n", err)
		} else {
			diagnostics.PrintReachability(os.Stdout, report)
		}
	}
	return 0
}

func printProjectStatus(w *os.File, project readiness.ProjectStatus) {
	if project.Root == "" {
		fmt.Fprintln(w, "[project]      not discovered")
		return
	}
	if project.ConfigFound {
		fmt.Fprintf(w, "[project]      %s (config: %s)\n", project.Root, project.ConfigPath)
		return
	}
	if project.GitRoot != "" {
		fmt.Fprintf(w, "[project]      %s (missing: %s)\n", project.Root, config.Filename)
		return
	}
	fmt.Fprintf(w, "[project]      %s (no git root, missing: %s)\n", project.Root, config.Filename)
}

func printForgeStatus(w *os.File, cfg *cli.Config) {
	if cfg.Forge == "" && cfg.Repo == "" && cfg.Host == "" && cfg.CLI == "" {
		fmt.Fprintln(w, "[forge]        not configured (run: rincon init_forge)")
		return
	}
	parts := []string{}
	if cfg.Forge != "" {
		parts = append(parts, cfg.Forge.String())
	}
	if cfg.Repo != "" {
		parts = append(parts, "repo="+cfg.Repo)
	}
	if cfg.Host != "" {
		parts = append(parts, "host="+cfg.Host)
	}
	if cfg.CLI != "" {
		parts = append(parts, "cli="+cfg.CLI.String())
	}
	fmt.Fprintf(w, "[forge]        %s\n", strings.Join(parts, " "))
}

func printCapabilitySummary(w *os.File, snap readiness.Snapshot) {
	for _, t := range []capabilities.Tier{capabilities.TierA, capabilities.TierB, capabilities.TierC} {
		c := snap.CapabilityByTier[t]
		var bits []string
		if c.Runnable > 0 {
			bits = append(bits, fmt.Sprintf("%d runnable", c.Runnable))
		}
		if c.NoHarness > 0 {
			bits = append(bits, fmt.Sprintf("%d no_harness", c.NoHarness))
		}
		if c.Planned > 0 {
			bits = append(bits, fmt.Sprintf("%d planned", c.Planned))
		}
		if c.Broken > 0 {
			bits = append(bits, fmt.Sprintf("%d broken", c.Broken))
		}
		if len(bits) == 0 {
			bits = []string{"none"}
		}
		fmt.Fprintf(w, "  Tier %s: %s\n", t, strings.Join(bits, ", "))
	}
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

func runInit(_ *cli.Config, _ *json.Encoder) int {
	root := "."
	p, err := project.Discover(".")
	if err != nil {
		return fail(err)
	}
	if p.GitRoot != "" {
		root = p.GitRoot
	} else if p.Root != "" {
		root = p.Root
	}

	cfgPath := filepath.Join(root, config.Filename)
	if fileExists(cfgPath) {
		fmt.Fprintf(os.Stdout, "exists %s\n", cfgPath)
	} else {
		var forgeCfg *config.ForgeConfig
		if candidates, err := diagnostics.DetectForge(); err == nil && len(candidates) > 0 {
			sel := diagnostics.SelectForge(candidates)
			forgeCfg = &config.ForgeConfig{
				Forge: string(sel.Forge.Key),
				Repo:  sel.Repo,
			}
		}
		if err := os.WriteFile(cfgPath, []byte(initialConfigTOML(forgeCfg)), 0644); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stdout, "created %s\n", cfgPath)
	}

	outcomesDir := paths.ProjectOutcomeDir(root)
	if err := paths.EnsureDir(outcomesDir, 0755); err != nil {
		return fail(err)
	}
	fmt.Fprintf(os.Stdout, "ensured %s\n", outcomesDir)

	instructionsPath := filepath.Join(root, "RINCON.md")
	if fileExists(instructionsPath) {
		fmt.Fprintf(os.Stdout, "exists %s\n", instructionsPath)
	} else {
		if err := os.WriteFile(instructionsPath, []byte(defaultRinconMD()), 0644); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stdout, "created %s\n", instructionsPath)
	}
	return 0
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func defaultRinconMD() string {
	return `# Rincon Instructions

## Project Context

Describe what this repository does and what an agent should know before
changing it.

## Workflow

Describe how Rincon should interpret labeled issues, roadmap items, or
scheduled capabilities.

## Validation

List test, lint, build, or manual verification commands.

## Guardrails

Describe files, subsystems, or changes that need human review first.

## Reporting

Describe what useful issue comments, PR bodies, and summaries should include.
`
}

func initialConfigTOML(forgeCfg *config.ForgeConfig) string {
	var b strings.Builder
	if forgeCfg != nil {
		b.WriteString("[forge]\n")
		fmt.Fprintf(&b, "forge = %q\n", forgeCfg.Forge)
		fmt.Fprintf(&b, "repo = %q\n\n", forgeCfg.Repo)
	}
	b.WriteString(`[issues]
selector = "oldest-labeled"
state = "open"
limit = 20
label = "rincon"

[tick.triage-issue]
capability = "triage_issue"
alias = "default"
enabled = true
order = 1
`)
	return b.String()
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

func runCapabilities(cfg *cli.Config, _ *json.Encoder) int {
	status := capabilities.Probe()

	// If a capability pattern is provided, show detailed info for matching capabilities.
	if cfg.CapabilityPattern != "" {
		if !capabilities.DetailFormat(os.Stdout, cfg.CapabilityPattern, status) {
			fmt.Fprintf(os.Stderr, "rincon: no capabilities match pattern: %s\n", cfg.CapabilityPattern)
			return 1
		}
		return 0
	}

	// Otherwise, show the full capabilities report.
	capabilities.PrintReport(os.Stdout, status)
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
	_ = enc
	adapter.PrintAuthReport(os.Stdout, getAdapter(cfg).VerifyAuth())
	return 0
}

func runVerifyGit(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc
	adapter.PrintGitReport(os.Stdout, getAdapter(cfg).VerifyGit())
	return 0
}

func runVerifyRepo(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc
	adapter.PrintRepoReport(os.Stdout, getAdapter(cfg).VerifyRepo())
	return 0
}

func runCreateLabel(cfg *cli.Config, _ *json.Encoder) int {
	if err := getAdapter(cfg).CreateLabel(); err != nil {
		return fail(err)
	}
	return 0
}

func runVerifyLabel(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc
	adapter.PrintLabelReport(os.Stdout, getAdapter(cfg).VerifyLabel())
	return 0
}

func runVerifyAll(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc
	adapter.PrintVerifyAllReport(os.Stdout, getAdapter(cfg).VerifyAll())
	return 0
}

func runReachability(cfg *cli.Config, enc *json.Encoder) int {
	_ = enc
	report, err := diagnostics.Reachability(cfg)
	if err != nil {
		return fail(err)
	}
	diagnostics.PrintReachability(os.Stdout, report)
	return 0
}

func runTick(cfg *cli.Config, _ *json.Encoder) int {
	rc, ok := cfg.RinconConfig.(*config.RinconConfig)
	if !ok {
		return fail(cli.FatalUnavailable.With("missing or invalid rincon config"))
	}
	slots := route.SlotByOrder(rc)

	if cfg.DryRun == 1 {
		for _, slot := range slots {
			fmt.Fprintf(os.Stdout, "tick: slot %s via alias %s\n", slot.Capability, slot.Alias)
		}
		return 0
	}

	unlock, err := state.TryLock(cfg.ProjectRoot)
	if err != nil {
		return fail(err)
	}
	defer unlock()

	st, err := state.Load(cfg.ProjectRoot)
	if err != nil {
		return fail(err)
	}

	for _, slot := range slots {
		item, err := selectForSlot(cfg, slot, st)
		if err != nil {
			return fail(err)
		}
		if item == nil {
			continue
		}

		runCfg := *cfg
		runCfg.Capability = slot.Capability
		runCfg.Artifact = item.Artifact
		runCfg.ID = item.ID
		runCfg.WorkItemID = item.Source + ":" + item.ID
		if item.Source == queue.SourceRandomFile {
			runCfg.File = item.ID
		}
		if runCfg.OutcomeDir == "" {
			runCfg.OutcomeDir = paths.ProjectOutcomeDir(runCfg.ProjectRoot)
		}

		res, err := route.ResolveAliasForSlot(slot, rc, runCfg.RepoPath)
		if err != nil {
			return fail(fmt.Errorf("alias resolution for %q: %w", slot.Alias, err))
		}
		runCfg.Harness = res.HarnessName

		artifactLabel := runCfg.Artifact.String()
		artifactID := runCfg.ID
		if item.Source == "scheduled" {
			artifactLabel = "scheduled"
			artifactID = "-"
		}
		if item.Source == queue.SourceRandomFile {
			artifactLabel = "file"
			artifactID = item.ID
		}
		fmt.Fprintf(os.Stdout, "tick: running %s for %s #%s (%s)\n", runCfg.Capability, artifactLabel, artifactID, res.Summary())
		pred := buildTickPrediction(&runCfg)
		if pred != nil {
			fmt.Fprintf(os.Stdout, "tick: prediction %d tokens (%s, %s, n=%d)\n",
				pred.Value, pred.Confidence, pred.ContextRequired, pred.SampleCount)
		}
		outcome, err := harness.RunDoCalibrated(&runCfg, os.Stdout, pred)
		if outcome != nil && outcome.OutcomeSummary != nil {
			appendCalibrationSample(&runCfg, outcome)
		}
		status := "success"
		if err != nil {
			status = "error"
		}
		recordErr := state.Record(runCfg.ProjectRoot, state.TickRecord{
			Status:     status,
			Source:     item.Source,
			Capability: slot.Capability,
			Artifact:   runCfg.Artifact.String(),
			ID:         runCfg.ID,
			URL:        item.URL,
			Title:      item.Title,
			Error:      errorString(err),
		})
		if recordErr != nil {
			return fail(recordErr)
		}
		if status == "success" {
			if item.Source == queue.SourceForgeIssue && item.ID != "" {
				_ = state.MarkProcessed(runCfg.ProjectRoot, item.Source, item.ID)
			}
			if item.Source == queue.SourceRandomFile && item.ID != "" {
				_ = state.MarkProcessed(runCfg.ProjectRoot, "file", item.ID)
			}
			_ = state.MarkRun(runCfg.ProjectRoot, slot.Capability)
		}
		if err != nil {
			return fail(err)
		}
		return 0
	}

	fmt.Fprintln(os.Stdout, "tick: no work item selected")
	if err := state.Record(cfg.ProjectRoot, state.TickRecord{Status: "no_work"}); err != nil {
		return fail(err)
	}
	return 0
}

func selectForSlot(cfg *cli.Config, slot *config.TickSlotConfig, st *state.State) (*queue.WorkItem, error) {
	entry, ok := capabilities.FindEntry(slot.Capability)
	if !ok {
		return nil, nil
	}
	switch entry.Input {
	case capabilities.InputArtifact:
		return queue.SelectNext(cfg, st.Processed)
	case capabilities.InputFile:
		if !st.IsCapabilityDue(slot.Capability, slot.Interval) {
			return nil, nil
		}
		return queue.SelectRandomFile(cfg.RepoPath, st, slot.ReprocessAfter)
	case capabilities.InputNone, capabilities.InputFiles, capabilities.InputDiff:
		if !st.IsCapabilityDue(slot.Capability, slot.Interval) {
			return nil, nil
		}
		return &queue.WorkItem{
			Source:     "scheduled",
			Capability: slot.Capability,
		}, nil
	default:
		return nil, nil
	}
}

func runTickReset(cfg *cli.Config, _ *json.Encoder) int {
	if cfg.Capability != "" {
		if err := state.ResetCapability(cfg.ProjectRoot, cfg.Capability); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stdout, "reset last-run for %s\n", cfg.Capability)
		return 0
	}
	if err := state.ResetAll(cfg.ProjectRoot); err != nil {
		return fail(err)
	}
	fmt.Fprintln(os.Stdout, "reset all processed and last-run state")
	return 0
}

// buildTickPrediction loads calibration state and returns a prediction
// for the selected capability, falling back to the heuristic prior when
// no local samples exist. Returns nil if the capability is unknown.
func buildTickPrediction(cfg *cli.Config) *calibration.Prediction {
	entry, ok := capabilities.FindEntry(cfg.Capability)
	if !ok {
		return nil
	}
	prior := calibration.PriorTokens(entry)
	store, err := calibration.LoadStore(cfg.ProjectRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rincon: calibration load: %v\n", err)
		p := calibration.Prediction{
			Metric: "total_tokens", Value: prior,
			Confidence: calibration.ConfidencePrior, Source: "prior",
			ContextRequired: calibration.HardBandLabel(prior),
		}
		enrichPredictionFromCatalog(&p, cfg, entry)
		return &p
	}
	key := calibration.BucketKey(cfg.Capability, cfg.Harness, string(entry.Input), p90BandKey(prior))
	pred := store.Predict(key, prior)
	enrichPredictionFromCatalog(&pred, cfg, entry)
	return &pred
}

func enrichPredictionFromCatalog(pred *calibration.Prediction, cfg *cli.Config, entry capabilities.Entry) {
	if pred == nil || cfg == nil {
		return
	}
	preferred := cfg.Harness
	if preferred == "" {
		status := capabilities.Probe()
		_, _, preferred = capabilities.ResolveEntry(entry, status)
	}
	if preferred == "" {
		return
	}
	repoPath := cfg.RepoPath
	if repoPath == "" {
		repoPath = cfg.ProjectRoot
	}
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}
	hc, err := harness.ResolveHarness(preferred, repoPath)
	if err != nil {
		return
	}
	route := harness.ResolveRoute(hc, cfg)
	if route.Provider == "" || route.Model == "" {
		return
	}
	cm, ok := provider.LookupModel(route.Provider, route.Model)
	if !ok {
		return
	}
	pred.ContextWindow = cm.ContextWindow
	if cm.CostInput > 0 || cm.CostOutput > 0 {
		pred.EstimatedUSD = calibration.EstimateUSD(pred.Value, cm.CostInput, cm.CostOutput)
	}
}

// p90BandKey gives the bucket a coarse scope-band tag so two runs of the
// same capability at very different sizes don't pool. Uses the prior's
// own band — input-size bands beyond that are a future refinement.
func p90BandKey(prior int) string {
	return calibration.HardBandLabel(prior)
}

func appendCalibrationSample(cfg *cli.Config, outcome *harness.Outcome) {
	if outcome.OutcomeSummary == nil || outcome.OutcomeSummary.Observed <= 0 {
		return
	}
	entry, ok := capabilities.FindEntry(outcome.Capability)
	if !ok {
		return
	}
	prior := calibration.PriorTokens(entry)
	key := calibration.BucketKey(outcome.Capability, outcome.Harness, string(outcome.InputKind), p90BandKey(prior))
	store, err := calibration.LoadStore(cfg.ProjectRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rincon: calibration load: %v\n", err)
		return
	}
	store.Append(key, outcome.OutcomeSummary.Observed)
	if err := store.Save(cfg.ProjectRoot); err != nil {
		fmt.Fprintf(os.Stderr, "rincon: calibration save: %v\n", err)
	}
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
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

func runProviders(cfg *cli.Config, _ *json.Encoder) int {
	items := provider.All()
	if selector := catalogSelector(cfg); selector != "" {
		if p, ok := provider.ResolveKey(selector); ok {
			items = []provider.Provider{p}
		} else {
			items = nil
		}
	}
	if len(items) == 1 {
		printProviderDetail(items[0])
		return 0
	}
	rows := make([]catalogRow, 0, len(items))
	for _, item := range items {
		models := provider.AllModels(item.Key)
		rows = append(rows, catalogRow{
			Key:      item.Key,
			URL:      item.APIBase,
			Models:   len(models),
			Families: countFamilies(models),
			FreeMod:  len(provider.FilterModelsFree(models)),
			KeyEnv:   item.KeyEnv,
		})
	}
	return printCatalogRows(cfg, rows)
}

func printProviderDetail(item provider.Provider) {
	fmt.Fprintf(os.Stdout, "%s.api_base=%s\n", item.Key, item.APIBase)
	if item.DefaultModel != "" {
		fmt.Fprintf(os.Stdout, "%s.default_model=%s\n", item.Key, item.DefaultModel)
	}
	if item.KeyEnv != "" {
		fmt.Fprintf(os.Stdout, "%s.key_env=%s\n", item.Key, item.KeyEnv)
	}
	if item.AuthStyle != "" {
		fmt.Fprintf(os.Stdout, "%s.auth_style=%s\n", item.Key, item.AuthStyle)
	}
}

type catalogRow struct {
	Key      string `json:"key"`
	URL      string `json:"url"`
	Models   int    `json:"models"`
	Families int    `json:"families"`
	FreeMod  int    `json:"freemod"`
	KeyEnv   string `json:"key_env,omitempty"`
}

func catalogSelector(cfg *cli.Config) string {
	if cfg.Explicit["provider"] {
		return cfg.Provider
	}
	return cfg.Filter
}

func printCatalogRows(cfg *cli.Config, rows []catalogRow) int {
	if cfg.Format == "json" {
		if err := json.NewEncoder(os.Stdout).Encode(rows); err != nil {
			return fail(err)
		}
		return 0
	}
	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		tableRows = append(tableRows, []string{
			row.Key,
			fmt.Sprintf("%d", row.Families),
			fmt.Sprintf("%d", row.Models),
			fmt.Sprintf("%d", row.FreeMod),
			row.KeyEnv,
			row.URL,
		})
	}
	printTSV(os.Stdout, []string{"key", "fams", "models", "freemod", "env", "url"}, tableRows)
	return 0
}

func countFamilies(models []provider.Model) int {
	seen := make(map[string]struct{}, len(models))
	for _, m := range models {
		if m.Family != "" {
			seen[m.Family] = struct{}{}
		}
	}
	return len(seen)
}

func runModels(cfg *cli.Config, _ *json.Encoder) int {
	if cfg.Provider != "" {
		meta, ok := provider.ResolveKey(cfg.Provider)
		if !ok {
			fmt.Fprintf(os.Stderr, "rincon: unknown provider: %s\n", cfg.Provider)
			return 1
		}
		models := filteredProviderModels(meta, cfg)
		if cfg.Format == "json" {
			if err := json.NewEncoder(os.Stdout).Encode(models); err != nil {
				return fail(err)
			}
			return 0
		}
		printModelRows(models)
		return 0
	}
	for _, meta := range provider.All() {
		label := "models"
		if cfg.Free == 1 {
			label = "free"
		}
		models := filteredProviderModels(meta, cfg)
		count := len(models)
		fmt.Fprintf(os.Stdout, "%s: %d %s\n", meta.Key, count, label)
	}
	return 0
}

func filteredProviderModels(meta provider.Provider, cfg *cli.Config) []provider.Model {
	models := provider.AllModels(meta.Key)
	if cfg.Omit != "none" {
		models = provider.FilterModelsDefault(models)
	}
	if cfg.Free == 1 {
		models = provider.FilterModelsFree(models)
	}
	models = provider.FilterModelsByFamily(cfg.Family, models)
	return provider.FilterModelsByMatch(cfg.Match, models)
}

func printModelRows(models []provider.Model) {
	rows := make([][]string, 0, len(models))
	for _, m := range models {
		cost := formatCost(m.CostInput, m.CostOutput)
		rows = append(rows, []string{
			m.ID,
			fmt.Sprintf("%d", m.ContextWindow/1024),
			fmt.Sprintf("%d", m.MaxOutput/1024),
			boolMark(m.Reasoning),
			boolMark(m.InputImage),
			cost,
		})
	}
	printTSV(os.Stdout, []string{"id", "ctx_k", "out_k", "reason", "img", "cost"}, rows)
}

func formatCost(in, out float64) string {
	if in == 0 && out == 0 {
		return "free"
	}
	if out == 0 {
		return fmt.Sprintf("$%.2f", in)
	}
	return fmt.Sprintf("$%.2f/$%.2f", in, out)
}

func boolMark(b bool) string {
	if b {
		return "Y"
	}
	return ""
}

func runModelsRefresh(cfg *cli.Config, _ *json.Encoder) int {
	keys := []string{}
	if cfg.Filter != "" {
		meta, ok := provider.ResolveKey(cfg.Filter)
		if !ok {
			fmt.Fprintf(os.Stderr, "rincon: unknown provider: %s\n", cfg.Filter)
			return 1
		}
		keys = []string{meta.Key}
	} else {
		all := provider.All()
		for _, m := range all {
			keys = append(keys, m.Key)
		}
	}
	failures := 0
	for _, k := range keys {
		cache, err := provider.FetchModels(k)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  %s: %v\n", k, err)
			failures++
			continue
		}
		fmt.Fprintf(os.Stdout, "  %s: %d models\n", k, len(cache.Models))
	}
	if failures > 0 && cfg.Filter != "" {
		return 1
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
