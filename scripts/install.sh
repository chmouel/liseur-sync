#!/usr/bin/env bash
# install.sh — interactive installer for liseur-sync.
#
# https://github.com/chmouel/liseur-sync
#
# Runs liseur-sync with Docker Compose: picks a database (SQLite or
# bundled PostgreSQL), mounts your books folder, starts the server with
# embedded narration, and creates the first account with
# that folder already in its library. Safe to re-run; existing installs
# are detected.
#
# Environment knobs:
#   LISEUR_VERSION   image tag to deploy            (default: latest)
#   LISEUR_REF       git ref to fetch compose.yaml  (default: main)
#   NO_COLOR         disable colored output
#
# Non-interactive use:
#   ./install.sh --yes --db=sqlite --port=8585 --books=/srv/books
set -euo pipefail

REPO="chmouel/liseur-sync"
IMAGE_REPO="ghcr.io/chmouel/liseur-sync"
VERSION="${LISEUR_VERSION:-latest}"
GIT_REF="${LISEUR_REF:-main}"
COMPOSE_URL="${LISEUR_COMPOSE_URL:-https://raw.githubusercontent.com/${REPO}/${GIT_REF}/compose.yaml}"
APP_BIN=/usr/local/bin/liseur-sync

# ---------------------------------------------------------------- ui layer
# gum is used when available and interactive; otherwise plain read/echo.
USE_GUM=0
if command -v gum >/dev/null 2>&1 && [ -t 0 ] && [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
	USE_GUM=1
fi

_c_reset=$'\033[0m' _c_dim=$'\033[2m' _c_red=$'\033[31m' _c_grn=$'\033[32m'
_c_ylw=$'\033[33m' _c_blu=$'\033[34m' _c_bold=$'\033[1m'
if [ -n "${NO_COLOR:-}" ] || [ ! -t 1 ]; then
	_c_reset='' _c_dim='' _c_red='' _c_grn='' _c_ylw='' _c_blu='' _c_bold=''
fi

ui_phase() { # ui_phase "3/6" "Install"
	if [ "$USE_GUM" = 1 ]; then
		gum style --border rounded --border-foreground 12 --padding "0 2" --margin "1 0" \
			--bold --foreground 15 " ${1} · ${2} "
	else
		printf '\n%s== %s · %s ==%s\n' "$_c_bold$_c_blu" "$1" "$2" "$_c_reset"
	fi
}

ui_info() { printf '%s[*]%s %s\n' "$_c_blu" "$_c_reset" "$*"; }
ui_ok() { printf '%s[✓]%s %s\n' "$_c_grn" "$_c_reset" "$*"; }
ui_warn() { printf '%s[!]%s %s\n' "$_c_ylw" "$_c_reset" "$*" >&2; }
ui_err() { printf '%s[✗]%s %s\n' "$_c_red" "$_c_reset" "$*" >&2; }
ui_dim() { printf '%s    %s%s\n' "$_c_dim" "$*" "$_c_reset"; }

# ui_choose "header" default_index opt... -> prints 1-based choice index
ui_choose() {
	local header="$1" def="$2"
	shift 2
	if [ "$USE_GUM" = 1 ]; then
		local picked i=1 opt
		picked=$(gum choose --header "$header" --cursor-prefix "→ " \
			--selected-prefix "● " --unselected-prefix "○ " "$@") || die "aborted"
		tty_restore
		for opt in "$@"; do
			if [ "$opt" = "$picked" ]; then
				echo "$i"
				return 0
			fi
			i=$((i + 1))
		done
		echo "$def"
		return 0
	fi
	# menu goes to stderr; only the chosen index is printed on stdout
	printf '%s%s%s\n' "$_c_bold" "$header" "$_c_reset" >&2
	local i=1 opt
	for opt in "$@"; do
		if [ "$i" = "$def" ]; then
			printf '  %s%d)%s %s %s(default)%s\n' "$_c_bold" "$i" "$_c_reset" "$opt" "$_c_dim" "$_c_reset" >&2
		else
			printf '   %d) %s\n' "$i" "$opt" >&2
		fi
		i=$((i + 1))
	done
	local ans
	while true; do
		tty_read ans "$(printf 'Choice [%s]: ' "$def")" || die "aborted"
		[ -z "$ans" ] && ans="$def"
		if [[ "$ans" =~ ^[0-9]+$ ]] && [ "$ans" -ge 1 ] && [ "$ans" -le $# ]; then
			echo "$ans"
			return 0
		fi
		ui_warn "enter a number between 1 and $#"
	done
}

# ui_confirm "question" [default_yes] -> 0 yes / 1 no
ui_confirm() {
	local q="$1" def="${2:-1}" rc=0
	if [ "$USE_GUM" = 1 ]; then
		if [ "$def" = 1 ]; then
			gum confirm --affirmative "Yes" --negative "No" "$q" </dev/tty || rc=$?
		else
			gum confirm --affirmative "Yes" --negative "No" --default=false "$q" </dev/tty || rc=$?
		fi
		tty_restore
		return "$rc"
	fi
	local hint="[Y/n]" ans
	[ "$def" = 0 ] && hint="[y/N]"
	while true; do
		tty_read ans "$q $hint " || die "aborted"
		case "${ans:-}" in
		"") return "$((1 - def))" ;;
		[yY] | [yY][eE][sS]) return 0 ;;
		[nN] | [nN][oO]) return 1 ;;
		*) ui_warn "answer y or n" ;;
		esac
	done
}

