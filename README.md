# Term Manager

A localhost web app that replaces a stack of terminal tabs. Every shell runs in a real PTY on your machine, and the browser shows all of them as a wall of live thumbnails: click a tile to type into it, double-click to maximize, group sessions into workspaces, and start saved shortcuts from the sidebar or the command palette (⌘K / Ctrl+Shift+K).

- Runs on macOS and Linux (amd64 and arm64). On Windows, run the Linux build inside WSL2.
- Listens on `127.0.0.1:7790` only, behind a login token.
- Data lives in SQLite at `~/.term-manager/term-manager.sqlite` (folder 0700, file 0600), with a daily backup in `~/.term-manager/backups/` (last 14 kept).
- Sessions stop when the server stops. After a restart, the wall offers to restore them in one click (the old screen content does not come back).

## Requirements

- Go 1.27 or newer, to build the binary.
- Node 22.18 or newer, only to build the frontend.
- The daily binary needs neither.

On Linux:

- Install Go from go.dev/dl. Fedora and RHEL set `GOTOOLCHAIN=local`, so their packaged Go refuses `go 1.27` in `go.mod`; run `go env -w GOTOOLCHAIN=auto` or use the official tarball.
- Install Node from nvm, fnm or NodeSource; distro packages are often too old.
- `gcc` is needed only for `go test -race`.

## Install

```bash
git clone <this repository> term-manager && cd term-manager
go mod download && npm ci
cp .env.example .env
npm run build && CGO_ENABLED=0 go build -trimpath -o term-manager .
./term-manager key:generate
./term-manager migrate
```

## Run

```bash
./term-manager
```

Then print the login URL and open it in your browser:

```bash
./term-manager token
```

The app refuses to run as root.

### Update

```bash
git pull && npm ci && npm run build && CGO_ENABLED=0 go build -trimpath -o term-manager .
./term-manager migrate
```

Then restart the server. The start-at-login services below run `migrate --force` on every start, so a restart is enough there.

On Linux and Windows, Chrome and Edge keep Ctrl+W, Ctrl+T and Ctrl+N for the browser tab. Install Term Manager as an app (the install button in Manage › Pengaturan, or the browser's install menu) so those keys reach the terminal. Another option is a Chromium app window: `chromium --app=http://127.0.0.1:7790/`. In Firefox, use fullscreen.

## Start at login

The folder that holds `term-manager`, `.env` and `public/` is the install folder. Replace `INSTALL_DIR` in the service file with its absolute path.

### macOS (LaunchAgent)

```bash
sed "s#INSTALL_DIR#$PWD#g" deploy/term-manager.plist > ~/Library/LaunchAgents/term-manager.plist
launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/term-manager.plist
```

Logs go to `storage/logs/term-manager.log`.

### Linux (systemd user unit)

```bash
mkdir -p ~/.config/systemd/user
sed "s#INSTALL_DIR#$PWD#g" deploy/term-manager.service > ~/.config/systemd/user/term-manager.service
systemctl --user daemon-reload && systemctl --user enable --now term-manager
```

The unit starts after the desktop session, so sessions get `DISPLAY`, `WAYLAND_DISPLAY` and `SSH_AUTH_SOCK`. Window managers without `graphical-session.target` (i3 and similar) need two changes:

- Set `WantedBy=default.target` in the unit.
- Add `dbus-update-activation-environment --systemd DISPLAY WAYLAND_DISPLAY SSH_AUTH_SOCK` to the window manager config.

Sessions stop at logout, the same as on macOS.

### Windows (WSL2)

Run the Linux build inside WSL2 and open `http://127.0.0.1:7790` in a Windows browser.

- For the systemd unit, set `[boot] systemd=true` in `/etc/wsl.conf`.
- To keep the WSL VM running, set `instanceIdleTimeout=-1` in `.wslconfig`.

## Notes

- Every tile asks for its own sudo password, the same as separate Terminal tabs: sudo remembers per tty. Polkit dialogs (`pkexec`) appear on the desktop and are not shown in the tile.
- Powerline or Nerd Font prompts (p10k, agnoster, starship) need a Nerd Font installed on Linux and Windows. On macOS, the wall uses SF Mono from Terminal.app when it is there.
- Typed input is never logged or stored. Session shells start from the environment the server had at launch, without the values in `.env`.

## Development

```bash
npm run dev
```

This starts Air and Vite. Air restarts kill every PTY session, so check shutdown and exit codes with the built binary instead.

Checks:

```bash
go test -race ./...
```

```bash
npm test && npm run types:check && npm run check && npm run build
```

Tests use an in-memory SQLite database. Never run `migrate:fresh` or `db:wipe` against `~/.term-manager/term-manager.sqlite`: it holds your shortcuts and workspaces.

`AGENTS.md` has the project rules for contributors and coding agents.
