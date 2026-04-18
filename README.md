# Podium

Present markdown slides in your terminal.

Write your slides in a single markdown file, separate them with `---`, and present them with syntax highlighting, themes, transitions, diagrams, and more — all without leaving the terminal.

## Install

```bash
go install github.com/profclems/podium/cmd/podium@latest
```

Requires Go 1.22+.

## Quick Start

```bash
# Create a new presentation from a template
podium init my-talk.md

# Present it
podium my-talk.md

# Present with options
podium -t dracula --presenter my-talk.md

# Serve in browser (for PDF export via print)
podium serve my-talk.md
```

## Slide Format

Slides are separated by `---` on its own line. An optional YAML frontmatter block configures the deck:

```markdown
---
title: My Talk
author: Your Name
theme: dracula
transition: slide-left
code_theme: monokai
footer: My Company
---

# First Slide

Content here.

---

## Second Slide

More content.
```

### Speaker Notes

Add speaker notes after `???` on a slide. Toggle visibility with `s` during presentation.

```markdown
## My Slide

Visible content.

???

These notes are only visible to the presenter.
```

### Incremental Reveals

Lines starting with `>-` appear one at a time when advancing:

```markdown
## Key Points

>- First point (appears on first advance)
>- Second point (appears on next advance)
>- Third point
```

Lines with a `{.fragment}` suffix also work as incremental reveals.

### Slide Directives

HTML comments set per-slide overrides:

```markdown
<!-- transition: fade -->
<!-- background: #1a1b26 -->
<!-- align: center -->

## This Slide Has Custom Settings
```

### Mermaid Diagrams

Mermaid code blocks are rendered as box-drawing diagrams in the terminal and as full SVG graphics in the browser:

````markdown
```mermaid
graph LR
    A[Input] --> B[Process] --> C[Output]
```
````

Supported diagram types:
- `graph LR` / `graph TD` (flowcharts with branches)
- `sequenceDiagram` (participants, messages, dashed arrows)

### Images

Standard markdown images are supported in terminals with iTerm2 or Kitty image protocols:

```markdown
![Alt text](path/to/image.png)
![Remote](https://example.com/image.png)
```

Terminals without image support show a `[Image: filename]` placeholder.

## Commands

### `podium <file.md>`

Present slides in the terminal.

| Flag | Description |
|------|-------------|
| `-t, --theme <name>` | Set theme: `dark`, `light`, `dracula`, `solarized`, `nord` |
| `--transition <type>` | Set transition: `none`, `fade`, `slide-left`, `slide-up` |
| `-n, --notes` | Show speaker notes |
| `-s, --slide <n>` | Start at slide number |
| `--no-reload` | Disable live reload on file changes |
| `--presenter` | Presenter mode: split view with notes, next slide preview, and timer |

### `podium init [file.md]`

Create a new presentation from a template. Defaults to `slides.md`.

### `podium serve [flags] <file.md>`

Serve slides in a web browser with live reload. Print to PDF from the browser with `Ctrl+P`.

| Flag | Description |
|------|-------------|
| `-p, --port <n>` | Port number (default: 3000) |
| `-t, --theme <name>` | Default theme |

## Keyboard Shortcuts

### Navigation

| Key | Action |
|-----|--------|
| `→` / `l` / `n` / `Space` / `Enter` | Next slide or reveal next fragment |
| `←` / `h` / `p` / `Backspace` | Previous slide or hide fragment |
| `Home` / `g` | First slide |
| `End` / `G` | Last slide |
| `0-9` | Jump to slide (multi-digit: type `15`, jumps after 800ms) |
| Mouse click left/right half | Previous / Next slide |
| Scroll wheel | Navigate slides |

### Controls

| Key | Action |
|-----|--------|
| `s` | Toggle speaker notes |
| `t` | Cycle theme |
| `z` | Cycle zoom: compact / normal / spacious |
| `f` | Focus mode: hide status bar and progress bar |
| `r` | Reset timer |
| `c` | Pause/resume timer |
| `/` | Fuzzy search slides |
| `o` | Slide overview grid |
| `?` | Help overlay |
| `q` / `Esc` | Quit |

## Themes

Five built-in themes, cycled with `t`:

- **dark** — Tokyo Night inspired (default)
- **light** — Clean and bright
- **dracula** — Purple and pink
- **solarized** — Ethan Schoonover's classic
- **nord** — Arctic, north-bluish

Themes apply to both the terminal presenter and the browser via `podium serve`.

## Frontmatter Reference

| Field | Description |
|-------|-------------|
| `title` | Presentation title |
| `author` | Author name |
| `date` | Date string |
| `theme` | Default theme (`dark`, `light`, `dracula`, `solarized`, `nord`) |
| `transition` | Default transition (`none`, `fade`, `slide-left`, `slide-up`) |
| `code_theme` | Chroma syntax highlighting theme |
| `footer` | Text shown in the status bar instead of "podium" |

CLI flags override frontmatter values.

## Configuration

Podium reads defaults from `~/.config/podium/config.yaml`:

```yaml
theme: dark
transition: fade
live_reload: true
code_theme: monokai
```

CLI flags and frontmatter override config file values.

## Features

- **Markdown rendering** with syntax-highlighted code blocks and emoji (`:rocket:` etc.)
- **5 themes** with live cycling
- **Slide transitions** (fade, slide-left, slide-right, slide-up)
- **Speaker notes** with `???` delimiter
- **Incremental reveals** with `>-` prefix
- **Mermaid diagrams** rendered as Unicode box-drawing art
- **Image rendering** via iTerm2/Kitty inline image protocols
- **Live reload** on file save (terminal and browser)
- **Presenter mode** with split view: current slide, notes, next slide preview, timer
- **Focus mode** hides all chrome for maximum content area
- **Zoom levels** (compact/normal/spacious padding)
- **Fuzzy search** across slide content
- **Slide overview** grid with thumbnail previews
- **Mouse support** (click navigation, scroll wheel)
- **Multi-digit slide jump** (type a number, auto-jumps after timeout)
- **Per-slide directives** for transition, background, alignment overrides
- **YAML frontmatter** for deck-level configuration
- **Browser presentation** via `podium serve` with SSE live reload
- **PDF export** via browser print (`Ctrl+P`)
- **Title slide detection** with automatic vertical centering
- **Config file** for persistent defaults

## Project Structure

```
podium/
├── cmd/podium/main.go    CLI entry point
├── config/               YAML config file support
├── diagram/              Mermaid diagram parsing and box-drawing rendering
├── image/                iTerm2/Kitty inline image protocol
├── parser/               Markdown slide parser (frontmatter, directives, fragments)
├── presenter/            Bubbletea TUI model
├── renderer/             Glamour markdown rendering, themes, status bar
├── scaffold/             Template scaffolding for podium init
├── server/               HTTP server for browser presentation + SSE live reload
├── transition/           Slide transition animations
├── watcher/              File watcher for live reload
└── demo.md               Demo presentation
```

## Built With

- [Bubbletea](https://github.com/charmbracelet/bubbletea) — Terminal UI framework
- [Glamour](https://github.com/charmbracelet/glamour) — Markdown rendering
- [Lipgloss](https://github.com/charmbracelet/lipgloss) — Terminal styling
- [fsnotify](https://github.com/fsnotify/fsnotify) — File watching

## License

MIT
