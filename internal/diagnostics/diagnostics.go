package diagnostics

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rickhull/rincon/internal/cli"
)

func CmdPath(tool string) string {
	p, err := exec.LookPath(tool)
	if err != nil {
		return ""
	}
	return p
}

func PrintTools(w io.Writer) {
	tools := []string{"gh", "glab", "fj", "tea", "jq", "git", "just", "go", "openssl", "curl"}
	for _, t := range tools {
		p := CmdPath(t)
		if p != "" {
			fmt.Fprintf(w, "%s: %s\n", t, p)
		} else {
			fmt.Fprintf(w, "%s: not found\n", t)
		}
	}
}

func PrintDiagnostics(w io.Writer, cfg *cli.Config) {
	userName := os.Getenv("USER")
	if userName == "" {
		if out, err := exec.Command("id", "-un").Output(); err == nil {
			userName = strings.TrimSpace(string(out))
		}
	}
	if userName == "" {
		userName = "unknown"
	}

	homeDir, _ := os.UserHomeDir()
	xdgHome := os.Getenv("XDG_CONFIG_HOME")
	if xdgHome == "" {
		xdgHome = filepath.Join(homeDir, ".config")
	}
	rinconConfigDir := filepath.Join(xdgHome, "rincon")
	pemPath := os.Getenv("RINCON_GH_APP_PEM_FILE")
	if pemPath == "" {
		pemPath = filepath.Join(rinconConfigDir, "rincon.pem")
	}
	envPath := os.Getenv("RINCON_ENV_FILE")
	if envPath == "" {
		envPath = filepath.Join(rinconConfigDir, "rincon.config")
	}
	unitDir := filepath.Join(xdgHome, "systemd", "user")
	adapterPath := ""
	if cfg.CLI != "" {
		adapterPath = "bin/" + cfg.CLI + ".sh"
	}

	rinconRoot := os.Getenv("RINCON_ROOT")

	fmt.Fprintln(w, "Rincon Diagnostics")
	fmt.Fprintln(w, "")
	fmt.Fprintf(w, "user: %s\n", userName)
	fmt.Fprintf(w, "rincon_root: %s\n", rinconRoot)
	fmt.Fprintf(w, "forge: %s\n", cfg.Forge)
	fmt.Fprintf(w, "host: %s\n", cfg.Host)
	fmt.Fprintf(w, "cli: %s\n", cfg.CLI)
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "[paths]")
	fmt.Fprintf(w, "xdg_config_home: %s\n", xdgHome)
	fmt.Fprintf(w, "rincon_config_dir: %s\n", rinconConfigDir)
	fmt.Fprintf(w, "gh_app_pem_file: %s\n", pemPath)
	fmt.Fprintf(w, "rincon_env_file: %s\n", envPath)
	fmt.Fprintf(w, "user_unit_dir: %s\n", unitDir)
	fmt.Fprintf(w, "rincon_config_dir_exists: %s\n", yesNo(isDir(rinconConfigDir)))
	fmt.Fprintf(w, "rincon_config_dir_writable: %s\n", yesNo(isWritable(rinconConfigDir)))
	fmt.Fprintf(w, "gh_app_pem_readable: %s\n", yesNo(isReadable(pemPath)))
	fmt.Fprintf(w, "gh_app_pem_exists: %s\n", yesNo(isFile(pemPath)))
	fmt.Fprintf(w, "rincon_env_readable: %s\n", yesNo(isReadable(envPath)))
	fmt.Fprintf(w, "rincon_env_exists: %s\n", yesNo(isFile(envPath)))
	fmt.Fprintf(w, "gh_token_present: %s\n", yesNo(os.Getenv("GH_TOKEN") != ""))
	fmt.Fprintf(w, "user_unit_dir_exists: %s\n", yesNo(isDir(unitDir)))
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "[tools]")
	for _, t := range []string{"gh", "jq", "just", "openssl", "curl", "systemctl", "loginctl"} {
		p := CmdPath(t)
		if p != "" {
			fmt.Fprintf(w, "%s: %s\n", t, p)
		} else {
			fmt.Fprintf(w, "%s: missing\n", t)
		}
	}
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "[systemd-user]")
	systemctlP := CmdPath("systemctl")
	if systemctlP != "" {
		if out, err := exec.Command("systemctl", "--user", "is-system-running").Output(); err == nil {
			fmt.Fprintf(w, "user_manager_state: %s\n", strings.TrimSpace(string(out)))
		} else {
			fmt.Fprintln(w, "user_manager_state: unavailable")
		}
	} else {
		fmt.Fprintln(w, "user_manager_state: systemctl-missing")
	}
	loginctlP := CmdPath("loginctl")
	if loginctlP != "" {
		if out, err := exec.Command("loginctl", "show-user", userName, "-p", "Linger", "--value").Output(); err == nil {
			linger := strings.TrimSpace(string(out))
			if linger != "" {
				fmt.Fprintf(w, "linger_enabled: %s\n", linger)
			} else {
				fmt.Fprintln(w, "linger_enabled: unknown")
			}
		} else {
			fmt.Fprintln(w, "linger_enabled: unknown")
		}
	} else {
		fmt.Fprintln(w, "linger_enabled: loginctl-missing")
	}
	fmt.Fprintln(w, "")

	fmt.Fprintln(w, "[adapter]")
	fmt.Fprintf(w, "expected_adapter: %s\n", adapterPath)
	if adapterPath != "" {
		fmt.Fprintf(w, "adapter_available: %s\n", yesNo(isExecutable(adapterPath)))
	} else {
		fmt.Fprintln(w, "adapter_available: no")
	}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func isFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}

func isReadable(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isWritable(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}
	return fi.Mode().Perm()&0200 != 0
}

func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().Perm()&0111 != 0
}
