# lib/auth/setup.sh — GitHub App setup wizard, ensure_setup, start_over

# ---- Install-time actions (GitHub App bootstrap) ----

load_rincon_config() {
  [ -f "$appenv_file" ] || return 0
  # shellcheck disable=SC1090
  . "$appenv_file"
}

# prompt VARNAME "label" ["default"]
# Prints: label [default] >  (or label > ) and reads a line.
# Sets VARNAME to the input, or to default if input is empty and default given.
prompt() {
  _p_var="$1"
  _p_label="$2"
  _p_default="${3:-}"
  printf '\n'
  if [ -n "$_p_default" ]; then
    printf '%s [%s] > ' "$_p_label" "$_p_default"
  else
    printf '%s > ' "$_p_label"
  fi
  read -r _p_input
  if [ -z "$_p_input" ] && [ -n "$_p_default" ]; then
    _p_input="$_p_default"
  fi
  eval "$_p_var=\"\$_p_input\""
}

confirm() {
  _c_label="$1"
  printf '\n%s [Y/n] > ' "$_c_label"
  read -r _c_answer
  case "${_c_answer:-Y}" in
    [yY]|[yY][eE][sS]) ;;
    *) printf 'Sorry, you are a very bad wizard!\n'
       if [ -f "$appenv_file" ]; then
         printf '\nPartial config:\n'
         cat "$appenv_file"
         printf '\nTo clean: rm %s\n' "$appenv_file"
       fi
       exit 1 ;;
  esac
}

pause() {
  printf '\n%s -- press enter to continue > ' "$1"
  read -r _pause_discard
}

accum() {
  # Persist to config file immediately for resume on failure
  mkdir -p "$rincon_config_dir"
  _accum_tmp="$tmp_dir/accum.merge"
  if [ -f "$appenv_file" ]; then
    grep -v "^${1}=" "$appenv_file" > "$_accum_tmp" 2>/dev/null || true
    printf '%s=%s\n' "$1" "$2" >> "$_accum_tmp"
    mv "$_accum_tmp" "$appenv_file"
  else
    printf '%s=%s\n' "$1" "$2" > "$appenv_file"
  fi
}

config_val() {
  [ -f "$appenv_file" ] || return 0
  awk -F= -v k="$1" '$1==k { sub(/^[^=]*=/, ""); print; exit }' "$appenv_file"
}