# ui_input "prompt" "default" -> prints value. Empty input yields the
# default; gum shows it as a placeholder ghost, not a prefilled value
# (--value would append typed text to the default instead).
ui_input() {
	local prompt="$1" def="$2" ans
	if [ "$USE_GUM" = 1 ]; then
		ans=$(gum input --header "$prompt" --placeholder "$def" </dev/tty) || die "aborted"
		tty_restore
		printf '%s\n' "${ans:-$def}"
		return
	fi
	tty_read ans "$prompt [$def]: " || die "aborted"
	printf '%s\n' "${ans:-$def}"
}

# ui_spin "title" cmd... -> runs cmd with a spinner (gum) or plainly
ui_spin() {
	local title="$1"
	shift
	if [ "$USE_GUM" = 1 ]; then
		gum spin --spinner dot --title "$title" -- "$@"
	else
		ui_info "$title"
		"$@"
	fi
}

# ui_summary: boxed recap at the end. Reads lines from stdin.
ui_summary() {
	local body
	body=$(cat)
	if [ "$USE_GUM" = 1 ]; then
		printf '%s' "$body" | gum style --border double --border-foreground 10 \
			--padding "1 3" --margin "1 0"
	else
		printf '\n%s────────────────────────────────────────%s\n' "$_c_grn" "$_c_reset"
		printf '%s\n' "$body"
		printf '%s────────────────────────────────────────%s\n' "$_c_grn" "$_c_reset"
	fi
}

die() {
	ui_err "$*"
	exit 1
}

# Bubble Tea (gum's TUI) leaves the terminal in raw mode when its output
# is not itself a terminal; a later `docker exec </dev/tty` would then
# never see a line delimiter and hang. Restore cooked mode after gum.
tty_restore() {
	[ "$USE_GUM" = 1 ] && stty sane </dev/tty 2>/dev/null || true
}

need_cmd() {
	command -v "$1" >/dev/null 2>&1 || die "'$1' is required but not installed. $2"
}

# tty_read var prompt -> read a line into var from the terminal when
# available, else stdin. (SC2229: indirect read is intentional.)
# shellcheck disable=SC2229
tty_read() {
	local __var="$1" prompt="$2"
	# Probe usability: permission bits can say rw while no controlling
	# terminal exists (e.g. piped CI shells).
	if (exec 3<>/dev/tty) 2>/dev/null; then
		exec 3>&-
		printf '%s' "$prompt" >/dev/tty
		IFS= read -r "$__var" </dev/tty
	else
		# prompt to stderr so it survives stdout capture in $()
		printf '%s' "$prompt" >&2
		IFS= read -r "$__var"
	fi
}

# ---------------------------------------------------------------- helpers

rand_hex() { # url-safe random secret
	if command -v openssl >/dev/null 2>&1; then
		openssl rand -hex 24
	else
		od -An -N24 -tx1 /dev/urandom | tr -d ' \n'
	fi
}

