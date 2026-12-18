---
name: Term Manager
description: A broadcast-monitor wall of live terminal sessions for one developer on localhost.
colors:
  shell: "#12151c"
  rail: "#0d1015"
  wall: "#06080b"
  term: "#191d27"
  hair: "#222731"
  row-line: "#1a1e26"
  field: "#0b0d12"
  field-line: "#2a303c"
  raised-line: "#2f3644"
  umd: "#0c0e13"
  overlay: "#1a1e27"
  overlay-line: "#2c3240"
  fg: "#e0e0e0"
  fg-soft: "#cfd5dc"
  fg2: "#99a3ae"
  accent: "#67b5ed"
  on-accent: "#0b1a26"
  current: "#1b2a37"
  current-line: "#2f4a60"
  sel: "#16324a"
  highlight: "#273d4c"
  fail: "#df6c5a"
  fail-text: "#f08a7a"
  on-fail: "#1a0b09"
  warn: "#e5c872"
  done: "#79be7e"
  unread: "#67b5ed"
typography:
  headline:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans', sans-serif"
    fontSize: "16px"
    fontWeight: 600
  title:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans', sans-serif"
    fontSize: "14px"
    fontWeight: 600
  body:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans', sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: 1.4
  control:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans', sans-serif"
    fontSize: "12.5px"
    fontWeight: 500
    lineHeight: 1
  caption:
    fontFamily: "system-ui, -apple-system, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans', sans-serif"
    fontSize: "11.5px"
    fontWeight: 500
  label:
    fontFamily: "'Avenir Next Condensed', 'Roboto Condensed', 'Ubuntu Sans', 'Ubuntu Condensed', 'Noto Sans', 'DejaVu Sans Condensed', 'Arial Narrow', sans-serif"
    fontSize: "16px"
    fontWeight: 500
    lineHeight: "28px"
  mono:
    fontFamily: "'SF Mono', 'SFMono-Regular', Menlo, 'JetBrains Mono', 'Ubuntu Mono', 'DejaVu Sans Mono', monospace"
    fontSize: "12px"
  terminal:
    fontFamily: "'SF Mono Terminal', 'SF Mono', Menlo, 'JetBrains Mono', 'Cascadia Mono', 'Ubuntu Sans Mono', 'Ubuntu Mono', monospace"
    fontSize: "12px"
rounded:
  none: "0px"
  hint: "2px"
  kbd: "4px"
  tool: "5px"
  control: "6px"
  panel: "8px"
  dialog: "10px"
  pill: "999px"
spacing:
  tile-gap: "5px"
  xs: "4px"
  sm: "8px"
  md: "10px"
  lg: "16px"
  xl: "28px"
components:
  button:
    backgroundColor: "#ffffff08"
    textColor: "{colors.fg}"
    typography: "{typography.control}"
    rounded: "{rounded.control}"
    padding: "7px 10px"
  button-hover:
    backgroundColor: "#ffffff14"
  button-primary:
    backgroundColor: "{colors.hair}"
    textColor: "{colors.fg}"
    rounded: "{rounded.control}"
    padding: "7px 10px"
  button-primary-hover:
    backgroundColor: "{colors.field-line}"
  button-on:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
    rounded: "{rounded.control}"
  button-ghost:
    backgroundColor: "transparent"
    textColor: "{colors.fg2}"
    padding: "5px"
  button-danger-fill:
    backgroundColor: "{colors.fail}"
    textColor: "{colors.on-fail}"
    rounded: "{rounded.control}"
  input:
    backgroundColor: "{colors.field}"
    textColor: "{colors.fg}"
    typography: "{typography.body}"
    rounded: "{rounded.control}"
    padding: "7px 9px"
  nav-item:
    textColor: "{colors.fg-soft}"
    rounded: "{rounded.control}"
    padding: "8px"
  nav-item-current:
    backgroundColor: "{colors.current}"
    textColor: "#ffffff"
  workspace-tab:
    backgroundColor: "#ffffff06"
    textColor: "{colors.fg-soft}"
    rounded: "{rounded.pill}"
    padding: "6px 11px"
  workspace-tab-selected:
    backgroundColor: "{colors.current}"
    textColor: "#ffffff"
  tile:
    backgroundColor: "{colors.term}"
    rounded: "{rounded.none}"
  umd-strip:
    backgroundColor: "{colors.umd}"
    textColor: "{colors.fg}"
    typography: "{typography.label}"
    height: "28px"
  umd-strip-focused:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.on-accent}"
  umd-strip-cursor:
    backgroundColor: "{colors.hair}"
    textColor: "#ffffff"
  tally:
    backgroundColor: "#1b1f28"
    width: "10px"
  kbd:
    textColor: "{colors.fg2}"
    rounded: "{rounded.kbd}"
    padding: "3px 5px"
  palette:
    backgroundColor: "{colors.overlay}"
    textColor: "{colors.fg}"
    rounded: "{rounded.dialog}"
    width: "660px"
