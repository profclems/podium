package renderer

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/glamour"
	glamourstyles "github.com/charmbracelet/glamour/styles"
	"github.com/charmbracelet/lipgloss"

	"github.com/profclems/podium/diagram"
	"github.com/profclems/podium/image"
)

// Theme defines the color scheme for the presentation.
type Theme struct {
	Name            string
	Background      lipgloss.Color
	Foreground      lipgloss.Color
	TitleColor      lipgloss.Color
	AccentColor     lipgloss.Color
	CodeBackground  lipgloss.Color
	ProgressBar     lipgloss.Color
	ProgressEmpty   lipgloss.Color
	StatusBar       lipgloss.Color
	StatusBarText   lipgloss.Color
	NotesBackground lipgloss.Color
	NotesForeground lipgloss.Color
	DimColor        lipgloss.Color
	SearchHighlight lipgloss.Color
}

var themes = map[string]Theme{
	"dark": {
		Name:            "dark",
		Background:      lipgloss.Color("#1a1b26"),
		Foreground:      lipgloss.Color("#c0caf5"),
		TitleColor:      lipgloss.Color("#7aa2f7"),
		AccentColor:     lipgloss.Color("#bb9af7"),
		CodeBackground:  lipgloss.Color("#24283b"),
		ProgressBar:     lipgloss.Color("#7aa2f7"),
		ProgressEmpty:   lipgloss.Color("#3b4261"),
		StatusBar:       lipgloss.Color("#24283b"),
		StatusBarText:   lipgloss.Color("#a9b1d6"),
		NotesBackground: lipgloss.Color("#1f2335"),
		NotesForeground: lipgloss.Color("#9aa5ce"),
		DimColor:        lipgloss.Color("#565f89"),
		SearchHighlight: lipgloss.Color("#e0af68"),
	},
	"light": {
		Name:            "light",
		Background:      lipgloss.Color("#f5f5f5"),
		Foreground:      lipgloss.Color("#343b58"),
		TitleColor:      lipgloss.Color("#34548a"),
		AccentColor:     lipgloss.Color("#5a4a78"),
		CodeBackground:  lipgloss.Color("#e9e9ed"),
		ProgressBar:     lipgloss.Color("#34548a"),
		ProgressEmpty:   lipgloss.Color("#d5d6db"),
		StatusBar:       lipgloss.Color("#e9e9ed"),
		StatusBarText:   lipgloss.Color("#343b58"),
		NotesBackground: lipgloss.Color("#e9e9ed"),
		NotesForeground: lipgloss.Color("#565a6e"),
		DimColor:        lipgloss.Color("#9699a3"),
		SearchHighlight: lipgloss.Color("#b15c00"),
	},
	"dracula": {
		Name:            "dracula",
		Background:      lipgloss.Color("#282a36"),
		Foreground:      lipgloss.Color("#f8f8f2"),
		TitleColor:      lipgloss.Color("#bd93f9"),
		AccentColor:     lipgloss.Color("#ff79c6"),
		CodeBackground:  lipgloss.Color("#44475a"),
		ProgressBar:     lipgloss.Color("#bd93f9"),
		ProgressEmpty:   lipgloss.Color("#44475a"),
		StatusBar:       lipgloss.Color("#44475a"),
		StatusBarText:   lipgloss.Color("#f8f8f2"),
		NotesBackground: lipgloss.Color("#383a59"),
		NotesForeground: lipgloss.Color("#6272a4"),
		DimColor:        lipgloss.Color("#6272a4"),
		SearchHighlight: lipgloss.Color("#f1fa8c"),
	},
	"solarized": {
		Name:            "solarized",
		Background:      lipgloss.Color("#002b36"),
		Foreground:      lipgloss.Color("#839496"),
		TitleColor:      lipgloss.Color("#268bd2"),
		AccentColor:     lipgloss.Color("#2aa198"),
		CodeBackground:  lipgloss.Color("#073642"),
		ProgressBar:     lipgloss.Color("#268bd2"),
		ProgressEmpty:   lipgloss.Color("#073642"),
		StatusBar:       lipgloss.Color("#073642"),
		StatusBarText:   lipgloss.Color("#93a1a1"),
		NotesBackground: lipgloss.Color("#073642"),
		NotesForeground: lipgloss.Color("#657b83"),
		DimColor:        lipgloss.Color("#586e75"),
		SearchHighlight: lipgloss.Color("#b58900"),
	},
	"nord": {
		Name:            "nord",
		Background:      lipgloss.Color("#2e3440"),
		Foreground:      lipgloss.Color("#d8dee9"),
		TitleColor:      lipgloss.Color("#88c0d0"),
		AccentColor:     lipgloss.Color("#b48ead"),
		CodeBackground:  lipgloss.Color("#3b4252"),
		ProgressBar:     lipgloss.Color("#88c0d0"),
		ProgressEmpty:   lipgloss.Color("#3b4252"),
		StatusBar:       lipgloss.Color("#3b4252"),
		StatusBarText:   lipgloss.Color("#e5e9f0"),
		NotesBackground: lipgloss.Color("#3b4252"),
		NotesForeground: lipgloss.Color("#81a1c1"),
		DimColor:        lipgloss.Color("#4c566a"),
		SearchHighlight: lipgloss.Color("#ebcb8b"),
	},
}

