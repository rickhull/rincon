package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	// Forge/route
	Forge, Host, CLI string
	Artifact         string

	// Artifact operations
	Repo, Title, Body, CommentBody string
	BaseBranch                     string
	HeadBranch, State              string
	Limit                          int
	ID                             string
	DryRun                         int
	Label                          string
	Marker, Add, Remove            string

	// Auth
	Value string

	// Harness
	Task        string
	Model       string
	Mode        string
	Harness     string
	Timeout     int
	WorkItemID  string
	RepoPath    string
	OutcomeDir  string
}

func DefaultConfig() Config {
	return Config{
		Artifact:   "pull_request",
		BaseBranch: "main",
		State:      "open",
		Limit:      20,
		DryRun:     0,
		Label:      "rincon",
		Task:       "task_cwd_list.txt",
		Model:      "claude-sonnet",
		Mode:       "dev",
		Harness:    "aider",
		Timeout:    900,
		OutcomeDir: ".rincon/outcomes",
	}
}

func Usage() string {
	return `usage: rincon <action> [key=value ...]
       rincon <domain> <subcommand> [key=value ...]

quick start:
  rincon tools
  rincon diagnostics
  rincon verify adapter host=github.com
  rincon forge list

namespaced commands (forge only):
  forge list                       list known forge defaults
  forge table                      table of known forge defaults
  forge <key> <field>              print one forge metadata field

auth subcommands:
  auth setup                       setup_wizard
  auth ensure                      ensure_setup
  auth token                       mint_token (GitHub) / token storage (other CLIs)
  auth start_over                  start_over

flat actions:
  no-arg local checks:
    tools                           # required args: none
    diagnostics                     # required args: none

  app registration and installation:
    start_over                      # required args: none
    setup_wizard                    # required args: none
    ensure_setup                    # required args: none
    mint_token                      # required args: none (repo=... required if installation id is not configured)
    verify                          # required args: route selector (forge=... or host=... or cli=...)
    shell                           # required args: route selector (mints token, spawns subshell with GH_TOKEN)

  operations:
    list_repos                      # required args: route selector (repos accessible to this app installation)
    list                            # required args: route selector + repo=...
    create                          # required args: route selector + repo=... + title=... + body=...
                                    # pull_request also requires: head_branch=...
    comment                         # required args: route selector + repo=... + id=... + comment_body=...
    read                            # required args: route selector + repo=... + id=...
    update                          # required args: route selector + repo=... + id=... (+ title=... and/or body=...)
    label                           # required args: route selector + repo=... + id=... (+ add=... and/or remove=...)
    close                           # required args: route selector + repo=... + id=...
    reopen                          # required args: route selector + repo=... + id=...
    select                          # required args: route selector + repo=... (+ label=..., state=...)

  verification (all require route selector: forge=... or host=... or cli=...):
    verify_auth                     # verify CLI authentication
    verify_git                      # verify git repository
    verify_repo                     # verify repository access (+ repo=... for meaningful result)
    verify_label                    # verify label exists (+ repo=... for meaningful result)
    verify_all                      # run all verification checks (+ repo=... for full checks)

  harness actions:
    run                             # run a bounded agent task
    run check                       # probe the agent harness backend

  harness key=value parameters (RINCON_RUN_* env vars set defaults):
    repo=OWNER/REPO     required for run
    task=FILE           task prompt file  (default: task_cwd_list.txt)
    model=NAME          model to use      (default: claude-sonnet)
    mode=NAME           execution mode    (default: dev)
                            dev      — no restrictions, edit freely
                            run      — workspace-write + forge domains only
                            research — workspace-write + forge + web domains
    harness=NAME        agent harness     (default: aider)
    timeout=SECONDS     hard timeout      (default: 900)
    work_item_id=ID     optional work item identifier
    repo_path=PATH      local repo path   (default: current directory)
`
}

