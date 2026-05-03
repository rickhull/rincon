package cli

// NormalizeAction maps a two-level domain/subcommand pair to a flat action name,
// matching the dispatch table in lib/dispatch.sh.
func NormalizeAction(domain, sub string) (string, error) {
	switch domain {
	case "auth":
		switch sub {
		case "token":
			return "mint_token", nil
		case "setup":
			return "setup_wizard", nil
		case "ensure":
			return "ensure_setup", nil
		case "verify":
			return "verify", nil
		case "start_over":
			return "start_over", nil
		default:
			return "", &FatalError{Code: FatalUnsupported, Message: "command=auth " + sub}
		}
	case "verify":
		switch sub {
		case "adapter":
			return "verify", nil
		case "auth":
			return "verify_auth", nil
		case "git":
			return "verify_git", nil
		case "repo":
			return "verify_repo", nil
		case "label":
			return "verify_label", nil
		case "all":
			return "verify_all", nil
		default:
			return "", &FatalError{Code: FatalUnsupported, Message: "command=verify " + sub}
		}
	default:
		return "", &FatalError{Code: FatalUnsupported, Message: "domain=" + domain}
	}
}