---

# Design System: Term Manager

## Overview

**Creative North Star: "The Multiviewer"**

Term Manager is a broadcast control-room monitor wall for shells. Every session is a live feed: a scaled 120×30 xterm.js screen sitting square on a near-black wall, its latest line resting on the strip below it, captioned by an under-monitor display (UMD) strip with a condensed name, a status word and a tally light. The chrome around it is graphite, quiet and dense, built for a 24" or 27" monitor glanced at all day beside an editor and then driven by keyboard.

Calm is the default state. Chrome carries no chroma at all; color appears only when a session has something to say (failed, waiting for a password, done, new output) or when the user has focused or selected something. The terminal is the content, so tiles get the brightest surface (the "Clear Dark" terminal background) and everything else steps down into darker graphite.

The world rejects two things explicitly: the rounded SaaS dashboard card and the neon-green hacker costume (no glow, no glitch, no green-on-black). UI copy is Indonesian; the session status words `idle` and `run` stay English by user decision.

**Key Characteristics:**
- Three-tone graphite shell (rail darkest-but-one, top bar and pages mid, wall darkest) separated by 1px hairlines, not shadows.
- Square tiles on a 5px gutter, each with a 28px UMD strip and a 10px tally light.
- Blue (#67b5ed) means focus, selection or an on-state; it is never a call-to-action fill.
- Status chroma is the only other color: red, yellow, green, blue.
- System UI type for chrome, a condensed face only on monitor labels, monospace for commands and paths.
- Desktop-only density: the app holds a 1100px minimum width and scrolls sideways below it.

## Colors

A near-neutral blue-graphite ramp with four signal colors taken from the terminal palette; chroma is reserved for status and focus.

### Primary
- **Tally Blue** (accent): the focus ring (2px outline on every `:focus-visible`), the typing tile's 3px frame and its lit strip, the selected-tile check, on-state toggle fills, the active Manage tab underline, drop-target outlines, the broadcast bar frame, the caret, and the rail's "Semua …" overflow links. It doubles as the **unread** status color (new output) because both mean "look here".

### Neutral
- **Wall Black** (wall): the monitor wall behind the tiles and the sticky workspace tab row. The darkest surface, so tiles read as lit screens.
- **Rail Graphite** (rail): left rail, maximized-tile title bar, Manage side panel, broadcast bar.
- **Shell Graphite** (shell): body, top bar, Manage page, sticky table headers.
- **Clear Dark Screen** (term): the terminal background, used only for tiles and xterm. It is the lightest large surface on screen on purpose.
- **Hairline** (hair): every structural 1px border, the kbd frame, and the neutral primary button fill.
- **Row Line** (row-line): table and list row separators, one step quieter than the hairline.
- **Field Well** (field) with **Field Line** (field-line): inputs, selects, search boxes sit recessed below the surface they are on. Field line also outlines the "Sesi baru" skeleton tile (dashed) and is the primary button's hover fill.
- **UMD Black** (umd): the caption strip under each tile; it lights to **accent** with on-accent text when the tile is typing, steps up to **hair** graphite with a white name under the navigate cursor, and turns **sel** when the tile is picked in broadcast or close mode.
- **Overlay Graphite** (overlay, overlay-line): the command palette and the drag ghost chip, the only floating panels.
- **Current Navy** (current, current-line): the "you are here" fill for the current nav item, selected workspace tab, active filter, row being edited, and hovered tile tools.
- **Selection Navy** (sel) and **Highlight** (highlight): bulk-selection bars and rows; text selection and the active palette item.
- Text: **fg** primary, **fg-soft** list and nav text, **fg2** secondary text, counts and icons, `#7d8792` placeholders.

### Status (signal colors)
- **Fail Red** (fail, text tint fail-text): exited non-zero or `gagal · exit n`; also the destructive fill and the close-mode pick.
- **Warn Yellow** (warn): waiting for a password, alerts, the restore banner title, broadcast password warning.
- **Done Green** (done): a long command finished; also the server "live" dot by the brand.
- **Unread Blue** (unread): new output in an unfocused tile.
Chip and badge backgrounds are the status color at 13% alpha (`22` suffix) with the color as text.

### Named Rules
**The Tally Rule.** Chroma on screen means a session state or the user's own focus or selection. A chrome element that is colored without either is a defect.

**The No Blue CTA Rule.** Blue is never a call-to-action fill. The primary action is the neutral raised button; blue fills only real on-states (Broadcast on, Tutup sesi mode on) and the selected-tile check.

**The Lit Screen Rule.** Tiles are the lightest surface (term) on the darkest one (wall). Never place chrome lighter than a terminal on the wall. The typing tile's lit strip and the navigate cursor's frame and strip are state, not chrome, and are the only exceptions.

## Typography

**Body Font:** system-ui (with -apple-system, Segoe UI, Ubuntu, Cantarell, Noto Sans)
**Label Font:** Avenir Next Condensed (with Roboto Condensed, Ubuntu Sans, Ubuntu Condensed, DejaVu Sans Condensed, Arial Narrow), set with `font-stretch: condensed`
**Mono Font:** SF Mono (with Menlo, JetBrains Mono, Ubuntu Mono, DejaVu Sans Mono); terminals use a bundled "SF Mono Terminal" face on macOS, falling back through a long cross-platform mono stack plus Symbols Nerd Font Mono.

**Character:** Native, compact tool type for chrome; the condensed face is the broadcast signature and appears only where a monitor is labelled.

### Hierarchy
- **Headline** (600, 16px): the Manage page title only.
- **Title** (600, 14px): brand name, maximized-tile title, side-panel and settings section headings, overlay strong lines.
- **Body** (400, 13px, 1.4): all default chrome text, nav and list rows, table cells. The palette input is 16px and palette items 13.5px.
- **Control** (500, 12.5px, line-height 1): button text, field labels, notes.
- **Caption** (500, 11.5px): rail section headings ("Workspace", "Shortcut"), filter group heads, palette group heads, kbd hints. Sentence case, never uppercase, no tracking.
- **Label** (condensed 500, 16px, 28px line): the session name on the UMD strip; the "Sesi baru" tile label uses condensed 600 at 17px, the drag ghost condensed 13px.
- **Mono** (12px; 11.5px in rail and list subtitles): commands, folders, cwd, broadcast input.
- **Terminal** (12px on macOS, 13px elsewhere): xterm content only.

### Named Rules
**The Condensed Means Monitor Rule.** The condensed label face names a monitor (tile strip, new-session tile, drag ghost). It does not appear in navigation, headings or buttons.

**The Tabular Count Rule.** Every count and status number uses `font-variant-numeric: tabular-nums` so tallies don't jitter as they change.

## Layout

A fixed app grid: a 224px rail spanning full height, a 47px top bar, and the main area. Chrome (rail, top bar, wall tabs, broadcast bar, maximized title bar, Manage, palette, toast) renders at `zoom: 0.9`, so every chrome size in this file is written at 100% and shows at 90%; the rail and top bar are 248px and 52px in their own units. Tiles and terminals are never zoomed. The wall grid holds `min-width: 820px` (an empty view shows only the Sesi baru tile, with the workspace run action in the tab row) (the zoomed tab row and broadcast bar match it), and Manage panels hold 852px; narrower windows scroll sideways (this is a desktop tool for 24" and 27" monitors, checked at 1920 and 2560px).

The wall pads 16px left, right and bottom. A sticky workspace tab row (16px top, 10px bottom) carries pill tabs on the left and the workspace action or close drop zone on the right. Tiles flow in a centered grid whose column count follows the number of tiles including the "Sesi baru" tile, `ceil(√tiles)` with at least 2: 2 columns up to 4 tiles, 3 up to 9, 4 up to 16, 5 up to 25. Tiles then take the largest width that keeps every row, name strip included, above the fold (and above the broadcast or close bar while a pick mode is on), down to 240px. A window too short for that gets extra columns first, and only past the widest grid at 240px does the wall scroll. At 1920px that is 829px tiles for one session and 412px for nine; an ordinary window resize changes tile size, not the column count (`resources/js/lib/grid.ts`). Below 360px the "Sesi baru" tile drops its hint line; below 300px tiles drop the second line of their stopped and close overlays and the focus hint. Tile gutter is 5px, the tightest spacing in the system, so the wall reads as one monitor bank. Tile aspect follows the terminal's measured 120×30 ratio (default 1.92). Thumbnails sink a short screen so its last line sits on the bottom row; full screens and alternate-screen apps (vim, less) fill the tile as they are, and the maximized view stays top-anchored. The thumbnail hides the xterm scrollbar. The skeleton "Sesi baru" tile always ends the grid; its bars scale with the tile (`cqi` units) and sit at the bottom, below the centered plus, label and hint.

A maximized tile fixes itself to the main area (47px from top, 224px from left), or the whole viewport in fullscreen, with a rail-colored title bar above the terminal and 10px/14px terminal inset.

Manage is a tabbed page: a header row with the title and underline tabs, then per tab a 220px filter column + table + 360px side form (Shortcut), a 320px list + editor (Workspace), a note + table (Sampah), or a 560px-max settings column (Pengaturan). Readable form columns cap at 420px (fields) and 760px (ordered lists).

Spacing rhythm is tight and mostly 4/8/10/16: 1–2px between list rows, 8–10px inside controls, 16–18px between rail sections and form fields, 20–28px page padding on Manage.

## Elevation & Depth

Flat and tonal. Depth comes from the graphite ladder (wall < rail < shell < term) and 1px hairlines. Shadows exist only on the things that float above the page; focus is drawn with outlines and frames, never a shadow or glow.

### Shadow Vocabulary
- **Palette drop** (`box-shadow: 0 20px 50px -20px #000`): the command palette dialog, over a `#05070ab3` backdrop.
- **Toast drop** (`box-shadow: 0 12px 30px -12px #000`): the bottom toast.

### Named Rules
**The Dim Not Lift Rule.** Tiles never gain shadow on hover. Hover brightens the screen (`brightness(1.12)`); a typing tile dims its siblings (`brightness(0.5)`) instead of raising itself, and entering typing pulses its scale once (0.99→1.008, 0.34s, `cubic-bezier(0.2, 0.8, 0.2, 1)`).

## Shapes

Two families. Monitors are square: tiles have no radius and no border, the UMD strip sits flush under the screen with a 1px black top line. Chrome is gently rounded: 6px for buttons, inputs and nav rows, 5px for tile tool buttons and the pick box, 4px for kbd, 7px for the top-bar search, 8px for the restore banner, broadcast bar, toast and ordered lists, 10px for the palette. Pills (999px) are reserved for workspace tabs, status chips, badges and the close drop zone. Dashed lines mean "a place to drop or create": the skeleton tile, drop targets (2px dashed blue), the close drop zone, and the "cut" divider in workspace lists.

## Components

### Buttons
Quiet and compact; every button is a bordered translucent chip with a 16px Tabler stroke icon (1.75 stroke) before the label.
- **Shape:** gently rounded (6px), 1px hairline border, 7px 10px padding, control type.
- **Default:** white at 3% over the surface; hover to 8%. Disabled at 40% opacity.
- **Primary (`pri`):** the neutral raised action (hairline fill, raised-line border), hover to field-line. Used for Kirim, Jalankan, Shortcut baru in Manage, toast actions.
- **On (`on`):** accent fill with dark navy text, only while a toggle is active (Broadcast, Tutup sesi mode).
- **Ghost:** borderless, fg2 text, 5px padding; for icon-only and inline quick actions.
- **Danger:** fail-text label on the default button; **Danger fill** (fail background, near-black text) only for the final confirm ("Ya, tutup").
- **Tile tools:** 26px square, 5px radius, translucent rail fill, revealed on tile hover or focus; the close tool turns red on hover.

### Chips
- **Status chips** in the top bar: pill, no border, status color at 13% fill with status-colored text and icon ("1 gagal", "1 perlu perhatian"). Clicking reveals the session.
- **Badges** on the maximized bar: same pill, neutral white-6% fill unless a status color applies.

### Cards / Containers
There are no cards. Grouping is done with hairline borders and surface steps. The only bordered panels are the restore banner (warn at 33% border, 6% fill, 8px), the ordered workspace list (hairline, 8px), and the broadcast bar (rail fill, accent border; hairline border in close mode).

### Inputs / Fields
- **Style:** recessed field-well fill, field-line border, 6px radius, 13px body text, 7px 9px padding. Selects use a custom 12px chevron in fg2. Caret and checkbox accent are blue.
- **Focus:** the global 2px blue outline; search boxes move their border to accent instead.
- **Error:** border turns fail red (`aria-invalid`), message below in a lighter red at 12px.

### Navigation
- **Rail:** brand row (name, green live dot, host in a kbd frame), page nav (Dinding, Manage) with counts and an attention dot, then Workspace and Shortcut sections with caption heads and accent "Semua … (n)" links. Rows are 13px fg-soft; hover is white-5%; current is the navy current fill with white text. Shortcut rows show a mono subtitle and reveal a play icon on hover.
- **Workspace tabs:** pills with name, a tally dot when the group needs attention, and a tabular count; selected is navy fill with a navy-line border.
- **Manage tabs:** borderless text tabs with a 2px accent underline when selected.

### UMD Strip and Tally (signature)
The under-monitor display that defines the world: 28px tall, UMD black, a 10px tally block on the left (dark `#1b1f28` when silent, filled with the status color when lit), the session name in the condensed label face, and the status text right-aligned in 12px fg2 (or the status color). Typing tile ("live", the loudest state on the wall): a 3px accent frame drawn over the tile edge, the strip lit accent with on-accent name (600) and status text, the tally set 3px in from the frame inside a 2px on-accent keyline so its status color still reads against the blue, and the other screens dimmed to 50%; no glow. Navigate cursor ("selected", always on screen in the default mode): a 3px fg frame drawn over the tile edge and the strip raised to hair graphite with a white name (600), quiet enough that status words and tallies keep their pull; status text and the tally keep their colors and the wall stays lit. On a picked tile the sel strip wins and the frame stays. White frame means selected, blue means typing; arrow keys move it, Enter types into it, Esc goes back to it (at a prompt at once; while a program runs, the first Esc reaches the program and a second within 400 ms leaves; a maximized or fullscreen tile gives Esc to the program, and only ⌘↵ or Dinding goes back to the wall), ⌘X (Ctrl+Shift+X off Mac) opens the close confirmation on the cursor, typing, maximized or fullscreen tile, and leaving a maximized tile lands the cursor on it. Picked tile (broadcast/close mode): strip goes to sel, and a 22px pick box in the corner fills blue (red in close mode). The tally also appears as a 4px stripe on the drag ghost chip and as 7px dots on tabs and nav.

### Overlays on a tile
Close confirmation and stopped state cover the screen (not the strip) with a translucent rail scrim, a 14px strong title, 13px fg2 text and an action row. The focus hint (how to type, maximize and go back to navigating) slides in at the tile's top right in a small 12px label with a navy border (5px radius) and fades out after about 4 seconds; under reduced motion it stays visible.

### Command Palette
A 660px dialog 110px from the top, overlay graphite, 10px radius, 16px borderless input over a hairline, caption group heads, 13.5px items with a mono subtitle on the right; the active item is the highlight fill.

### Motion
Short and functional: tile reorder uses a FLIP animation (220ms, `cubic-bezier(.2,.8,.2,1)`), screen brightness transitions over 0.25s, tile tools fade in over 0.15s. Under `prefers-reduced-motion` the focus pulse, hint animation, hover brightening and FLIP are off.

### App Icon
The manifest icons (192px and 512px, theme `#12151c`, background `#06080b`) were drawn by a pure-Python script with no external assets: a shell-graphite square, a 2×2 grid of `#2a303c` tiles with `#1e232c` strips, and one blue tally. No stock art and no AI-generated raster.

## Do's and Don'ts

### Do:
- **Do** keep chrome achromatic: shell, rail, wall, hairline and the white-alpha fills (3%, 5%, 8%) carry every non-status surface.
- **Do** light a tally (tile strip, tab dot, nav dot, chip) only for a real status: red failed, yellow warning or password, green done, blue new output.
- **Do** pair every status color with text (status word, chip label, `aria-label` or visually hidden text); status is never color-only.
- **Do** use the neutral `pri` button for the main action of a view and the `on` style only for toggles that are currently on.
- **Do** keep tiles square, borderless and 5px apart, each with its 28px UMD strip.
- **Do** show focus with the 2px blue ring (outline offset 2px for controls); tiles use a 3px frame drawn over their edge: fg with a hair-graphite strip for the navigate cursor, accent with a lit accent strip for the typing tile.
- **Do** write UI copy in Indonesian, keeping `idle` and `run` in English.
- **Do** check every surface at 1920 and 2560px wide.

### Don't:
- **Don't** fill a call-to-action with accent blue.
- **Don't** round tiles or put them in cards; radius belongs to chrome only.
- **Don't** use neon green, glows, scanlines or glitch effects; the terminal palette is "Clear Dark" from `theme.ts` and nowhere else restyles terminals.
- **Don't** use the condensed label face outside monitor labels.
- **Don't** lift tiles with shadows on hover; brighten or dim them.
- **Don't** add a mobile layout; below 1100px the page scrolls sideways.
