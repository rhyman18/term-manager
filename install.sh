#!/bin/sh
set -eu

cd "$(dirname "$0")"

step() { printf '>>> %s\n' "$*"; }
fail() {
	printf 'ERROR: %s\n' "$*" >&2
	exit 1
}

[ "$(id -u)" -ne 0 ] || fail "run ./install.sh as your own user, not root."

case $(uname -s) in
Darwin | Linux) ;;
*) fail "Term Manager runs on macOS and Linux. On Windows, install it inside WSL2." ;;
esac
case $(uname -r) in
*Microsoft) fail "WSL1 is not supported. Switch the distro to WSL2: wsl --set-version <distro> 2" ;;
esac

command -v go >/dev/null 2>&1 ||
	fail "Go is not installed. Install Go 1.27 or newer from https://go.dev/dl, then run ./install.sh again."
command -v node >/dev/null 2>&1 ||
	fail "Node.js is not installed. Install Node 22.18+, 24.11+ or 26+ from https://nodejs.org, then run ./install.sh again."
command -v npm >/dev/null 2>&1 ||
	fail "npm is not installed. Install it with Node.js from https://nodejs.org (or your distro's npm package), then run ./install.sh again."
node -e 'const [major, minor] = process.versions.node.split(".").map(Number); process.exit(major >= 26 || (major === 24 && minor >= 11) || (major === 22 && minor >= 18) ? 0 : 1)' ||
	fail "Node $(node -v) is not supported. Install Node 22.18+, 24.11+ or 26+, then run ./install.sh again."

step "Checking Go"
go list -m >/dev/null 2>&1 ||
	fail "$(go version) cannot build Term Manager, which needs Go 1.27. Install it from https://go.dev/dl (on Go 1.21 or newer, running go env -w GOTOOLCHAIN=auto is enough), then run ./install.sh again."

step "Installing frontend packages"
npm ci --no-audit --no-fund --loglevel=error

step "Building the frontend"
npm run --silent build

step "Building term-manager"
if ! CGO_ENABLED=0 go build -trimpath -o term-manager.new .; then
	rm -f term-manager.new
	fail "go build failed; see the errors above."
fi
mv -f term-manager.new term-manager

dir=$(pwd -P)
uid=$(id -u)
launch_agent="$HOME/Library/LaunchAgents/term-manager.plist"
unit_dir="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"

ask() {
	[ -t 0 ] || return 1
	printf '%s ' "$1"
	read -r answer || return 1
	case $answer in
	[yY]*) return 0 ;;
	[nN]*) return 1 ;;
	*) [ "$2" = yes ] ;;
	esac
}

has_systemd() {
	command -v systemctl >/dev/null 2>&1 && systemctl --user show-environment >/dev/null 2>&1
}

service_file() {
	case $(uname -s) in
	Darwin) printf '%s' "$launch_agent" ;;
	*) printf '%s' "$unit_dir/term-manager.service" ;;
	esac
}

installed_at_login() {
	case $(uname -s) in
	Darwin) [ -f "$launch_agent" ] ;;
	*) [ -f "$unit_dir/term-manager.service" ] && has_systemd && systemctl --user is-enabled --quiet term-manager.service ;;
	esac
}

start_at_login() {
	case $dir in
	*[!A-Za-z0-9._/@+,:~-]*)
		printf 'WARNING: the folder path has spaces or symbols that a service file cannot hold. Move Term Manager to a folder with a plain path to start it at login.\n' >&2
		return 1
		;;
	esac

	if [ "$(uname -s)" = Darwin ]; then
		mkdir -p "$(dirname "$launch_agent")"
		sed "s#INSTALL_DIR#$dir#g" deploy/term-manager.plist >"$launch_agent.new"
		loaded=no
		launchctl print "gui/$uid/term-manager" >/dev/null 2>&1 && loaded=yes
		# NOTE: kickstart restarts inside launchd, so it finishes even when this
		# script runs in a Term Manager session that the restart closes.
		if [ $loaded = yes ] && cmp -s "$launch_agent.new" "$launch_agent"; then
			rm -f "$launch_agent.new"
			launchctl kickstart -k "gui/$uid/term-manager"
			return 0
		fi
		if [ $loaded = yes ] && [ "${TERM_PROGRAM:-}" = term-manager ]; then
			rm -f "$launch_agent.new"
			printf 'WARNING: the service file changed, and reloading it would close this session before it finishes. Run ./install.sh from another terminal app.\n' >&2
			return 1
		fi
		mv -f "$launch_agent.new" "$launch_agent"
		launchctl bootout "gui/$uid/term-manager" 2>/dev/null || true
		tries=0
		while launchctl print "gui/$uid/term-manager" >/dev/null 2>&1; do
			tries=$((tries + 1))
			[ "$tries" -le 70 ] || fail "launchd did not stop the old Term Manager."
			sleep 0.5
		done
		launchctl bootstrap "gui/$uid" "$launch_agent"
		return 0
	fi

	if ! has_systemd; then
		printf 'WARNING: systemd user services are not available here, so Term Manager cannot start at login.\n' >&2
		return 1
	fi
	target=$(sed -n 's/^WantedBy=//p' "$unit_dir/term-manager.service" 2>/dev/null || true)
	if [ -z "$target" ]; then
		target=graphical-session.target
		systemctl --user is-active --quiet graphical-session.target || target=default.target
	fi
	mkdir -p "$unit_dir"
	sed -e "s#INSTALL_DIR#$dir#g" -e "s#^WantedBy=.*#WantedBy=$target#" deploy/term-manager.service >"$unit_dir/term-manager.service"
	systemctl --user daemon-reload
	systemctl --user reenable --quiet term-manager.service
	systemctl --user restart term-manager.service
}

printf '\nInstalled.\n'
if installed_at_login; then
	if ask "Term Manager starts at login. Restart it now to use this version? Open sessions close; the wall offers to restore them. [Y/n]" yes; then
		step "Restarting Term Manager"
		start_at_login || true
	else
		printf 'Restart Term Manager soon: until then the old server runs with the new pages.\n'
		grep -qxF "WorkingDirectory=$dir" "$(service_file)" || grep -qF "<string>$dir</string>" "$(service_file)" ||
			printf 'Start at login still points at the old folder. Run ./install.sh again and answer y to fix it.\n'
	fi
elif ask "Start Term Manager automatically when you log in? [y/N]" no; then
	step "Starting Term Manager now and at every login"
	start_at_login || true
fi

printf '\nOpen Term Manager with:\n\n    ./term-manager\n\nIt opens in your browser, already signed in.\n'
