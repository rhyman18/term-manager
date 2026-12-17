# Product

## Platform

web

## Stack

Laravel for Go v0.4.0 (beta, pinned) serving an Inertia v3 + Vue 3 + TypeScript + Tailwind 4 frontend built with Vite Plus. Terminals are real PTYs (creack/pty) streamed over WebSockets (coder/websocket) into xterm.js 6. All data lives in SQLite. The server runs on macOS and Linux (amd64/arm64) with the same features; Windows users run the Linux build inside WSL2.

## Users

One developer (full-stack Go/PHP/JS) on a Mac or Linux desktop with an external 24" or 27" monitor. They keep 9 to 16 or more terminal sessions alive at once: npm dev servers (chii, 9router), SSH and Teleport (`tsh`) sessions to servers, Vim, and plain shells for folder work.

## Product Purpose

Replace a pile of Terminal.app tabs with one local web app where every session keeps running in the background and is visible at once. Success: reach any session in under 2 seconds and see immediately which sessions need attention (crashed, errored, waiting for a sudo password, finished).

## Positioning

A broadcast-monitor wall of live terminal thumbnails. Every session is on screen; attention shows only where something happened.

## Operating Context

Used all day beside the editor on a large external monitor, glanced at between tasks, then driven by keyboard. Localhost only, single user, behind a login token. Sessions die when the server restarts and come back with one click (Restore).

## Capabilities and Constraints

- Localhost-only (`127.0.0.1`) plus a token login; a web terminal is a full shell, so every security layer is mandatory.
- Everything is stored in SQLite under `~/.term-manager/`; shortcuts must never be lost (soft delete, trash, daily backups).
- Terminals run the user's real login shell (zsh with oh-my-zsh `awesomepanda` on the Mac; bash, zsh or fish on Linux) in the "Clear Dark" palette.
- `sudo` must work in every session on both operating systems, and a session waiting for a password is flagged.
- Hotkeys follow the browser's OS: ⌘ on macOS, Ctrl+Shift on Linux and Windows.
- UI copy is Indonesian.

## Brand Commitments

Terminal palette "Clear Dark" (background `#191d27`, foreground `#e0e0e0`). Calm graphite chrome; color appears only for status (red failed, yellow warning or password, green finished, blue new output) and for focus/selection (`#67b5ed`).

## Evidence on Hand

Approved interactive demo (direction A · Multiviewer): https://claude.ai/artifact/YRoVmZnGLLqF7nGJuRHN5V

## Product Principles

- Calm by default; color only for attention.
- The terminal is the content; chrome stays minimal.
- Keyboard-first; every common action has a hotkey or palette entry.
- User data is never lost.

## Accessibility & Inclusion

Every tile, tab and control is reachable by keyboard with visible focus. Status is never color-only (text in labels and `aria-label`). Animations respect `prefers-reduced-motion`. Anti-goals from the user: too busy a screen, and a "hacker" costume (neon green, glitch effects).
