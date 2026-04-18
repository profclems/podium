---
title: Welcome to Podium
author: Podium Demo
theme: dark
transition: fade
---

# Welcome to Podium

### Present markdown slides in your terminal

Press `→` or `space` to continue

---

## Why Podium?

- Write slides in **markdown** — your favorite format
- Present from your **terminal** — no browser needed
- **Syntax highlighting** for code blocks
- **Live reload** — edit slides while presenting
- **Themes** — press `t` to cycle through them
- **Export to PDF** — via `podium serve` + browser print

---

## Code Blocks

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello from Podium! :rocket:")
}
```

Code is syntax-highlighted automatically. Emoji works too! :tada:

---

## Speaker Notes

Slides can have speaker notes — press `s` to toggle them.

Notes are separated from slide content with `???`

???

These are speaker notes! Only you can see them.

- Remember to mention the live reload feature
- Show the theme cycling
- Demo the code highlighting

---

## Incremental Reveals

These points appear one at a time — press `→` to reveal:

>- First: Podium parses your markdown
>- Second: It renders beautifully in the terminal
>- Third: You present like a pro

???

Incremental reveals use the `>-` prefix for list items.

---

## Navigation

| Key | Action |
|-----|--------|
| `→` `l` `space` | Next slide / reveal |
| `←` `h` `bksp` | Previous / hide reveal |
| `g` / `G` | First / Last slide |
| `1-9` | Jump to slide |
| `/` | Fuzzy search slides |
| `o` | Overview grid |
| `?` | Help overlay |

---

## Themes

Press `t` to cycle through themes:

- **Dark** — Tokyo Night inspired
- **Light** — Clean and bright
- **Dracula** — Purple and pink
- **Solarized** — Ethan Schoonover's classic
- **Nord** — Arctic, north-bluish

---

## Transitions

Podium supports slide transitions:

- `--transition fade` — Fade between slides
- `--transition slide-left` — Slide horizontally
- `--transition slide-up` — Slide vertically
- `--transition none` — Instant switch

<!-- transition: slide-left -->

---

## Slide Directives

This slide uses per-slide directives via HTML comments:

```markdown
<!-- transition: slide-left -->
<!-- background: #1a1b26 -->
<!-- align: center -->
```

Override theme, transitions, or background per slide.

---

## Diagram Support

```mermaid
graph LR
    A[Markdown] --> B[Parser]
    B --> C[Renderer]
    C --> D[Terminal]
    C --> E[Browser]
```

Uses `mmdc` if available, or renders as a text box.

---

## Frontmatter

Configure your deck at the top of the file:

```yaml
---
title: My Talk
author: Your Name
theme: dracula
transition: slide-left
---
```

CLI flags override frontmatter settings.

---

## Presenter Mode

Run with `--presenter` flag for a split view:

- Current slide on the left
- Speaker notes on the right
- Next slide preview
- Presentation timer

```
podium --presenter talk.md
```

---

## Serve in Browser

Export to PDF via the browser:

```
podium serve -p 3000 slides.md
```

- Full presentation in your browser
- Live reload on file changes
- Print to PDF with `Ctrl+P`
- Same themes, same navigation

---

## Getting Started

```bash
# Create a new presentation
podium init my-talk.md

# Present in terminal
podium my-talk.md

# Present with options
podium -t dracula --presenter my-talk.md

# Serve in browser for PDF export
podium serve my-talk.md
```

---

# Thank You! :sparkles:

### Built with Go + Bubbletea

`github.com/profclems/podium`

Press `q` to quit
