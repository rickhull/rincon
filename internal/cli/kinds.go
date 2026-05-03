package cli

import "fmt"

type ArtifactKind string
type StateKind string
type RunMode string
type ActionName string
type CLIName string
type ForgeKey string

const (
  ArtifactIssue       ArtifactKind = "issue"
  ArtifactPullRequest ArtifactKind = "pull_request"

  StateOpen   StateKind = "open"
  StateClosed StateKind = "closed"
  StateAll    StateKind = "all"

  ModeDev      RunMode = "dev"
  ModeRun      RunMode = "run"
  ModeResearch RunMode = "research"

  ActionVerifyAuth    ActionName = "verify_auth"
  ActionVerifyGit     ActionName = "verify_git"
  ActionVerifyRepo    ActionName = "verify_repo"
  ActionVerifyLabel   ActionName = "verify_label"
  ActionVerifyAll     ActionName = "verify_all"
  ActionReachability  ActionName = "reachability"
  ActionMintToken     ActionName = "mint_token"
  ActionSetupWizard   ActionName = "setup_wizard"
  ActionEnsureSetup   ActionName = "ensure_setup"
  ActionStartOver     ActionName = "start_over"
  ActionTools         ActionName = "tools"
  ActionStatus        ActionName = "status"
  ActionDiagnostics   ActionName = "diagnostics"
  ActionCapabilities  ActionName = "capabilities"
  ActionProviders     ActionName = "providers"
  ActionModels        ActionName = "models"
  ActionModelsRefresh ActionName = "models_refresh"
  ActionForge         ActionName = "forge"
  ActionEnableForge   ActionName = "enable_forge"
  ActionDisableForge  ActionName = "disable_forge"
  ActionDetectForge   ActionName = "detect_forge"
  ActionInit          ActionName = "init"
  ActionInitForge     ActionName = "init_forge"
  ActionUpdateForge   ActionName = "update_forge"
  ActionToken         ActionName = "token"
  ActionRun           ActionName = "run"
  ActionRunCheck      ActionName = "run_check"
  ActionTick          ActionName = "tick"
  ActionDo            ActionName = "do"
  ActionEnableGemini  ActionName = "enable_gemini"
  ActionListRepos     ActionName = "list_repos"
  ActionList          ActionName = "list"
  ActionCreate        ActionName = "create"
  ActionComment       ActionName = "comment"
  ActionRead          ActionName = "read"
  ActionSelect        ActionName = "select"
  ActionUpdate        ActionName = "update"
  ActionLabel         ActionName = "label"
  ActionCreateLabel   ActionName = "create_label"
  ActionClose         ActionName = "close"
  ActionReopen        ActionName = "reopen"
  ActionShell         ActionName = "shell"

  CLIGitHub CLIName = "gh"
  CLIGLab   CLIName = "glab"
  CLIFJ     CLIName = "fj"
  CLITea    CLIName = "tea"
)

func ParseArtifactKind(s string) (ArtifactKind, error) {
  switch ArtifactKind(s) {
  case ArtifactIssue, ArtifactPullRequest:
    return ArtifactKind(s), nil
  default:
    return "", FatalUnsupported.With("artifact=" + s)
  }
}

func ParseStateKind(s string) (StateKind, error) {
  switch StateKind(s) {
  case StateOpen, StateClosed, StateAll:
    return StateKind(s), nil
  default:
    return "", FatalUnsupported.With("state=" + s)
  }
}

func ParseRunMode(s string) (RunMode, error) {
  switch RunMode(s) {
  case ModeDev, ModeRun, ModeResearch:
    return RunMode(s), nil
  default:
    return "", FatalUnsupported.With("mode=" + s)
  }
}

func (k ArtifactKind) String() string { return string(k) }
func (k StateKind) String() string    { return string(k) }
func (k RunMode) String() string      { return string(k) }
func (k ActionName) String() string   { return string(k) }
func (k CLIName) String() string      { return string(k) }
func (k ForgeKey) String() string     { return string(k) }

func validateEnumField(name, value string, ok bool) error {
  if ok {
    return nil
  }
  return FatalUnsupported.With(fmt.Sprintf("%s=%s", name, value))
}

func validateConfig(cfg *Config) error {
  switch cfg.Artifact {
  case ArtifactIssue, ArtifactPullRequest:
  default:
    return FatalUnsupported.With("artifact=" + string(cfg.Artifact))
  }
  switch cfg.State {
  case StateOpen, StateClosed, StateAll:
  default:
    return FatalUnsupported.With("state=" + string(cfg.State))
  }
  switch cfg.Mode {
  case ModeDev, ModeRun, ModeResearch:
  default:
    return FatalUnsupported.With("mode=" + string(cfg.Mode))
  }
  return nil
}
