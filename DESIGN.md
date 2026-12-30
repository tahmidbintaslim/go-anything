---
name: go-anything
description: Port your app to Go, prove every route. A dark, precise developer-tool site whose product shot is a working replay.
colors:
  bg: "#0A0B0D"
  bg-1: "#101216"
  bg-2: "#15181D"
  term: "#07080A"
  line: "rgba(255,255,255,.08)"
  line-2: "rgba(255,255,255,.14)"
  ink: "#EDEEF0"
  ink-2: "#A3A9B2"
  ink-3: "#828994"
  bar-rest: "#3A3F47"
  go: "#00ADD8"
  go-ink: "#5FD0EE"
  legacy: "#E3A63E"
  ok: "#4CC38A"
  bad: "#F2705E"
typography:
  display:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "clamp(2.5rem, 6.4vw, 4.75rem)"
    fontWeight: 600
    lineHeight: 1
    letterSpacing: "-0.04em"
  headline:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "clamp(2rem, 4vw, 3rem)"
    fontWeight: 600
    lineHeight: 1.05
    letterSpacing: "-0.035em"
  lede:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "clamp(1.0625rem, 1.6vw, 1.25rem)"
    fontWeight: 400
    lineHeight: 1.5
  intro:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 400
    lineHeight: 1.55
  title:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.0625rem"
    fontWeight: 500
  stat:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 500
    lineHeight: 1.2
    letterSpacing: "-0.02em"
    fontFeature: "tnum"
  body:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.6
  label:
    fontFamily: "Geist, ui-sans-serif, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 500
  mono:
    fontFamily: "Geist Mono, ui-monospace, SFMono-Regular, Menlo, monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.65
rounded:
  xs: "3px"
  sm: "6px"
  md: "8px"
  chip: "10px"
  lg: "12px"
  window: "14px"
  full: "999px"
spacing:
  "1": "0.25rem"
  "2": "0.5rem"
  "3": "0.75rem"
  "4": "1rem"
  "5": "1.25rem"
  "6": "1.5rem"
  "8": "2rem"
  "12": "3rem"
  section: "6rem"
  section-wide: "8rem"
components:
  button:
    backgroundColor: "{colors.bg-1}"
    textColor: "{colors.ink}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    height: "2.5rem"
    padding: "0 1rem"
  button-hover:
    backgroundColor: "{colors.bg-2}"
  button-solid:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.bg}"
    rounded: "{rounded.md}"
    height: "2.5rem"
    padding: "0 1rem"
  button-copy:
    rounded: "{rounded.md}"
    height: "2rem"
    padding: "0 0.8rem"
  top-bar:
    backgroundColor: "rgba(10,11,13,.78)"
    textColor: "{colors.ink-2}"
    height: "3.5rem"
  tab:
    textColor: "{colors.ink-3}"
    typography: "{typography.label}"
    padding: "0.7rem 0.1rem"
  tab-selected:
    textColor: "{colors.ink}"
  install-box:
    backgroundColor: "{colors.bg-1}"
    rounded: "{rounded.lg}"
    width: "44rem"
  app-window:
    backgroundColor: "{colors.bg-1}"
    rounded: "{rounded.window}"
    width: "64rem"
  verify-log:
    backgroundColor: "{colors.term}"
    textColor: "{colors.ink-2}"
    typography: "{typography.mono}"
    padding: "0.9rem 1rem"
  route-side-legacy:
    backgroundColor: "rgba(227,166,62,.1)"
    textColor: "{colors.legacy}"
    rounded: "{rounded.full}"
    padding: "0.32rem 0.55rem"
  route-side-go:
    backgroundColor: "rgba(0,173,216,.12)"
    textColor: "{colors.go-ink}"
    rounded: "{rounded.full}"
    padding: "0.32rem 0.55rem"
  panel:
    backgroundColor: "{colors.bg-1}"
    rounded: "{rounded.lg}"
  result-pill:
    backgroundColor: "rgba(76,195,138,.1)"
    textColor: "{colors.ok}"
    rounded: "{rounded.sm}"
    padding: "0.35rem 0.55rem"
---

# Design System: go-anything

## Overview

**Creative North Star: "The Replay Console"**

The site is the category-standard developer-tool page played straight: near-black cool ground, hairline white-alpha rules, Geist and Geist Mono, and one working product shot instead of an illustration. Everything visible is something the tool actually does: a race between json-server and its Go port at the measured speeds, a grid of 174 recorded checks filling in, real `verify` output, a before and after table. The page earns trust by showing terminal output, not by decorating.

Density is calm. Large, tight-tracked headlines carry a second clause in a dimmer ink; everything below them is small, precise and mono where it is machine output. Color is almost absent, which is what lets the few semantic colors mean something: cyan is Go, amber is the legacy app, green and red are verdicts.

