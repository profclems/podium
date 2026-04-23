package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/profclems/podium/config"
	"github.com/profclems/podium/parser"
	"github.com/profclems/podium/presenter"
	"github.com/profclems/podium/scaffold"
	"github.com/profclems/podium/server"
	"github.com/profclems/podium/transition"
)

const version = "0.2.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		cmdInit(os.Args[2:])
	case "serve":
		cmdServe(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println("podium " + version)
	case "help", "--help", "-h":
		printUsage()
	default:
		cmdPresent(os.Args[1:])
	}
}

func cmdPresent(args []string) {
	cfg, _ := config.Load()

	pCfg := presenter.Config{
		Theme:      cfg.Theme,
		Transition: transition.TypeFromString(cfg.Transition),
		LiveReload: cfg.LiveReload,
	}

	var filePath string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-h", "--help":
			printUsage()
			os.Exit(0)
		case "-t", "--theme":
			i++
			if i < len(args) {
				pCfg.Theme = args[i]
			}
		case "--transition":
			i++
			if i < len(args) {
				pCfg.Transition = transition.TypeFromString(args[i])
			}
		case "-n", "--notes":
			pCfg.ShowNotes = true
		case "--no-reload":
			pCfg.LiveReload = false
		case "-s", "--slide":
			i++
			if i < len(args) {
				if n, err := strconv.Atoi(args[i]); err == nil && n > 0 {
					pCfg.StartSlide = n - 1
				}
			}
		case "--presenter":
			pCfg.PresenterMode = true
		default:
			if !strings.HasPrefix(args[i], "-") {
				filePath = args[i]
			} else {
				fmt.Fprintf(os.Stderr, "Unknown flag: %s\n", args[i])
				os.Exit(1)
			}
		}
	}

	if filePath == "" {
		fmt.Fprintln(os.Stderr, "Error: no file specified")
		printUsage()
		os.Exit(1)
	}

	if pCfg.PresenterMode {
		pCfg.ShowNotes = true
	}

	pCfg.FilePath = filePath

	deck, err := parser.ParseFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", filePath, err)
		os.Exit(1)
	}

	applyFrontmatter(deck, &pCfg, args)

	model := presenter.New(deck, pCfg)
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func applyFrontmatter(deck *parser.Deck, cfg *presenter.Config, args []string) {
	fm := deck.Frontmatter

	hasFlag := func(flags ...string) bool {
		return slices.ContainsFunc(args, func(arg string) bool {
			return slices.Contains(flags, arg)
		})
	}

	if fm.Theme != "" && !hasFlag("-t", "--theme") {
		cfg.Theme = fm.Theme
	}
	if fm.Transition != "" && !hasFlag("--transition") {
		cfg.Transition = transition.TypeFromString(fm.Transition)
	}
	if fm.CodeTheme != "" {
		cfg.CodeTheme = fm.CodeTheme
	}
	if fm.Footer != "" {
		cfg.Footer = fm.Footer
	}
}

func cmdInit(args []string) {
	path := "slides.md"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		path = args[0]
	}

	if _, err := os.Stat(path); err == nil {
		fmt.Fprintf(os.Stderr, "Error: %s already exists\n", path)
		os.Exit(1)
	}

	if err := scaffold.Init(path); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating %s: %v\n", path, err)
		os.Exit(1)
	}

	fmt.Printf("Created %s\n", path)
	fmt.Printf("Edit it, then run: podium %s\n", path)
}

func cmdServe(args []string) {
	cfg, _ := config.Load()
	port := 3000
	theme := cfg.Theme
	var filePath string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-p", "--port":
			i++
			if i < len(args) {
				if n, err := strconv.Atoi(args[i]); err == nil {
					port = n
				}
			}
		case "-t", "--theme":
			i++
			if i < len(args) {
				theme = args[i]
			}
		default:
			if !strings.HasPrefix(args[i], "-") {
				filePath = args[i]
			}
		}
	}

	if filePath == "" {
		fmt.Fprintln(os.Stderr, "Error: no file specified")
		fmt.Fprintln(os.Stderr, "Usage: podium serve [flags] <file.md>")
		os.Exit(1)
	}

	if _, err := os.Stat(filePath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Serving %s at http://localhost:%d\n", filePath, port)
	fmt.Println("Print to PDF from your browser for export")
	fmt.Println("Press Ctrl+C to stop")

	if err := server.Serve(filePath, port, theme); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`podium - present markdown slides in your terminal

Usage:
  podium [flags] <file.md>       Present slides
  podium init [file.md]          Create a new presentation
  podium serve [flags] <file.md> Serve slides in browser (+ PDF export)

Present flags:
  -t, --theme <name>       Set theme (dark, light, dracula, solarized, nord)
  --transition <type>      Set transition (none, fade, slide-left, slide-up)
  -n, --notes              Show speaker notes
  -s, --slide <number>     Start at slide number
  --no-reload              Disable live reload on file changes
  --presenter              Enable presenter mode (notes + next slide + timer)

Serve flags:
  -p, --port <number>      Set port (default: 3000)
  -t, --theme <name>       Set default theme

General:
  -v, --version            Show version
  -h, --help               Show this help

Navigation:
  → / l / n / space        Next slide (or reveal next fragment)
  ← / h / p / backspace    Previous slide (or hide fragment)
  home / g                 First slide
  end / G                  Last slide
  0-9                      Jump to slide (multi-digit, e.g. type 15)
  Mouse click / scroll     Navigate slides

Controls:
  s                        Toggle speaker notes
  t                        Cycle themes
  z                        Cycle zoom (compact / normal / spacious)
  f                        Toggle focus mode (hide all chrome)
  r                        Reset timer
  c                        Toggle timer
  /                        Search slides
  o                        Slide overview grid
  ?                        Show help
  q / esc                  Quit

Frontmatter (YAML at top of file):
  ---
  title: My Talk
  theme: dracula
  transition: slide-left
  ---

Slide directives (HTML comments):
  <!-- transition: fade -->
  <!-- background: #ff0000 -->

Incremental reveals:
  >- First point
  >- Second point
  >- Third point

Example:
  podium presentation.md
  podium -t dracula --transition fade slides.md
  podium --presenter talk.md
  podium serve -p 8080 slides.md
`)
}