# ---------------------------------------------------------------- CLI args

ASSUME_YES=0
ARG_DB="" ARG_PORT="" ARG_DIR="" ARG_BOOKS="" ARG_ACCESS="" ARG_NARRATE=""

usage() {
	cat <<EOF
liseur-sync installer

usage: install.sh [options]

  --yes                accept all defaults, never prompt
  --db=sqlite|postgres database backend        (default: ask)
  --port=N             host port               (default: 8585)
  --install-dir=PATH   install dir             (default: ~/.local/share/liseur-sync)
  --books=PATH         books folder to mount and add to the library
  --access=local|proxy local/LAN over plain HTTP, or behind an HTTPS
                       reverse proxy           (default: local)
  --no-narrate         disable embedded narration
  -h, --help           this help

env: LISEUR_VERSION (image tag, default latest), LISEUR_REF (compose source, default main)
     LISEUR_COMPOSE_URL (full override for the compose.yaml URL)
EOF
}

while [ $# -gt 0 ]; do
	case "$1" in
	--yes | -y) ASSUME_YES=1 ;;
	--db=*) ARG_DB="${1#*=}" ;;
	--books=*) ARG_BOOKS="${1#*=}" ;;
	--access=*) ARG_ACCESS="${1#*=}" ;;
	--no-narrate) ARG_NARRATE=no ;;
	--port=*) ARG_PORT="${1#*=}" ;;
	--install-dir=*) ARG_DIR="${1#*=}" ;;
	-h | --help)
		usage
		exit 0
		;;
	*) die "unknown option: $1 (try --help)" ;;
	esac
	shift
done

# In --yes mode there must be nothing to read from.
if [ "$ASSUME_YES" = 1 ]; then
	USE_GUM=0
fi

# asked -> 0 when running interactively (prompts allowed)
asked() { [ "$ASSUME_YES" = 0 ] && [ -t 0 ]; }

# ---------------------------------------------------------------- phases

OS="" DISTRO="" PORT="" BIND="" DB="" INSTALL_DIR=""
BOOKS="" UPLOADS=0 ACCESS="" NARRATE=1 FOLDER_ADDED=0

preflight() {
	ui_phase "1/6" "Preflight"
	OS=$(uname -s)
	case "$OS" in
	Linux | Darwin) ;;
	*) die "unsupported OS: $OS. Supported: Linux and macOS, with Docker." ;;
	esac
	if [ -r /etc/os-release ]; then
		# shellcheck disable=SC1091
		DISTRO=$(. /etc/os-release && echo "${ID:-unknown}")
	fi
	need_cmd curl "Install it with your package manager."
	need_cmd sed "Install it with your package manager."

	command -v docker >/dev/null 2>&1 ||
		die "Docker is not installed. Get it from https://docs.docker.com/get-docker/ and run this again."
	docker info >/dev/null 2>&1 ||
		die "Docker is installed but not reachable. Start it (or add yourself to the docker group: sudo usermod -aG docker \$USER, then log in again) and run this again."
	resolve_compose

	ui_ok "os: ${OS}${DISTRO:+ ($DISTRO)}, arch: $(uname -m)"
	ui_ok "docker: $(docker version --format '{{.Server.Version}}' 2>/dev/null || echo present), compose: ${COMPOSE_CMD[*]}"
}

choose_db() {
	ui_phase "2/6" "Database"
	if [ -n "$ARG_DB" ]; then
		DB="$ARG_DB"
	elif asked; then
		local c
		c=$(ui_choose "Which database should liseur-sync use?" 1 \
			"SQLite — single file, zero extra services (recommended)" \
			"PostgreSQL — bundled postgres:17 container alongside the app")
		[ "$c" = 1 ] && DB="sqlite" || DB="postgres"
	else
		DB="sqlite"
	fi
	case "$DB" in sqlite | postgres) ;; *) die "--db must be sqlite or postgres" ;; esac
	ui_ok "database: $DB"
}

