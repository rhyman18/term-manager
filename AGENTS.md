# Term Manager

Term Manager is a localhost web app that replaces many terminal tabs for a single developer. Every shell runs in a real PTY in the background, and the browser shows all sessions as a wall of live xterm.js thumbnails. Sessions can be maximized, organized into workspaces, and started from saved shortcuts. Read `PRODUCT.md` for product truth, `DESIGN.md` for the visual system, `.impeccable/surfaces/` for per-screen direction, and `README.md` for install and start-at-login steps per OS.

Stack: Laravel for Go v0.4.0 (beta, pinned) + Inertia v3 + Vue 3 + TypeScript + Tailwind 4 + Vite Plus, creack/pty, coder/websocket, xterm.js 6, SQLite. The server targets macOS and Linux (amd64/arm64); Windows only through WSL2.

## Project Layout

- `main.go` — snapshots the process environment before Laravel loads `.env`, refuses to run as root, works from its install folder (found by `deploy/term-manager.plist`), creates `.env` with an `APP_KEY` when it is missing (`bootstrap/env.go`), refuses to serve an unbuilt frontend, migrates before `serve` (`bootstrap/migrate.go`, after a backup when the database already holds data), and builds the terminal manager.
- `bootstrap/app.go` — application options: routes, middleware, drivers, migrations, commands, schedule, services. `bootstrap/database.go` resolves the SQLite path.
- `routes/web.go` — every route (pages, JSON endpoints, WebSocket). There are no API or broadcast routes.
- `handlers/<resource>/` — thin HTTP handlers: validate, call an action or store, respond.
- `actions/` — business operations that span tables or terminals (launch a workspace, close sessions, restore).
- `store/` — raw, parameterized SQL per table (`store/shortcuts.go`, …). The only place that talks to the database.
- `access/` — host allowlist, token login, one-time login links that only a program of the same OS user may use (`link.go`, `peer_*.go`), the browser opener (`browser.go`), auth middleware, security headers.
- `terminals/` — PTY sessions, replay ring buffer, OSC 133 and mode scanner, echo (sudo) watcher, WebSocket endpoint, shell integration scripts in `terminals/shell/`. OS-specific code lives in `*_darwin.go` / `*_linux.go`.
- `backup/` — daily `VACUUM INTO` backups.
- `commands/` — console commands (`token`) and the schedule.
- `database/migrations/` — forward-only migrations.
- `resources/js/` — `pages/` (Inertia pages `Dashboard`, `Manage`), `layouts/AppShell.vue` (persistent shell: sidebar, top bar and the terminal wall stay mounted across pages), `components/` (wall, tile, palette, mode bar, `manage/` tabs), `composables/` (`useWall.ts` wall store and FLIP animator, `useTerminal.ts` xterm + WebSocket + client-side status, `useDrag.ts` tile drag and drop), `lib/` (`api.ts`, `theme.ts`, `hotkeys.ts`, `status.ts`, with `*.test.ts` beside them).
- `tests/feature/` — HTTP feature tests using `tests.New(t)` (in-memory SQLite).
- `deploy/` — macOS LaunchAgent and Linux systemd user unit.

## Commands

- Install (checks Go and Node, `npm ci`, `npm run build`, `go build`, then asks whether to start at login and registers `deploy/` with `INSTALL_DIR` filled in): `./install.sh`. Never answer yes on the developer's machine while testing.
- Dev server (Air + Vite): `npm run dev`. Air restarts kill every PTY session, so never verify shutdown, exit codes or WebSocket `exit` messages under it.
- Run the real binary: `./term-manager`. When a Term Manager already answers on the port, it only opens the browser and exits. A start from a terminal opens the default browser on a one-time login link; a start under launchd, systemd, `npm run dev` or with redirected stdout does not. Point `HOME` (or `DATABASE_URL`) at a scratch folder when testing so the real database stays untouched.
- Database schema: the server migrates on start, after a backup when the database already holds data. `./term-manager migrate` does the same without serving. Under a service, a failed migration exits 0 (no restart loop) and a busy port exits 1 (retry).
- Print the permanent login URL: `./term-manager token` (for a browser that is not the default, or machines where no browser can open).
- Go tests: `go test ./...` (`go test -race ./...` before committing; filter with `-run`, e.g. `go test ./terminals -run TestEcho`)
- Linux compile gate (run from macOS before every Go commit): `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go vet ./... && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...`
- Vet / format Go: `go vet ./...`, `gofmt -w .`
- Frontend: `npm test` (Vitest via Vite Plus, `resources/js/lib/*.test.ts`), `npm run types:check` (vue-tsc), `npm run check` (Vite Plus lint + format), `npm run build`
- Framework docs for the installed version: `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`

