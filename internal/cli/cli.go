package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	// Forge/route
	Forge    ForgeKey
	Host     string
	CLI      CLIName
	Artifact ArtifactKind

	// Artifact operations
	Repo, Title, Body, CommentBody string
	BaseBranch                     string
	HeadBranch                     string
	State                          StateKind
	Limit                          int
	ID                             string
	DryRun                         int
	Label                          string
	Marker, Add, Remove            string

	// Auth
	Value string

	// Query filters
	Filter string
	Free   int
	Family string
	Match  string
	Omit   string
	Format string
	// Harness
	Task              string
	Harness           string
	Provider          string
	Model             string
	Mode              RunMode
	Timeout           int
	WorkItemID        string
	RepoPath          string
	OutcomeDir        string
	ReachabilityLevel string
	QueueSelector     string

	// Capability execution (`rincon do`)
	Capability string
	File       string
	Files      string
	DiffBase   string
	DiffHead   string

	// Capability queries (`rincon capabilities`)
	CapabilityPattern string

	// Operator surface
	Verbose     bool
	ProjectRoot string
	ConfigPath  string
	ConfigFound bool
	GitRoot     string
	Explicit    map[string]bool

	// Resolved from .rincon.toml by applyProjectConfig. Not set by CLI args.
	RinconConfig any // *config.RinconConfig
}

func DefaultConfig() Config {
	return Config{
		Artifact:          ArtifactPullRequest,
		BaseBranch:        "main",
		State:             StateOpen,
		Limit:             20,
		DryRun:            0,
		Label:             "rincon",
		Task:              "task_cwd_list.txt",
		Model:             "",
		Mode:              ModeDev,
		Timeout:           900,
		OutcomeDir:        "",
		ReachabilityLevel: "network",
	}
}

func Usage() string {
	return `usage: rincon <action> [key=value ...]

quick start:
  rincon tools
  rincon diagnostics
  rincon verify_auth host=github.com
  rincon reachability forge=github
  rincon forge

actions:
  local checks (no args):
    tools                           check available CLI tools
    status                          summarize harness, key, forge, and capability readiness
    diagnostics                     print environment diagnostics

  forge queries and management:
    forge                           list known forges
    init                            initialize repo-local Rincon config
    enable_forge                    enable a forge
    disable_forge                   disable a forge

  app registration and installation:
    start_over                      wipe config and start fresh
    setup_wizard                    interactive setup
    ensure_setup                    verify or repair setup
    mint_token                      mint a GitHub App installation token (requires cli=gh)
    token                           store a forge token (currently cli=glab only)
    shell                           spawn subshell with GH_TOKEN set (requires cli=gh)

  operations (all require route selector: forge=... or host=... or cli=...):
    list_repos                      list accessible repositories
    list                            list artifacts
    create                          create an artifact
    comment                         add a comment
    read                            read an artifact
    update                          update an artifact
    label                           manage labels
    close                           close an artifact
    reopen                          reopen an artifact
    select                          find an artifact by label/state

  verification (all require route selector):
    verify_auth                     check CLI authentication
    verify_git                      check local git state
    verify_repo                     check repository access
    verify_label                    check label exists
    verify_all                      run all verification checks
    reachability                    probe forge API reachability

  harness:
    run                             run a bounded agent task
    run check                       probe the agent backend
    do                              run a capability (e.g. do name=review_file file=...)
    capabilities                    query capabilities (e.g. capabilities cap=triage_issue)
    tick                            select and run the next configured work item
    tick_reset                      clear processed/last-run state (name=X for one capability)
    providers                       list known providers
    models                          list embedded provider model catalog (provider=KEY for one; free=true; family=NAME; match=SUBSTR; omit=default|none)
    models refresh                  fetch live /models for all providers (filter=KEY for one); cache at ~/.cache/rincon/models/
    enable_gemini                   configure .gemini/settings.json for headless use

  key=value parameters (RINCON_* env vars set defaults):
    repo=OWNER/REPO     repository
    artifact=KIND       issue or pull_request (default: pull_request)
    forge=KEY           forge key (e.g. github)
    host=HOST           forge hostname
    cli=NAME            CLI name: gh, glab, fj, tea
    state=STATE         open, closed, or all (default: open)
    label=NAME          label name (default: rincon)
    marker=TEXT         backlog marker format
    title=TEXT          artifact title
    body=TEXT           artifact body
    comment_body=TEXT   comment body
    id=ID               artifact number
    head_branch=NAME    PR head branch
    base_branch=NAME    PR base branch (default: main)
    dry_run=1           show what would run without executing
    filter=NAME         query filter (e.g. enabled)
    format=NAME         output format for catalog views: table or json
    add=TEXT            label to add
    remove=TEXT         label to remove
    limit=N             max results for list (default: 20)
    task=FILE           task prompt file  (default: task_cwd_list.txt)
    provider=KEY        override provider or filter providers by key
    model=NAME          override model for pi/opencode/llm
                        (default: qwen/qwen3-coder:free)
    mode=NAME           dev, run, or research (default: dev)
    timeout=SECONDS     hard timeout      (default: 900)
    level=NAME          reachability level: network, auth, model (default: network)
    work_item_id=ID     optional work item identifier
    repo_path=PATH      local repo path   (default: current directory)
    outcome_dir=PATH    outcome output directory (default: XDG_DATA_HOME/rincon/projects/<hash>/outcomes)
    selector=NAME       queue selector for tick (default: oldest-labeled)
    value=TEXT          token or secret value
    harness=NAME        harness to use (claude, codex, gemini, pi)
    name=CAPABILITY     capability for "rincon do"
    cap=PATTERN         capability pattern for query (e.g. cap=triage_issue, cap=*_pr)
    file=PATH           input file for capabilities with input=file
    files=PATH,PATH     input files for capabilities with input=files
    diff_base=REF       base ref for diff input (default: main)
    diff_head=REF       head ref for diff input (default: HEAD)
  `
}