ask_common() {
	ui_phase "3/6" "Settings"
	if [ -n "$ARG_PORT" ]; then
		PORT="$ARG_PORT"
	elif asked; then
		PORT=$(ui_input "Port" "8585")
	else
		PORT="8585"
	fi
	[[ "$PORT" =~ ^[0-9]+$ ]] && [ "$PORT" -ge 1 ] && [ "$PORT" -le 65535 ] ||
		die "invalid port: $PORT"

	# The server refuses logins over plain HTTP unless told otherwise,
	# loopback included, so this choice decides whether the first login
	# works at all.
	if [ -n "$ARG_ACCESS" ]; then
		ACCESS="$ARG_ACCESS"
	elif asked; then
		local c
		c=$(ui_choose "How will you open liseur-sync?" 1 \
			"From this machine or my home network, plain http:// (recommended to start)" \
			"Behind my own HTTPS reverse proxy (Caddy, nginx, Traefik…)")
		[ "$c" = 1 ] && ACCESS="local" || ACCESS="proxy"
	else
		ACCESS="local"
	fi
	case "$ACCESS" in local | proxy) ;; *) die "--access must be local or proxy" ;; esac

	local def_dir="$HOME/.local/share/liseur-sync"
	[ "$(id -u)" -eq 0 ] && def_dir="/opt/liseur-sync"
	if [ -n "$ARG_DIR" ]; then
		INSTALL_DIR="$ARG_DIR"
	elif asked; then
		INSTALL_DIR=$(ui_input "Install directory (compose.yaml + .env live here)" "$def_dir")
	else
		INSTALL_DIR="$def_dir"
	fi
	ui_ok "install dir: $INSTALL_DIR"
	if [ "$ACCESS" = local ]; then BIND=0.0.0.0; else BIND=127.0.0.1; fi
	if [ "$ACCESS" = local ]; then
		ui_ok "access: plain HTTP on port ${PORT}, reachable from your network"
	else
		ui_ok "access: http://127.0.0.1:${PORT} for your reverse proxy"
	fi
}