// GetTheme returns a theme by name. Falls back to "dark" if not found.
func GetTheme(name string) Theme {
	if t, ok := themes[name]; ok {
		return t
	}
	return themes["dark"]
}

// ThemeNames returns available theme names in sorted order.
func ThemeNames() []string {
	return slices.Sorted(maps.Keys(themes))
}

// Renderer handles rendering markdown slides to the terminal.
type Renderer struct {
	theme     Theme
	glamour   *glamour.TermRenderer
	width     int
	height    int
	codeTheme string
	footer    string
}

// New creates a new Renderer with the given theme and dimensions.
func New(themeName string, width, height int, opts ...Option) *Renderer {
	theme := GetTheme(themeName)
	r := &Renderer{
		theme:  theme,
		width:  width,
		height: height,
	}
	for _, opt := range opts {
		opt(r)
	}
	r.initGlamour()
	return r
}

// Option configures a Renderer.
type Option func(*Renderer)

// WithCodeTheme sets the chroma syntax highlighting theme.
func WithCodeTheme(theme string) Option {
	return func(r *Renderer) { r.codeTheme = theme }
}

// WithFooter sets the footer text shown in the status bar.
func WithFooter(footer string) Option {
	return func(r *Renderer) { r.footer = footer }
}

func (r *Renderer) initGlamour() {
	style := glamourstyles.DarkStyleConfig
	switch r.theme.Name {
	case "light":
		style = glamourstyles.LightStyleConfig
	case "dracula":
		style = glamourstyles.DraculaStyleConfig
	case "nord":
		style = glamourstyles.TokyoNightStyleConfig
	}

	opts := []glamour.TermRendererOption{
		glamour.WithStyles(style),
		glamour.WithWordWrap(r.contentWidth()),
		glamour.WithEmoji(),
	}
	if r.codeTheme != "" {
		opts = append(opts, glamour.WithChromaFormatter("terminal256"))
	}

	gr, _ := glamour.NewTermRenderer(opts...)
	r.glamour = gr
}

// SetSize updates the renderer dimensions.
func (r *Renderer) SetSize(width, height int) {
	r.width = width
	r.height = height
	r.initGlamour()
}

// Theme returns the current theme.
func (r *Renderer) Theme() Theme {
	return r.theme
}

// SetTheme changes the current theme.
func (r *Renderer) SetTheme(name string) {
	r.theme = GetTheme(name)
	r.initGlamour()
}

// Footer returns the configured footer text.
func (r *Renderer) Footer() string {
	return r.footer
}

func (r *Renderer) contentWidth() int {
	return max(r.width-8, 40)
}

