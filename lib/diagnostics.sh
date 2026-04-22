# lib/diagnostics.sh — diagnostics and tool reporting

cmd_path() {
  command -v "$1" 2>/dev/null || true
}

print_tools() {
  tools="gh glab tea jq git just go openssl curl"
  for t in $tools; do
    p=$(cmd_path "$t")
    if [ -n "$p" ]; then
      printf '%s: %s\n' "$t" "$p"
    else
      printf '%s: not found\n' "$t"
    fi
  done
}

print_diagnostics() {
  user_name=${USER:-$(id -un 2>/dev/null || printf 'unknown')}
  xdg_home=${XDG_CONFIG_HOME:-${home_dir}/.config}
  rincon_config_dir=${xdg_home}/rincon
  pem_path=${RINCON_GH_APP_PEM_FILE:-${rincon_config_dir}/rincon.pem}
  env_path=${RINCON_ENV_FILE:-${rincon_config_dir}/rincon.config}
  unit_dir=${xdg_home}/systemd/user
  adapter_path="$RINCON_ROOT/bin/$cli.sh"

  printf '%s\n' "Rincon Diagnostics"
  printf '%s\n' ""
  printf 'user: %s\n' "$user_name"
  printf 'rincon_root: %s\n' "$RINCON_ROOT"
  printf 'forge: %s\n' "$forge"
  printf 'host: %s\n' "$host"
  printf 'cli: %s\n' "$cli"
  printf '%s\n' ""

  printf '%s\n' "[paths]"
  printf 'xdg_config_home: %s\n' "$xdg_home"
  printf 'rincon_config_dir: %s\n' "$rincon_config_dir"
  printf 'gh_app_pem_file: %s\n' "$pem_path"
  printf 'rincon_env_file: %s\n' "$env_path"
  printf 'user_unit_dir: %s\n' "$unit_dir"
  [ -d "$rincon_config_dir" ] && printf 'rincon_config_dir_exists: yes\n' || printf 'rincon_config_dir_exists: no\n'
  [ -w "$rincon_config_dir" ] && printf 'rincon_config_dir_writable: yes\n' || printf 'rincon_config_dir_writable: no\n'
  [ -r "$pem_path" ] && printf 'gh_app_pem_readable: yes\n' || printf 'gh_app_pem_readable: no\n'
  [ -f "$pem_path" ] && printf 'gh_app_pem_exists: yes\n' || printf 'gh_app_pem_exists: no\n'
  [ -r "$env_path" ] && printf 'rincon_env_readable: yes\n' || printf 'rincon_env_readable: no\n'
  [ -f "$env_path" ] && printf 'rincon_env_exists: yes\n' || printf 'rincon_env_exists: no\n'
  [ -n "${GH_TOKEN:-}" ] && printf 'gh_token_present: yes\n' || printf 'gh_token_present: no\n'
  [ -d "$unit_dir" ] && printf 'user_unit_dir_exists: yes\n' || printf 'user_unit_dir_exists: no\n'
  printf '%s\n' ""

  printf '%s\n' "[tools]"
  for t in gh jq just openssl curl systemctl loginctl; do
    p=$(cmd_path "$t")
    if [ -n "$p" ]; then
      printf '%s: %s\n' "$t" "$p"
    else
      printf '%s: missing\n' "$t"
    fi
  done
  printf '%s\n' ""

  printf '%s\n' "[systemd-user]"
  systemctl_p=$(cmd_path systemctl)
  if [ -n "$systemctl_p" ]; then
    systemd_state=$(systemctl --user is-system-running 2>/dev/null || true)
    if [ -n "$systemd_state" ]; then
      printf 'user_manager_state: %s\n' "$systemd_state"
    else
      printf 'user_manager_state: unavailable\n'
    fi
  else
    printf 'user_manager_state: systemctl-missing\n'
  fi
  loginctl_p=$(cmd_path loginctl)
  if [ -n "$loginctl_p" ]; then
    linger=$(loginctl show-user "$user_name" -p Linger --value 2>/dev/null || true)
    if [ -n "$linger" ]; then
      printf 'linger_enabled: %s\n' "$linger"
    else
      printf 'linger_enabled: unknown\n'
    fi
  else
    printf 'linger_enabled: loginctl-missing\n'
  fi
  printf '%s\n' ""

  printf '%s\n' "[adapter]"
  printf 'expected_adapter: %s\n' "$adapter_path"
  [ -x "$adapter_path" ] && printf 'adapter_available: yes\n' || printf 'adapter_available: no\n'
}
