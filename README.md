# Term Manager

A localhost web app that replaces a stack of terminal tabs. Every shell runs in a real PTY on your machine, and the browser shows all of them as a wall of live thumbnails: move between tiles with the arrow keys and press Enter (or click a tile) to type into it, Esc to go back to the arrows (twice while a program such as vim runs; a maximized tile keeps Esc for the program), ⌘X / Ctrl+Shift+X to close a session (it asks first), double-click to maximize, group sessions into workspaces, and start saved shortcuts from the sidebar or the command palette (⌘K / Ctrl+Shift+K).

![The Term Manager wall: eight live sessions in two workspaces, one failed test run and one session waiting for a password](docs/screenshot.png)

- Runs on macOS and Linux (amd64 and arm64). On Windows, run the Linux build inside WSL2.
- Listens on `127.0.0.1:7790` only, behind a login. The browser it opens is already signed in.
- Data lives in SQLite at `~/.term-manager/term-manager.sqlite` (folder 0700, file 0600), with a daily backup in `~/.term-manager/backups/` (last 14 kept).
- Sessions stop when the server stops. After a restart, the wall offers to restore them in one click (the old screen content does not come back).

## Requirements

- Go 1.27 or newer, to build the binary.
- Node 22.18+, 24.11+ or 26+, only to build the frontend.
- The daily binary needs neither.

On Linux:

- Install Go from go.dev/dl. Fedora and RHEL set `GOTOOLCHAIN=local`, so their packaged Go refuses `go 1.27` in `go.mod`; run `go env -w GOTOOLCHAIN=auto` or use the official tarball.
- Install Node from nvm, fnm or NodeSource; distro packages are often too old.
- `gcc` is needed only for `go test -race`.

## Install

```bash
git clone <this repository> term-manager && cd term-manager
./install.sh
```

The script checks Go and Node, installs the frontend packages and builds the `term-manager` binary. Then it asks whether Term Manager should start when you log in (see [Start at login](#start-at-login)); the default is no.

## Run

```bash
./term-manager
```

Term Manager opens in your browser, already signed in. Press Ctrl+C to stop it.

On the first start it creates `.env` with a new `APP_KEY` and creates the database. On every start it brings the database schema up to date; when that changes a database that already holds data, a copy goes to `~/.term-manager/backups/` first. The app refuses to run as root.

On Linux and Windows, Chrome and Edge keep Ctrl+W, Ctrl+T and Ctrl+N for the browser tab. Install Term Manager as an app (the install button in Manage › Pengaturan, or the browser's install menu) so those keys reach the terminal. Another option is a Chromium app window: `chromium --app=http://127.0.0.1:7790/`. In Firefox, use fullscreen.

### Sign in again

Open `http://127.0.0.1:7790` and choose **Buka link masuk**. Term Manager opens a one-time login link (valid for 2 minutes) in your default browser. To sign in a browser that is not the default, or where no browser can open (over SSH, or on a machine without a desktop), run `./term-manager token` and open the URL it prints in that browser.

### Update

```bash
git pull && ./install.sh
```

Then stop Term Manager and run `./term-manager` again. With start at login on, the script restarts it for you.

## Start at login

At the end, `./install.sh` asks whether Term Manager should start automatically when you log in. Answer `y` and it registers a LaunchAgent (macOS) or a systemd user unit (Linux) and starts Term Manager in the background right away. When it is already set up, the script asks to restart it so the new version runs.

`./term-manager` still opens it: when Term Manager already runs in the background, the command only opens your browser, signed in. Logs go to `storage/logs/term-manager.log` on macOS and to `journalctl --user -u term-manager` on Linux.

To stop starting at login, remove the service file first, then stop the service (stopping it closes every session, including the one you type in):

```bash
rm -f ~/Library/LaunchAgents/term-manager.plist; launchctl bootout gui/$(id -u)/term-manager
```

```bash
systemctl --user disable term-manager; rm -f ~/.config/systemd/user/term-manager.service; systemctl --user daemon-reload; systemctl --user stop term-manager
```

On Linux the unit starts with the desktop session, so sessions get `DISPLAY`, `WAYLAND_DISPLAY` and `SSH_AUTH_SOCK`. Where no `graphical-session.target` runs (WSL2, i3 and similar window managers), the script uses `default.target` instead; with i3, also add `dbus-update-activation-environment --systemd DISPLAY WAYLAND_DISPLAY SSH_AUTH_SOCK` to the window manager config. Sessions stop at logout, the same as on macOS.

### Windows (WSL2)

Install and run Term Manager inside WSL2. `./term-manager` opens it in your Windows browser.

- To start it at login, set `[boot] systemd=true` in `/etc/wsl.conf` before you run `./install.sh`, then run `wsl --shutdown` in Windows and open the distro again.
- To keep the WSL VM running, set `instanceIdleTimeout=-1` in `.wslconfig`.

## Notes

- Every tile asks for its own sudo password, the same as separate Terminal tabs: sudo remembers per tty. Polkit dialogs (`pkexec`) appear on the desktop and are not shown in the tile.
- Powerline or Nerd Font prompts (p10k, agnoster, starship) need a Nerd Font installed on Linux and Windows. On macOS, the wall uses SF Mono from Terminal.app when it is there.
- Typed input is never logged or stored. Session shells start from the environment the server had at launch, without the values in `.env`.

## Development

```bash
npm run dev
```

Run `./install.sh` once first. `npm run dev` starts Air and Vite. Air restarts kill every PTY session, so check shutdown and exit codes with the built binary instead.

Checks:

```bash
go test -race ./...
```

```bash
npm test && npm run types:check && npm run check && npm run build
```

Tests use an in-memory SQLite database. Never run `migrate:fresh` or `db:wipe` against `~/.term-manager/term-manager.sqlite`: it holds your shortcuts and workspaces.

`AGENTS.md` has the project rules for contributors and coding agents.