// RenderSlide renders a slide's markdown content for display.
func (r *Renderer) RenderSlide(content string) string {
	if r.glamour == nil {
		return content
	}

	// Collect post-glamour substitutions (diagrams and images use placeholders
	// so their rendered output survives glamour's markdown processing).
	subs := make(map[string]string)

	content, diagramPH := diagram.ProcessMermaidBlocks(content, r.contentWidth())
	content = r.processImages(content, subs)

	rendered, err := r.glamour.Render(content)
	if err != nil {
		return content
	}

	rendered = strings.TrimRight(rendered, "\n ")

	// Substitute all placeholders post-glamour
	rendered = diagram.ReplacePlaceholders(rendered, diagramPH)
	for placeholder, replacement := range subs {
		// Replace the entire glamour-styled line containing the placeholder
		lines := strings.Split(rendered, "\n")
		var result []string
		for _, line := range lines {
			if strings.Contains(line, placeholder) {
				result = append(result, replacement)
			} else {
				result = append(result, line)
			}
		}
		rendered = strings.Join(result, "\n")
	}

	return rendered
}

// RenderSlideWithFragments renders a slide with only the visible fragments.
func (r *Renderer) RenderSlideWithFragments(content string, totalFragments, visibleFragments int) string {
	if totalFragments == 0 || visibleFragments >= totalFragments {
		return r.RenderSlide(content)
	}

	lines := strings.Split(content, "\n")
	var result []string
	fragIdx := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if (strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ")) && fragIdx < totalFragments {
			if fragIdx >= visibleFragments {
				result = append(result, "")
			} else {
				result = append(result, line)
			}
			fragIdx++
		} else {
			result = append(result, line)
		}
	}

	return r.RenderSlide(strings.Join(result, "\n"))
}

var imageRefRe = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)

var imageSeq uint64

func (r *Renderer) processImages(content string, subs map[string]string) string {
	return imageRefRe.ReplaceAllStringFunc(content, func(match string) string {
		submatches := imageRefRe.FindStringSubmatch(match)
		if len(submatches) < 3 {
			return match
		}
		alt := submatches[1]
		path := submatches[2]

		maxW := r.contentWidth()
		maxH := r.height / 2

		var rendered string
		var err error

		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
			rendered, err = image.RenderImageFromURL(path, maxW, maxH)
		} else {
			rendered, err = image.RenderImage(path, maxW, maxH)
		}

		if err != nil || rendered == "" {
			label := path
			if alt != "" {
				label = alt
			}
			return fmt.Sprintf("[Image: %s]", label)
		}

		imageSeq++
		placeholder := fmt.Sprintf("PODIUMIMG%016x", imageSeq)
		subs[placeholder] = rendered
		return "\n" + placeholder + "\n"
	})
}

// RenderTitleSlide renders a slide centered both horizontally and vertically.
func (r *Renderer) RenderTitleSlide(content string) string {
	rendered := r.RenderSlide(content)

	lines := strings.Split(rendered, "\n")
	contentHeight := len(lines)
	availHeight := r.height - 4

	if contentHeight < availHeight {
		topPad := (availHeight - contentHeight) / 2
		rendered = strings.Repeat("\n", topPad) + rendered
	}

	return rendered
}

// RenderNotes renders speaker notes.
func (r *Renderer) RenderNotes(notes string) string {
	if notes == "" {
		return ""
	}

	noteStyle := lipgloss.NewStyle().
		Foreground(r.theme.NotesForeground).
		Background(r.theme.NotesBackground).
		Padding(0, 1).
		Width(r.contentWidth())

	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(r.theme.AccentColor).
		Render("Speaker Notes")

	return noteStyle.Render(header + "\n" + notes)
}

// RenderNextSlidePreview renders a small preview of the next slide for presenter mode.
func (r *Renderer) RenderNextSlidePreview(content string) string {
	if content == "" {
		return ""
	}

	previewWidth := max(r.width/3-4, 20)

	lines := strings.Split(content, "\n")
	if len(lines) > 6 {
		lines = append(lines[:6], "...")
	}
	preview := strings.Join(lines, "\n")

	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(r.theme.DimColor).
		Foreground(r.theme.DimColor).
		Width(previewWidth).
		Padding(0, 1)

	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(r.theme.AccentColor).
		Render("Next")

	return header + "\n" + style.Render(preview)
}