The server listens on `127.0.0.1:7790` (`SERVER_HOST`, `SERVER_PORT`). Data lives in `~/.term-manager/term-manager.sqlite` unless `DATABASE_URL` is set.

## Hard Rules

- Never run `migrate:fresh`, `db:wipe` or destructive SQL against the real database. Tests use in-memory SQLite through `tests/tests.go`; keep it that way.
- Never log, print or store PTY input (it carries passwords), session environments, the login token, cookies, or `.env` values.
- Session shells get their environment from the snapshot taken in `main.go` before `laravel.Run`, filtered by `terminals.cleanEnv`. Never pass `os.Environ()` after startup to a shell: it contains `APP_KEY`.
- Bind only to `127.0.0.1`. Keep the host allowlist, the token check (`subtle.ConstantTimeCompare`), the WebSocket Origin check (reject empty Origin) and the CSP in place.
- The app refuses to run as root.
- Raw SQL only with placeholders, never string-built values. Shortcuts, groups and workspaces are soft-deleted (`deleted_at`).
- `~/.term-manager/` is 0700 and the database file 0600.

## Terminal and Platform Rules

- Every file in `terminals/` carries `//go:build darwin || linux`. Use `github.com/creack/pty` v1.1.24, never `/v2`.
- Do ioctls on the PTY master (termios, `TIOCGPGRP`, window size) through `ptmx.SyscallConn().Control`. Never call `ptmx.Fd()` after start: it turns the fd blocking.
- Kill with SIGHUP to the foreground process group only when `pgrp > 1 && pgrp != pid`, then the session group, then SIGKILL after 3 s.
- The read loop treats `io.EOF`, `syscall.EIO` and `os.ErrClosed` as a normal end.
- Shell integration emits OSC 133 (`A` prompt, `C` command start, `D;<exit>` command end) for zsh, bash and fish. Other shells run without it.
- Browser hotkeys come from `resources/js/lib/hotkeys.ts`: ⌘ on macOS, Ctrl+Shift on Linux/Windows. Never claim a bare Ctrl+letter or Alt+letter from the terminal, and avoid Ctrl+Shift+P/T/N/W/Q.

## Conventions

- Check the installed Laravel for Go docs before using a framework API; never guess from Laravel PHP or other Go frameworks. Use the skills in `.agents/skills/` for framework areas.
- Handler → action → store layering; keep handlers thin. Match sibling files before adding code.
- Idiomatic Go: explicit error checks, early returns, `slog` with context (session id, pid, exit code), no panics in request flow; goroutines that touch PTYs recover.
- Vue 3 `<script setup lang="ts">`, typed props matching the Go props, Inertia persistent layout for the shell, xterm `Terminal` objects wrapped in `markRaw`.
- Tailwind v4 tokens live in `resources/css/app.css`; no `tailwind.config.js`.
- No comments unless crucial, and then only tagged: `NOTE`, `TODO`, `FIXME`, `BUG`, `XXX`, `HACK`, `OPTIMIZE`, `REVIEW`, or `shortcut: <limit>, <when to upgrade>`.
- Conventional Commits, one commit per feature or fix, only after its tests and build pass. Do not push unless asked.

## UI Rules

- Read `PRODUCT.md` and `DESIGN.md` before changing UI. Calm graphite chrome; color only for status and focus.
- Terminal palette "Clear Dark" is defined in `resources/js/lib/theme.ts`; do not restyle terminals elsewhere.
- UI copy is Indonesian, except the session status words `idle` and `run`, which stay English.
- Check UI changes in a browser at 1920 and 2560 px wide.

## Before Committing

1. `go test -race ./...` and the Linux compile gate.
2. `npm test && npm run types:check && npm run check && npm run build` when frontend files changed.
3. For UI changes, look at the page in a browser.