setup_wizard() {
  host_display=${RINCON_HOST:-github.com}

  # Pre-fill defaults from existing config (partial resume), then example.config
  _default_app_name=$(config_val RINCON_GH_APP_NAME)
  _default_app_homepage=$(config_val RINCON_GH_APP_HOMEPAGE)
  _default_client_id=$(config_val RINCON_GH_CLIENT_ID)
  _default_installation_id=$(config_val RINCON_GH_INSTALLATION_ID)
  _default_pem_fingerprint=$(config_val RINCON_GH_PEM_FINGERPRINT)

  RINCON_ROOT="${RINCON_ROOT:-$(CDPATH='' cd "$(dirname "$0")/.." && pwd)}"
  example_cfg="${RINCON_ROOT}/etc/example.config"
  if [ -f "$example_cfg" ]; then
    read_example() {
      awk -F= -v k="$1" '$1==k { sub(/^[^=]*=/, ""); print; exit }' "$example_cfg"
    }
    [ -n "$_default_app_name" ] || _default_app_name=$(read_example RINCON_GH_APP_NAME)
    [ -n "$_default_app_homepage" ] || _default_app_homepage=$(read_example RINCON_GH_APP_HOMEPAGE)
  fi
  [ -n "$_default_app_name" ] || _default_app_name="Rincon-agent"
  [ -n "$_default_app_homepage" ] || _default_app_homepage="https://github.com/rickhull/rincon"

  printf '\n=== Rincon GitHub App Resume Setup ===\n\n'
  printf 'This wizard will guide you through three steps:\n'
  printf '  1. Register a GitHub App (produces a Client ID and a .pem key)\n'
  printf '  2. Install that app on your account (produces an Installation ID)\n'
  printf '  3. Save credentials to %s\n' "$rincon_config_dir"
  printf '\n'

  # --- Step 1: App name ---
  prompt setup_app_name "App name" "$_default_app_name"
  accum RINCON_GH_APP_NAME "$setup_app_name"

  # --- Step 2: Homepage URL ---
  prompt setup_app_homepage "Homepage URL" "$_default_app_homepage"
  accum RINCON_GH_APP_HOMEPAGE "$setup_app_homepage"

  # --- Step 3: Load registration URL ---
  _encoded_name=$(printf '%s' "$setup_app_name" | sed 's/ /+/g')
  _encoded_url=$(printf '%s' "$setup_app_homepage" | sed 's|:|%3A|g; s|/|%2F|g')
  reg_url="https://${host_display}/settings/apps/new?name=${_encoded_name}&url=${_encoded_url}&public=false&webhook_active=false&contents=write&issues=write&pull_requests=write&metadata=read"
  printf '\nLoad this URL in your web browser (name, homepage, permissions are pre-filled):\n\n'
  printf '  %s\n' "$reg_url"
  confirm "Loaded?"

  # --- Step 4: Submit the form ---
  printf '\nVerify these pre-filled values on the form:\n\n'
  printf '  App name:         %s\n' "$setup_app_name"
  printf '  Homepage URL:     %s\n' "$setup_app_homepage"
  printf '  Webhook Active:   false\n'
  printf '  Public:           false\n'
  printf '\n'
  printf '  Permissions (Repository):\n'
  printf '    Contents:       Read & Write\n'
  printf '    Issues:         Read & Write\n'
  printf '    Pull requests:  Read & Write\n'
  printf '    Metadata:       Read-only\n'
  printf '\n'
  printf 'Click "Create GitHub App".\n'
  printf 'If successful, you will land on a page showing: Client ID, App ID, Client secrets.\n'
  confirm "Success?"

  # --- Step 5: Client ID ---
  printf 'The Client ID is shown near the top of the registration success page (e.g. Iv1.abc123def456).\n'
  prompt setup_client_id "Client ID" "$_default_client_id"
  while [ -z "$setup_client_id" ]; do
    printf 'Client ID is required.\n'
    prompt setup_client_id "Client ID"
  done
  accum RINCON_GH_CLIENT_ID "$setup_client_id"

  # --- Step 6: Generate private key ---
  printf 'Scroll past "Client secrets" (not needed) to "Private keys" at the bottom.\n'
  printf 'Click "Generate a private key". A .pem file will download.\n'
  confirm "Downloaded?"
  printf 'Copy the SHA256 fingerprint shown for the new private key.\n'
  printf 'The entire line, starting with "SHA256:" and ending with "=".\n'
  prompt setup_pem_fingerprint "SHA256 fingerprint" "$_default_pem_fingerprint"
  # Strip leading/trailing whitespace
  setup_pem_fingerprint=$(printf '%s' "$setup_pem_fingerprint" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
  case "$setup_pem_fingerprint" in
    SHA256:*=) ;;
    *) printf 'ERROR: fingerprint must start with "SHA256:" and end with "="\n'; exit 1 ;;
  esac
  accum RINCON_GH_PEM_FINGERPRINT "$setup_pem_fingerprint"

  # --- Step 7: Install the app ---
  _slug=$(printf '%s' "$setup_app_name" | tr '[:upper:]' '[:lower:]' | tr ' ' '-')
  printf '\nInstall the app on your account:\n\n'
  printf '  https://%s/settings/apps/%s\n\n' "$host_display" "$_slug"
  printf 'Click "Install App" in the left sidebar.\n'
  printf 'Click "Install" next to your account.\n'
  printf 'Choose repository access (all or select repos).\n'
  confirm "Installed?"

  # --- Step 8: Installation ID ---
  printf 'The installation ID is not displayed in the UI.\n'
  printf 'Find it from the URL:\n'
  printf '  Settings > Integrations > Applications > click "Configure"\n'
  printf '  The browser URL will be: .../settings/installations/<ID>\n'
  printf '  That <ID> number is the installation ID.\n'
  prompt setup_installation_id "Installation ID" "$_default_installation_id"
  while [ -z "$setup_installation_id" ]; do
    printf 'Installation ID is required.\n'
    prompt setup_installation_id "Installation ID"
  done
  accum RINCON_GH_INSTALLATION_ID "$setup_installation_id"

  # --- Step 9: Place the .pem ---
  printf 'Move the downloaded .pem file to:\n\n'
  printf '  %s\n\n' "$pem_file_default"
  printf '  mv ~/Downloads/*.pem %s\n' "$pem_file_default"
  confirm "In place?"
  chmod 600 "$pem_file_default"

  # --- Step 10: Finalize ---
  chmod 600 "$appenv_file" "$pem_file_default"
  printf 'Config written to %s\n' "$appenv_file"
  printf 'done\n'
}

file_mode() {
  stat -c "%a" "$1" 2>/dev/null || stat -f "%Lp" "$1" 2>/dev/null || printf "unknown"
}

ensure_setup() {
  need_cmd chmod
  pem="$rincon_config_dir/rincon.pem"
  cfg="$appenv_file"
  hard_fail=0

  printf "ensure_setup forge=github\n\n"

  printf "config: %s\n" "$cfg"
  if [ ! -f "$cfg" ]; then
    printf "  not found -- launching setup_wizard\n\n"
    setup_wizard
    return
  fi
  printf "  found (mode=%s)\n\n" "$(file_mode "$cfg")"

  # Load config values for validation
  # shellcheck disable=SC1090
  . "$cfg"

  for key in RINCON_GH_CLIENT_ID RINCON_GH_INSTALLATION_ID; do
    eval "val=\${${key}:-}"
    if [ -z "$val" ]; then
      printf "ERROR: %s is empty\n" "$key"
      hard_fail=1
    else
      printf "ok:   %s\n" "$key"
    fi
  done

  if [ "$hard_fail" -ne 0 ]; then
    printf "\nEdit %s and rerun: bin/rincon ensure_setup\n" "$cfg"
    exit 1
  fi

  printf "\npem:    %s\n" "$pem"
  if [ -f "$pem" ]; then
    printf "  found (mode=%s)\n" "$(file_mode "$pem")"
  else
    printf "  ERROR: not found -- place it at %s\n" "$pem"
    exit 1
  fi

  chmod 600 "$cfg" "$pem"
  printf "\nok: forge=github ready\n"
}

start_over() {
  cfg="$appenv_file"
  pem="$rincon_config_dir/rincon.pem"

  if [ -f "$cfg" ] || [ -f "$pem" ]; then
    printf 'Existing state found:\n'
    [ -f "$cfg" ] && printf '  %s\n' "$cfg"
    [ -f "$pem" ] && printf '  %s\n' "$pem"
    confirm "Clear and start over?"
  fi

  tok="$rincon_config_dir/token"
  for f in "$cfg" "$pem" "$tok"; do
    if [ -f "$f" ]; then
      printf "rm %s\n" "$f"
      rm "$f"
    fi
  done
  setup_wizard
}