// RenderSearchBar renders the search input bar.
func (r *Renderer) RenderSearchBar(query string) string {
	style := lipgloss.NewStyle().
		Background(r.theme.StatusBar).
		Foreground(r.theme.SearchHighlight).
		Width(r.width).
		Padding(0, 1)

	return style.Render("/ " + query + "█")
}

// RenderOverviewGrid renders a grid of slide thumbnails.
func (r *Renderer) RenderOverviewGrid(slides []string, current, cols int) string {
	if len(slides) == 0 {
		return ""
	}

	cellWidth := (r.width / cols) - 2
	if cellWidth < 20 {
		cellWidth = 20
		cols = max(r.width/(cellWidth+2), 1)
	}
	cellHeight := 8

	var rows []string
	for i := 0; i < len(slides); i += cols {
		var rowCells []string
		for j := range min(cols, len(slides)-i) {
			idx := i + j
			content := truncateLines(slides[idx], cellHeight-2, cellWidth-4)

			borderColor := r.theme.DimColor
			if idx == current {
				borderColor = r.theme.AccentColor
			}

			label := " " + strconv.Itoa(idx+1) + " "
			labelStyle := lipgloss.NewStyle().
				Bold(idx == current).
				Foreground(r.theme.Foreground)

			cell := lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(borderColor).
				Width(cellWidth).
				Height(cellHeight).
				Padding(0, 1).
				Render(content)

			rowCells = append(rowCells, labelStyle.Render(label)+"\n"+cell)
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, rowCells...))
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(r.theme.TitleColor).
		Padding(0, 1).
		Render("Slide Overview — Press Enter to select, Esc to cancel")

	grid := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return title + "\n\n" + grid
}

// ProgressBar renders a progress bar showing current position in the deck.
func (r *Renderer) ProgressBar(current, total int) string {
	if total <= 1 {
		return ""
	}

	barWidth := max(r.width-4, 10)
	filled := min(int(float64(current)/float64(total-1)*float64(barWidth)), barWidth)

	filledStyle := lipgloss.NewStyle().Foreground(r.theme.ProgressBar)
	emptyStyle := lipgloss.NewStyle().Foreground(r.theme.ProgressEmpty)

	bar := filledStyle.Render(strings.Repeat("━", filled)) +
		emptyStyle.Render(strings.Repeat("━", barWidth-filled))

	return lipgloss.NewStyle().Padding(0, 2).Render(bar)
}

// StatusBar renders the bottom status bar.
func (r *Renderer) StatusBar(current, total int, elapsed string, extra string) string {
	style := lipgloss.NewStyle().
		Background(r.theme.StatusBar).
		Foreground(r.theme.StatusBarText).
		Width(r.width)

	brandText := "podium"
	if r.footer != "" {
		brandText = r.footer
	}
	left := lipgloss.NewStyle().
		Padding(0, 1).
		Bold(true).
		Render(brandText)

	slideNum := lipgloss.NewStyle().
		Padding(0, 1).
		Render(strconv.Itoa(current+1) + "/" + strconv.Itoa(total))

	right := slideNum
	if elapsed != "" {
		timer := lipgloss.NewStyle().Padding(0, 1).Render(elapsed)
		right = timer + "  " + slideNum
	}
	if extra != "" {
		right = extra + "  " + right
	}

	gap := max(r.width-lipgloss.Width(left)-lipgloss.Width(right), 0)

	return style.Render(left + strings.Repeat(" ", gap) + right)
}

func truncateLines(s string, maxLines, maxWidth int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	for i, line := range lines {
		if len(line) > maxWidth {
			lines[i] = line[:maxWidth-1] + "…"
		}
	}
	return strings.Join(lines, "\n")
}