// ParseArgs parses positional args into an action and Config.
// The first non-key=value arg is the action; subsequent key=value args set
// config fields. Returns the action name, populated Config, or FatalError on
// bad input.
func ParseArgs(args []string) (ActionName, Config, error) {
	cfg := DefaultConfig()
	cfg.Explicit = map[string]bool{}

	// Apply environment variable defaults (matching shell ${VAR:-default})
	if err := applyEnvDefaults(&cfg); err != nil {
		return ActionName(""), cfg, err
	}

	if len(args) == 0 {
		return ActionName(""), cfg, nil
	}

	action := args[0]
	rest := args[1:]

	for _, arg := range rest {
		idx := strings.IndexByte(arg, '=')
		if idx < 0 {
			break
		}
		key := arg[:idx]
		val := arg[idx+1:]

		cfg.Explicit[key] = true
		if err := setConfigField(&cfg, key, val); err != nil {
			return ActionName(action), cfg, err
		}
	}

	if err := validateConfig(&cfg); err != nil {
		return ActionName(action), cfg, err
	}
	return ActionName(action), cfg, nil
}

func applyEnvDefaults(cfg *Config) error {
	env := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return fallback
	}
	cfg.Forge = ForgeKey(env("RINCON_FORGE", cfg.Forge.String()))
	cfg.Host = env("RINCON_HOST", cfg.Host)
	cfg.CLI = CLIName(env("RINCON_CLI", cfg.CLI.String()))
	if v := env("RINCON_ARTIFACT", cfg.Artifact.String()); v != "" {
		kind, err := ParseArtifactKind(v)
		if err != nil {
			return err
		}
		cfg.Artifact = kind
	}
	cfg.Repo = env("RINCON_REPO", cfg.Repo)
	cfg.Title = env("RINCON_TITLE", cfg.Title)
	cfg.Body = env("RINCON_BODY", cfg.Body)
	cfg.CommentBody = env("RINCON_COMMENT_BODY", cfg.CommentBody)
	cfg.BaseBranch = env("RINCON_BASE_BRANCH", cfg.BaseBranch)
	cfg.HeadBranch = env("RINCON_HEAD_BRANCH", cfg.HeadBranch)
	if v := env("RINCON_STATE", cfg.State.String()); v != "" {
		state, err := ParseStateKind(v)
		if err != nil {
			return err
		}
		cfg.State = state
	}
	cfg.ID = env("RINCON_ID", cfg.ID)
	cfg.Label = env("RINCON_LABEL", cfg.Label)
	cfg.Marker = env("RINCON_MARKER", cfg.Marker)
	cfg.Add = env("RINCON_ADD", cfg.Add)
	cfg.Remove = env("RINCON_REMOVE", cfg.Remove)
	cfg.Task = env("RINCON_RUN_TASK", cfg.Task)
	cfg.Provider = env("RINCON_RUN_PROVIDER", cfg.Provider)
	cfg.Model = env("RINCON_RUN_MODEL", cfg.Model)
	if v := env("RINCON_RUN_MODE", cfg.Mode.String()); v != "" {
		mode, err := ParseRunMode(v)
		if err != nil {
			return err
		}
		cfg.Mode = mode
	}
	cfg.WorkItemID = env("RINCON_RUN_WORK_ITEM_ID", cfg.WorkItemID)
	cfg.RepoPath = env("RINCON_RUN_REPO_PATH", cfg.RepoPath)
	cfg.OutcomeDir = env("RINCON_OUTCOME_DIR", cfg.OutcomeDir)
	cfg.ReachabilityLevel = env("RINCON_REACHABILITY_LEVEL", cfg.ReachabilityLevel)

	if v := os.Getenv("RINCON_LIMIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Limit = n
		}
	}
	if v := os.Getenv("RINCON_DRY_RUN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.DryRun = n
		}
	}
	if v := os.Getenv("RINCON_RUN_TIMEOUT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Timeout = n
		}
	}
	return nil
}