ask_library() {
	ui_phase "4/6" "Library"
	local path="$ARG_BOOKS"
	if [ -z "$path" ] && asked; then
		ui_dim "Point at a folder of EPUBs, or a Calibre library. It is mounted"
		ui_dim "read-only unless you allow uploads. Leave empty to skip."
		path=$(ui_input "Books folder" "")
	fi
	if [ -n "$path" ]; then
		path="${path/#\~/$HOME}"
		[ -d "$path" ] || die "books folder not found: $path"
		BOOKS=$(cd "$path" && pwd -P)
		case "$BOOKS" in *[:\"\\]*) die "a books path containing ':', '\"' or '\\' cannot be mounted by Docker: $BOOKS" ;; esac
		# The server runs as uid 65532; it needs to traverse and read.
		if [ -z "$(find "$BOOKS" -maxdepth 0 -perm -o+rx)" ]; then
			ui_warn "$BOOKS is not world-readable; the server (uid 65532) may see no books. Fix with: chmod -R o+rX '$BOOKS'"
		fi
		if asked && ui_confirm "Allow uploading and deleting books in this folder from the apps?" 0; then
			UPLOADS=1
		fi
		ui_ok "books: $BOOKS ($([ "$UPLOADS" = 1 ] && echo "read-write" || echo "read-only"))"
	else
		ui_dim "no books folder — add one later in Settings → Administration → Folders."
	fi

	if [ "$ARG_NARRATE" = no ]; then
		NARRATE=0
	elif ! asked && grep -Eq 'profiles: .*disabled|LISEUR_NARRATE_ENABLED: "false"' "$INSTALL_DIR/compose.override.yaml" 2>/dev/null; then
		NARRATE=0
	elif asked; then
		ui_dim "Narration syncs audiobooks to the text, word by word. It runs"
		ui_dim "locally and downloads each language model (~76 MB) on first use."
		ui_confirm "Enable audiobook narration?" 1 || NARRATE=0
	fi
	ui_ok "narration: $([ "$NARRATE" = 1 ] && echo on || echo off)"
}

# COMPOSE_CMD: resolved once (array) so ui_spin/gum can exec it directly
# — gum spin runs its arguments as a real command, not a shell function.
COMPOSE_CMD=()

resolve_compose() {
	if docker compose version >/dev/null 2>&1; then
		COMPOSE_CMD=(docker compose)
	elif command -v docker-compose >/dev/null 2>&1; then
		COMPOSE_CMD=(docker-compose)
	else
		die "docker compose (plugin or standalone) not found"
	fi
}

compose() {
	[ ${#COMPOSE_CMD[@]} -gt 0 ] || resolve_compose
	"${COMPOSE_CMD[@]}" "$@"
}

wait_healthz() {
	local url="http://127.0.0.1:${PORT}/healthz" i
	ui_info "waiting for ${url} …"
	for i in $(seq 1 60); do
		if curl -fsS "$url" >/dev/null 2>&1; then
			ui_ok "server is healthy"
			return 0
		fi
		sleep 1
	done
	ui_err "server did not become healthy within 60s."
	return 1
}

# app_service -> the compose service that runs the server for $DB
app_service() { [ "$DB" = "postgres" ] && echo app-pg || echo app-sqlite; }

# write_override writes compose.override.yaml, which compose merges over
# compose.yaml on every command run from the install dir. Everything the
# installer decides lives here, so a fresh compose.yaml never loses it.
write_override() {
	local f="$INSTALL_DIR/compose.override.yaml" app books
	app=$(app_service)
	if [ -z "$BOOKS" ] && [ -f "$f" ] && grep -q '^# books: ' "$f"; then
		# A re-run without --books keeps the folder mounted last time.
		BOOKS=$(sed -n 's/^# books: //p' "$f")
		grep -q "^# uploads: 1" "$f" && UPLOADS=1
		ui_dim "keeping books folder $BOOKS from the previous install"
	fi
	books="${BOOKS//\$/\$\$}" # compose interpolates '$'
	{
		echo "# Written by install.sh; re-running the installer rewrites it."
		[ -n "$BOOKS" ] && echo "# books: $BOOKS" && echo "# uploads: $UPLOADS"
		echo "services:"
		echo "  $app:"
		echo "    environment:"
		if [ "$NARRATE" = 0 ]; then
			echo '      LISEUR_NARRATE_ENABLED: "false"'
		fi
		if [ "$ACCESS" = local ]; then
			echo '      LISEUR_INSECURE_HTTP: "true"'
		else
			# shellcheck disable=SC2016 # compose interpolates it, not bash
			echo '      LISEUR_TRUSTED_PROXIES: "${LISEUR_DOCKER_SUBNET:-172.29.0.0/16}"'
		fi
		if [ -n "$BOOKS" ]; then
			echo "      LISEUR_FOLDER_ROOTS: \"$books\""
			echo "    volumes:"
			echo "      - \"$books:$books$([ "$UPLOADS" = 1 ] || echo ":ro")\""
		fi
	} >"$f"
	ui_ok "wrote compose.override.yaml"
}

install_docker() {
	ui_phase "5/6" "Install"
	mkdir -p "$INSTALL_DIR"
	local compose_file="$INSTALL_DIR/compose.yaml" refresh=0

	if [ -f "$compose_file" ] &&
		{ grep -q '^  liseur-narrate:' "$compose_file" ||
			! grep -q 'LISEUR_CACHE_DIR:' "$compose_file" ||
			{ [ "$DB" = "postgres" ] &&
				{ ! grep -q 'content-data:/data' "$compose_file" ||
					! grep -q 'content-init:' "$compose_file"; }; }; }; then
		if ! asked; then
			die "existing compose.yaml predates embedded narration or persistent storage; stop the old narration service and replace compose.yaml with the ${GIT_REF} version before upgrading"
		fi
		local legacy_choice
		legacy_choice=$(ui_choose \
			"compose.yaml must be refreshed for embedded narration and persistent storage" 1 \
			"Fetch a fresh copy from git ref '${GIT_REF}'" \
			"Abort")
		case "$legacy_choice" in
		1) refresh=1 ;;
		2) die "aborted by user" ;;
		esac
	elif [ -f "$compose_file" ] && asked; then
		local c
		c=$(ui_choose "compose.yaml already exists in $INSTALL_DIR" 1 \
			"Keep the existing file" \
			"Fetch a fresh copy from git ref '${GIT_REF}'" \
			"Abort")
		case "$c" in
		2) refresh=1 ;;
		3) die "aborted by user" ;;
		esac
	fi

	if [ ! -f "$compose_file" ] || [ "$refresh" = 1 ]; then
		local tmp
		tmp=$(mktemp)
		curl -fsSL "$COMPOSE_URL" -o "$tmp" || die "failed to fetch $COMPOSE_URL"
		if grep -q '^  liseur-narrate:' "$tmp" || ! grep -q "^  $(app_service):" "$tmp" || ! grep -q 'LISEUR_CACHE_DIR:' "$tmp"; then
			die "expected a Sync compose file with persistent storage and built-in narration"
		fi
		if [ "$refresh" = 1 ]; then
			cp -p "$compose_file" "$compose_file.bak"
			if grep -q '^  liseur-narrate:' "$compose_file"; then
				(cd "$INSTALL_DIR" && compose --profile "$DB" --profile disabled rm -sf liseur-narrate) ||
					die "could not remove the old narration container"
			fi
		fi
		# The install dir has no build context; the published image is
		# always used, so drop the `build:` line from the anchor. Publish
		# on the requested port instead of the file's default.
		sed -e '/^  build: \.$/d' \
			-e "s|ghcr.io/chmouel/liseur-sync:latest|${IMAGE_REPO}:${VERSION}|" \
			-e "s|\"127.0.0.1:8585:8585\"|\"${BIND}:${PORT}:8585\"|" \
			"$tmp" >"$compose_file"
		rm -f "$tmp"
		ui_ok "fetched compose.yaml ($GIT_REF)"
	fi

	# .env with secrets, mode 600
	local env_file="$INSTALL_DIR/.env"
	if [ ! -f "$env_file" ]; then
		{
			echo "# generated by install.sh on $(date -u +%Y-%m-%dT%H:%M:%SZ)"
			if [ "$DB" = "postgres" ]; then
				# hex-only: interpolated verbatim into the DSN by compose
				echo "POSTGRES_PASSWORD=$(rand_hex)"
			else
				# set anyway: compose.yaml references it in every profile
				echo "POSTGRES_PASSWORD="
			fi
		} >"$env_file"
		chmod 600 "$env_file"
		ui_ok "wrote .env"
	elif [ "$DB" = "postgres" ] && ! grep -q '^POSTGRES_PASSWORD=.' "$env_file"; then
		echo "POSTGRES_PASSWORD=$(rand_hex)" >>"$env_file"
		chmod 600 "$env_file"
		ui_ok "added POSTGRES_PASSWORD to existing .env"
	else
		ui_dim "keeping existing .env"
	fi

	write_override

	(cd "$INSTALL_DIR" && ui_spin "pulling images (this can take a minute)" \
		"${COMPOSE_CMD[@]}" --profile "$DB" pull) ||
		ui_warn "image pull failed; compose will try again on 'up'"

	(cd "$INSTALL_DIR" &&
		ui_spin "starting liseur-sync ($DB profile)" \
			"${COMPOSE_CMD[@]}" --profile "$DB" up -d) ||
		die "docker compose up failed"

	if ! wait_healthz; then
		(cd "$INSTALL_DIR" && compose --profile "$DB" logs --tail 40) || true
		die "check the logs above"
	fi
}