// ParseArgs parses positional args into an action and Config.
// The first non-key=value arg is the action; subsequent key=value args set
// config fields. Returns the action string, populated Config, or FatalError on
// bad input.
func ParseArgs(args []string) (string, Config, error) {
	cfg := DefaultConfig()

	// Apply environment variable defaults (matching shell ${VAR:-default})
	applyEnvDefaults(&cfg)

	if len(args) == 0 {
		return "", cfg, nil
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

		if err := setConfigField(&cfg, key, val); err != nil {
			return action, cfg, err
		}
	}

	return action, cfg, nil
}

func applyEnvDefaults(cfg *Config) {
	env := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return fallback
	}
	cfg.Forge = env("RINCON_FORGE", cfg.Forge)
	cfg.Host = env("RINCON_HOST", cfg.Host)
	cfg.CLI = env("RINCON_CLI", cfg.CLI)
	cfg.Artifact = env("RINCON_ARTIFACT", cfg.Artifact)
	cfg.Repo = env("RINCON_REPO", cfg.Repo)
	cfg.Title = env("RINCON_TITLE", cfg.Title)
	cfg.Body = env("RINCON_BODY", cfg.Body)
	cfg.CommentBody = env("RINCON_COMMENT_BODY", cfg.CommentBody)
	cfg.BaseBranch = env("RINCON_BASE_BRANCH", cfg.BaseBranch)
	cfg.HeadBranch = env("RINCON_HEAD_BRANCH", cfg.HeadBranch)
	cfg.State = env("RINCON_STATE", cfg.State)
	cfg.ID = env("RINCON_ID", cfg.ID)
	cfg.Label = env("RINCON_LABEL", cfg.Label)
	cfg.Marker = env("RINCON_MARKER", cfg.Marker)
	cfg.Add = env("RINCON_ADD", cfg.Add)
	cfg.Remove = env("RINCON_REMOVE", cfg.Remove)
	cfg.Task = env("RINCON_RUN_TASK", cfg.Task)
	cfg.Model = env("RINCON_RUN_MODEL", cfg.Model)
	cfg.Mode = env("RINCON_RUN_MODE", cfg.Mode)
	cfg.Harness = env("RINCON_RUN_HARNESS", cfg.Harness)
	cfg.WorkItemID = env("RINCON_RUN_WORK_ITEM_ID", cfg.WorkItemID)
	cfg.RepoPath = env("RINCON_RUN_REPO_PATH", cfg.RepoPath)
	cfg.OutcomeDir = env("RINCON_OUTCOME_DIR", cfg.OutcomeDir)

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
}

func setConfigField(cfg *Config, key, val string) error {
	switch key {
	case "forge":
		cfg.Forge = val
	case "host":
		cfg.Host = val
	case "cli":
		cfg.CLI = val
	case "artifact":
		cfg.Artifact = val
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
		cfg.State = val
	case "limit":
		n, err := strconv.Atoi(val)
		if err != nil {
			return &FatalError{Code: FatalBadArg, Message: fmt.Sprintf("limit=%s is not a number", val)}
		}
		cfg.Limit = n
	case "id":
		cfg.ID = val
	case "dry_run":
		n, err := strconv.Atoi(val)
		if err != nil {
			return &FatalError{Code: FatalBadArg, Message: fmt.Sprintf("dry_run=%s is not a number", val)}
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
	case "model":
		cfg.Model = val
	case "mode":
		cfg.Mode = val
	case "harness":
		cfg.Harness = val
	case "timeout":
		n, err := strconv.Atoi(val)
		if err != nil {
			return &FatalError{Code: FatalBadArg, Message: fmt.Sprintf("timeout=%s is not a number", val)}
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
	default:
		if IsWord(key) {
			return &FatalError{Code: FatalBadArg, Message: fmt.Sprintf("setting=%s=%s", key, val)}
		}
		return &FatalError{Code: FatalBadArg, Message: fmt.Sprintf("setting=%s=%s", key, val)}
	}
	return nil
}