func setConfigField(cfg *Config, key, val string) error {
	switch key {
	case "forge":
		cfg.Forge = ForgeKey(val)
	case "host", "hostname":
		cfg.Host = val
	case "cli":
		cfg.CLI = CLIName(val)
	case "artifact":
		kind, err := ParseArtifactKind(val)
		if err != nil {
			return err
		}
		cfg.Artifact = kind
	case "repo":
		cfg.Repo = val
	case "title":
		cfg.Title = val
	case "body":
		cfg.Body = val
	case "comment_body":
		cfg.CommentBody = val
	case "base_branch":
		cfg.BaseBranch = val
	case "head_branch":
		cfg.HeadBranch = val
	case "state":
		state, err := ParseStateKind(val)
		if err != nil {
			return err
		}
		cfg.State = state
	case "limit":
		n, err := strconv.Atoi(val)
		if err != nil {
			return FatalBadArg.With(fmt.Sprintf("limit=%s is not a number", val))
		}
		cfg.Limit = n
	case "id":
		cfg.ID = val
	case "dry_run":
		n, err := strconv.Atoi(val)
		if err != nil {
			return FatalBadArg.With(fmt.Sprintf("dry_run=%s is not a number", val))
		}
		cfg.DryRun = n
	case "label":
		cfg.Label = val
	case "marker":
		cfg.Marker = val
	case "add":
		cfg.Add = val
	case "remove":
		cfg.Remove = val
	case "task":
		cfg.Task = val
	case "provider":
		cfg.Provider = val
	case "model":
		cfg.Model = val
	case "mode":
		mode, err := ParseRunMode(val)
		if err != nil {
			return err
		}
		cfg.Mode = mode
	case "timeout":
		n, err := strconv.Atoi(val)
		if err != nil {
			return FatalBadArg.With(fmt.Sprintf("timeout=%s is not a number", val))
		}
		cfg.Timeout = n
	case "work_item_id":
		cfg.WorkItemID = val
	case "repo_path":
		cfg.RepoPath = val
	case "outcome_dir":
		cfg.OutcomeDir = val
	case "value":
		cfg.Value = val
	case "filter":
		cfg.Filter = val
	case "format":
		switch val {
		case "", "table", "tsv", "json":
			cfg.Format = val
		default:
			return FatalBadArg.With("format=" + val)
		}
	case "free":
		switch val {
		case "1", "true", "yes":
			cfg.Free = 1
		case "0", "false", "no", "":
			cfg.Free = 0
		default:
			return FatalBadArg.With("free=" + val)
		}
	case "family":
		cfg.Family = val
	case "match":
		cfg.Match = val
	case "omit":
		switch val {
		case "default", "none", "":
			cfg.Omit = val
		default:
			return FatalBadArg.With("omit=" + val)
		}
	case "level":
		cfg.ReachabilityLevel = val
	case "selector":
		cfg.QueueSelector = val
	case "harness":
		cfg.Harness = val
	case "name":
		cfg.Capability = val
	case "cap":
		cfg.CapabilityPattern = val
	case "file":
		cfg.File = val
	case "files":
		cfg.Files = val
	case "diff_base":
		cfg.DiffBase = val
	case "diff_head":
		cfg.DiffHead = val
	case "verbose":
		switch val {
		case "1", "true", "yes":
			cfg.Verbose = true
		case "0", "false", "no", "":
			cfg.Verbose = false
		default:
			return FatalBadArg.With("verbose=" + val)
		}
	default:
		if IsWord(key) {
			return FatalBadArg.With(fmt.Sprintf("setting=%s=%s", key, val))
		}
		return FatalBadArg.With(fmt.Sprintf("setting=%s=%s", key, val))
	}
	return nil
}