Depth is flat tonal layering (three near-black steps plus a darker terminal well) edged with 1px hairlines; a shadow exists only under the hero window.

**Key Characteristics:**
- Dark only: one cool near-black ground, no light theme on the landing page.
- One accent, Go cyan, reserved for anything that runs in Go.
- Hairline 1px white-alpha borders define every container.
- Mono for every string a machine would print; sans for everything a person would say.
- The product shot is live and data-driven, never a static mock.

## Colors

A cool near-black neutral ramp with four semantic hues that each carry exactly one meaning.

### Primary
- **Go Cyan** (`go`): the Go language's own blue. Fills the Go bars, the focus ring and text selection.
- **Go Cyan Ink** (`go-ink`): the lighter cyan used for Go-labelled text on dark (the "Go" route badge, chip subtitle, Go destination heading, loop step numbers, highlighted commands in file excerpts). Text gets this tint; fills get `go`.

### Secondary
- **Legacy Amber** (`legacy`): the old app. Express route badges before they move, the "Everything else, proxied" destination heading.

### Tertiary
- **Verdict Green** (`ok`): passed and confirmed states. `ok` lines, `exit 0` summaries, tested-stack result pills, the "Copied" button state, the check marks in "What verify compares".
- **Verdict Red** (`bad`): FAIL lines and mismatched response lines (a 14% red wash with `#FFB8AD` text).

### Neutral
- **Ground** (`bg`): page background and the translucent top bar base.
- **Raised** (`bg-1`): panels, buttons, command boxes, hero window.
- **Raised Hover** (`bg-2`): hover fills, inline code chips, pressed segmented buttons, benchmark tracks.
- **Terminal Well** (`term`): the verify log and the replay verdict block, one step darker than the ground.
- **Hairline** (`line`) and **Hairline Strong** (`line-2`): dividers and container borders; strong is used on interactive and floating surfaces.
- **Ink** (`ink`), **Ink Secondary** (`ink-2`), **Ink Tertiary** (`ink-3`): headline and emphasis text, body and nav text, captions, meta and the soft second clause of headlines.
- **Resting Bar** (`bar-rest`): benchmark bars for everything that is not Go.

### Named Rules
**The Go Means Go Rule.** Cyan appears only on things that run in Go or on focus and selection. Nothing else on the page is tinted cyan for decoration.

**The Amber Is Legacy Rule.** Amber marks the old app and nothing else. When a route moves to Go its badge transitions from amber to cyan; that transition is the story.

**The Verdict Rule.** Green and red are spent only on outcomes: pass/fail, matched/mismatched, done. They never decorate.

## Typography

**Display Font:** Geist (with ui-sans-serif, system-ui)
**Body Font:** Geist
**Label/Mono Font:** Geist Mono (with ui-monospace, SFMono-Regular, Menlo)

**Character:** One neo-grotesk family at four weights (400/500/600/700 loaded, 400-600 used) paired with its own mono, so prose and terminal output read as one voice.

### Hierarchy
- **Display** (600, clamp 2.5-4rem, line-height 1.04, -0.04em): the single hero headline, balanced.
- **Headline** (600, clamp 2-3rem, 1.05, -0.035em): section headings, max 22ch. The second clause sits in `ink-3` (`.soft`) as a quieter restatement.
- **Lede / Intro** (400, clamp 1.0625-1.25rem / 1.125rem): the paragraph under each heading, `ink-2`, max 40rem, `text-wrap: pretty`.
- **Title** (500, 1.0625rem): panel headings.
- **Stat** (500, 1.5rem, -0.02em, tabular): benchmark fact values.
- **Body** (400, 1rem, 1.6): running text; 0.9375rem in dense lists.
- **Label** (500, 0.8125-0.875rem): tabs, buttons, nav, small headings inside panels.
- **Mono** (400, 0.8125rem, 1.65-1.7): commands, routes, logs, responses, file excerpts, window title bars at 0.75rem.

### Named Rules
**The Machine Speaks Mono Rule.** Anything a program prints or a user types (routes, commands, status lines, JSON, flags) is Geist Mono. Human sentences never are.

**The Soft Second Clause Rule.** Headings are two short statements; the second is set in `ink-3`, same size and weight.

**The Tabular Numbers Rule.** Every measured number uses tabular figures.

## Layout

A single centered column, `max-width: 72rem`, with 1rem side gutters on phones and 2rem from 40rem up. The hero is two columns from 60rem: headline, one sentence and the agent buttons on the left, the race window on the right. Every section is left-aligned.

Sections have 5rem of vertical padding, 7.5rem from 60rem up. The proof section sits on a full-width `bg-1` band; the closing section takes a top hairline. The install page is one 50rem column. No horizontal page scroll: `overflow-x: clip` on html and body, `min-width: 0` on grid children.

Breakpoints in use: 23rem, 26rem, 30rem, 40rem, 48rem, 60rem.

## Elevation & Depth