# ---------------------------------------------------------------- bootstrap

# app_container -> prints the running app container id
app_container() {
	(cd "$INSTALL_DIR" && compose --profile "$DB" ps -q "$(app_service)" 2>/dev/null) | head -n1
}

run_admin() {
	# docker exec -i keeps stdin open; compose's non-TTY exec closes it,
	# which would break the binary's password prompt.
	local cid
	cid=$(app_container)
	[ -n "$cid" ] || die "app container not found (is the stack up?)"
	docker exec -i "$cid" "$APP_BIN" admin "$@"
}

# add_books_folder <user> registers $BOOKS and grants it to <user>, so
# the library is not empty on first login.
add_books_folder() {
	local user="$1" name
	name=$(basename "$BOOKS")
	if run_admin add-folder -assign "$user" "$name" "$BOOKS"; then
		FOLDER_ADDED=1
		if [ "$UPLOADS" = 1 ]; then
			ui_dim "to accept uploads, tick \"Accepts uploads\" on this folder in Settings → Administration → Folders."
		fi
	else
		ui_warn "could not add $BOOKS (already added?). Check Settings → Administration → Folders."
	fi
}

bootstrap() {
	ui_phase "6/6" "First account"
	if ! asked; then
		ui_dim "non-interactive — open the URL below to create the first account."
		[ -z "$BOOKS" ] || ui_dim "then add $BOOKS in Settings → Administration → Folders."
		return 0
	fi
	if ! ui_confirm "Create your account now? (you can also do it in the browser)" 1; then
		[ -z "$BOOKS" ] || ui_dim "after signing up, add $BOOKS in Settings → Administration → Folders."
		return 0
	fi
	local name
	name=$(ui_input "Username" "${USER:-admin}")

	# The admin binary prompts for the password on the TTY itself; with
	# no controlling terminal it reads piped stdin instead. Redirect from
	# the tty when one exists so the prompt is interactive even when the
	# script's stdin was a pipe.
	local have_tty=0
	if (exec 3<>/dev/tty) 2>/dev/null; then
		exec 3>&-
		have_tty=1
		tty_restore # gum TUI may have left the terminal in raw mode
	fi

	ui_info "choose a password (at least 8 characters)."
	local created=0
	if [ "$have_tty" = 1 ]; then
		run_admin create-user "$name" </dev/tty && created=1
	else
		run_admin create-user "$name" && created=1
	fi
	if [ "$created" = 0 ]; then
		ui_warn "account not created — sign up in the browser instead."
		return 0
	fi
	run_admin grant-admin "$name" >/dev/null ||
		ui_warn "could not make $name an administrator; run: admin grant-admin $name"
	[ -z "$BOOKS" ] || add_books_folder "$name"
}

# ---------------------------------------------------------------- summary

summary() {
	local url="http://127.0.0.1:${PORT}/ui/" lan="" ip=""
	if [ "$ACCESS" = local ]; then
		if [ "$OS" = Linux ]; then
			ip=$({ hostname -I 2>/dev/null || ip -4 route get 1.1.1.1 2>/dev/null |
				sed -n 's/.* src \([0-9.]*\).*/\1/p'; } | awk '{print $1; exit}' || true)
		else
			ip=$(ipconfig getifaddr en0 2>/dev/null || true)
		fi
		[ -z "$ip" ] || lan="http://${ip}:${PORT}/ui/"
	fi

	local books_line="none — add one in Settings → Administration → Folders"
	if [ -n "$BOOKS" ]; then
		books_line="$BOOKS"
		[ "$FOLDER_ADDED" = 0 ] || books_line="$BOOKS (in your library, scanning now)"
	fi

	local access_note
	if [ "$ACCESS" = local ]; then
		access_note="  · Plain HTTP: fine at home, but passwords cross the network
    unencrypted. For access from outside, put an HTTPS reverse
    proxy in front and re-run with --access=proxy."
	else
		access_note="  · Point your HTTPS reverse proxy at 127.0.0.1:${PORT} and send
    X-Forwarded-Proto. Logins only work through the proxy."
	fi

	local narrate_note="  · Narration: off. Re-run interactively to enable."
	if [ "$NARRATE" = 1 ]; then
		narrate_note="  · Narration: language models download on demand on first use;
    open a book with its audiobook → Generate transcript."
	fi

	local open_lines="  Open      ${url}"
	[ -z "$lan" ] || open_lines="${open_lines}
            ${lan}  (other devices on your network)"

	ui_summary <<SUMMARY
${_c_bold}liseur-sync is up${_c_reset}

${open_lines}
  Books     ${books_line}
  Database  ${DB}

  Manage    cd ${INSTALL_DIR} && docker compose --profile ${DB} {ps,logs -f,pull,up -d,down}
  Admin     cd ${INSTALL_DIR} && docker compose --profile ${DB} exec $(app_service) ${APP_BIN} admin help

  Next steps
${access_note}
${narrate_note}
  · Readers: Settings → Devices sets up Liseur, KOReader and CrossPoint.
  · Backups: docs/deployment.md#backup
SUMMARY
	ui_ok "done — happy reading!"
}

# ---------------------------------------------------------------- main

main() {
	preflight
	choose_db
	ask_common
	ask_library
	install_docker
	bootstrap
	summary
}

main "$@"