Flat tonal layering by default: `bg` → `bg-1` → `bg-2`, with the darker `term` well sunk below the ground for terminal output. Hairline borders, not shadows, separate surfaces.

### Shadow Vocabulary
- **Product Shot** (`box-shadow: 0 40px 100px -40px rgba(0,0,0,.9), 0 0 0 1px rgba(0,0,0,.4)`): the hero window only.

The top bar is the one translucent surface: `rgba(10,11,13,.78)` with `backdrop-filter: saturate(140%) blur(10px)`.

### Named Rules
**The One Floater Rule.** Only the hero window casts a shadow. Everything else is flat with a hairline.

## Shapes

Gently rounded rectangles, never pills except for status badges. Radius grows with object size: 3px for bars and highlight marks, 5-6px for inline code and result pills, 8px for buttons and list buttons, 10px for agent buttons and segmented switches, 12px for panels and command boxes, 14px for the hero window, fully round for route badges and the dots inside them. Window title bars are plain: no traffic-light dots, just a mono label and a hairline beneath.

## Components

### Buttons
- **Shape:** 8px radius, 2.5rem tall (2rem in the top bar and for Copy), 1px `line-2` border.
- **Default:** `bg-1` fill, `ink` text, Geist 500 0.9375rem, optional 16px inline SVG icon.
- **Solid:** `ink` fill with `bg` text; hover goes to pure white. Used once per view: Install in the top bar.
- **Hover / Focus:** fill to `bg-2`, border to 24% white, 0.15s. Focus is a 2px `go` outline, 3px offset.
- **Copy:** copies the adjacent `<pre>`; on success reads "Copied" in `ok` with a green-tinted border for 1.6s.

### Navigation
Sticky 3.5rem top bar, translucent ground with blur, hairline bottom border. Brand (22px icon + 600 wordmark) left; `ink-2` text links (0.875rem) and a GitHub button right. Links lighten to `ink` on hover.

### Agent Buttons
Four equal links in a 2 by 2 grid (one row on the install page): the agent's own icon and its name, 10px radius, `bg-1`, 3.5rem tall. Each opens that agent with the setup request typed in; nothing is sent until the reader presses Enter. A line below links to the install page.

### Race Window (signature)
The product shot. Two lanes, `legacy` for json-server and `go` for its port, count three seconds of requests at the speeds measured in `examples/json-server`. Under them, in a `term` well, 174 cells turn `ok`, one per recorded request, with the request being checked named in mono. The markup is the finished state; script plays it once when seen and again on Replay.

### Before and After Table
One row per measurement, the old value in `legacy` and the new one in `go-ink`, each over a 6px bar scaled within its row. It includes the row where Go barely wins, and the caveat sits under it.

### Steps
Three numbered rows (a real sequence): a short sentence on the left, what the tool shows on the right. The third has a segmented switch between a failing and a fixed port.

### Segmented Switch
A `bg-1` tray with a hairline and 10px radius; the selected option sits on `bg-2`. Used for step 3, the phone comparison and the install page's tabs (full ARIA tablist with arrow keys there).

### Command Box
A 12px-radius box holding one mono `<pre>` with a Copy button.

### Comparison Table
Hairline rows, own column on `bg-1`. Each tool is named with its own icon, linked to its repository. It says where another tool is the better pick, and carries the date it was checked. Under 60rem a segmented control shows one tool at a time beside go-anything.

### Footer
Hairline top, `ink-3` 0.875rem text: one licence/privacy sentence left, a wrapping row of plain links right that lighten on hover.

### Motion
One authored moment, the Race Window; nothing else fades in on scroll. All transitions and animations are gated on `prefers-reduced-motion`; with reduced motion the window shows its finished state and no Replay button.

## Do's and Don'ts

### Do:
- **Do** reserve `go` / `go-ink` for Go and for focus/selection, `legacy` for the old app, and `ok` / `bad` for outcomes.
- **Do** set every command, route, status line and response in Geist Mono at 0.8125rem.
- **Do** separate surfaces with 1px `line` / `line-2` hairlines on the `bg` → `bg-1` → `bg-2` steps.
- **Do** show the product working (real recorded data, real numbers with their machine and caveat) rather than illustrating it.
- **Do** write headings as two clauses with the second in `ink-3`.
- **Do** gate every transition and animation on `prefers-reduced-motion` and keep tabs keyboard-operable.

### Don't:
- **Don't** use gradient washes, gradient blobs or glows behind the hero or sections; the ground is a flat `#0A0B0D`.
- **Don't** add logo walls, testimonial strips or grids of icon cards. Brand icons are for naming a tool the reader picks (agent buttons, comparison), never for implying endorsement.
- **Don't** add traffic-light dots to window title bars.
- **Don't** give a second element a large drop shadow; only the hero window floats.
- **Don't** introduce a second accent hue or tint decorative elements cyan.
