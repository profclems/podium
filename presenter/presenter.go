package presenter

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"

	"github.com/profclems/podium/diagram"
	"github.com/profclems/podium/parser"
	"github.com/profclems/podium/renderer"
	"github.com/profclems/podium/transition"
	"github.com/profclems/podium/watcher"
)

type timerTickMsg time.Time
type jumpTimeoutMsg struct{}

// Mode represents the current UI mode.
type Mode int

const (
	ModePresent Mode = iota
	ModeSearch
	ModeOverview
)

// Config holds presenter configuration.
type Config struct {
	FilePath      string
	Theme         string
	Transition    transition.Type
	ShowNotes     bool
	LiveReload    bool
	PresenterMode bool
	StartSlide    int
	CodeTheme     string
	Footer        string
}

// Model is the bubbletea model for the slide presenter.
type Model struct {
	deck       *parser.Deck
	renderer   *renderer.Renderer
	config     Config
	current    int
	width      int
	height     int
	showNotes  bool
	showHelp   bool
	startTime  time.Time
	elapsed    time.Duration
	timerOn    bool
	transition transition.State
	quitting   bool

	mode           Mode
	searchQuery    string
	searchResults  []int
	searchCursor   int
	overviewCursor int
	overviewCols   int
	revealStep     map[int]int

	// Multi-digit slide jump
	jumpBuf  string
	jumpTime time.Time

	// Display
	zoomLevel int  // 0=normal, 1=compact, 2=spacious
	focusMode bool // hide chrome (status bar, progress bar)
}

// New creates a new presenter model.
func New(deck *parser.Deck, cfg Config) Model {
	return Model{
		deck:         deck,
		config:       cfg,
		current:      min(cfg.StartSlide, len(deck.Slides)-1),
		showNotes:    cfg.ShowNotes,
		startTime:    time.Now(),
		timerOn:      true,
		overviewCols: 3,
		revealStep:   make(map[int]int),
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		tea.SetWindowTitle("podium"),
		m.timerTick(),
	}
	if m.config.LiveReload {
		cmds = append(cmds, watcher.Watch(m.config.FilePath))
	}
	return tea.Batch(cmds...)
}

func (m Model) timerTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return timerTickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	case tea.MouseMsg:
		return m.handleMouse(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.renderer == nil {
			m.renderer = renderer.New(m.config.Theme, m.width, m.height,
				renderer.WithCodeTheme(m.config.CodeTheme),
				renderer.WithFooter(m.config.Footer),
			)
		} else {
			m.renderer.SetSize(m.width, m.height)
		}
		return m, nil
	case transition.TickMsg:
		return m.handleTransitionTick(msg)
	case watcher.FileChangedMsg:
		return m.handleFileChanged()
	case timerTickMsg:
		if m.timerOn {
			m.elapsed = time.Since(m.startTime)
		}
		return m, m.timerTick()
	case jumpTimeoutMsg:
		if m.jumpBuf != "" {
			if n, err := strconv.Atoi(m.jumpBuf); err == nil {
				m.jumpBuf = ""
				return m.goToSlide(n - 1)
			}
			m.jumpBuf = ""
		}
		return m, nil
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		m.quitting = true
		return m, tea.Quit
	}

	switch m.mode {
	case ModeSearch:
		return m.handleSearchKey(msg)
	case ModeOverview:
		return m.handleOverviewKey(msg)
	default:
		return m.handlePresentKey(msg)
	}
}

func (m Model) handlePresentKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.showHelp {
		m.showHelp = false
		return m, nil
	}

	switch msg.String() {
	case "q", "esc":
		m.quitting = true
		return m, tea.Quit
	case "right", "l", "n", " ", "enter", "pgdown":
		return m.nextSlideOrReveal()
	case "left", "h", "p", "backspace", "pgup":
		return m.prevSlideOrReveal()
	case "home", "g":
		return m.goToSlide(0)
	case "end", "G":
		return m.goToSlide(len(m.deck.Slides) - 1)
	case "s":
		m.showNotes = !m.showNotes
		return m, nil
	case "t":
		m.cycleTheme()
		return m, nil
	case "r":
		m.startTime = time.Now()
		m.elapsed = 0
		return m, nil
	case "c":
		m.timerOn = !m.timerOn
		return m, nil
	case "?":
		m.showHelp = true
		return m, nil
	case "/":
		m.mode = ModeSearch
		m.searchQuery = ""
		m.searchResults = nil
		m.searchCursor = 0
		return m, nil
	case "o":
		m.mode = ModeOverview
		m.overviewCursor = m.current
		return m, nil
	case "z":
		m.zoomLevel = (m.zoomLevel + 1) % 3
		return m, nil
	case "f":
		m.focusMode = !m.focusMode
		return m, nil
	}

	// Number keys — buffer for multi-digit jump (e.g. type "15" then wait)
	if k := msg.String(); len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
		// Don't start with 0
		if m.jumpBuf == "" && k[0] == '0' {
			return m, nil
		}
		m.jumpBuf += k
		m.jumpTime = time.Now()
		return m, tea.Tick(800*time.Millisecond, func(t time.Time) tea.Msg {
			return jumpTimeoutMsg{}
		})
	}

	return m, nil
}

func (m Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModePresent
		return m, nil
	case "enter":
		if len(m.searchResults) > 0 {
			m.current = m.searchResults[m.searchCursor]
		}
		m.mode = ModePresent
		return m, nil
	case "tab", "ctrl+n":
		if len(m.searchResults) > 0 {
			m.searchCursor = (m.searchCursor + 1) % len(m.searchResults)
		}
		return m, nil
	case "shift+tab", "ctrl+p":
		if len(m.searchResults) > 0 {
			m.searchCursor = (m.searchCursor + len(m.searchResults) - 1) % len(m.searchResults)
		}
		return m, nil
	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.updateSearch()
		}
		return m, nil
	default:
		if k := msg.String(); len(k) == 1 {
			m.searchQuery += k
			m.updateSearch()
		}
		return m, nil
	}
}

func (m *Model) updateSearch() {
	if m.searchQuery == "" {
		m.searchResults = nil
		m.searchCursor = 0
		return
	}

	sources := make([]string, len(m.deck.Slides))
	for i, s := range m.deck.Slides {
		sources[i] = s.Content
	}

	matches := fuzzy.Find(m.searchQuery, sources)
	m.searchResults = make([]int, len(matches))
	for i, match := range matches {
		m.searchResults[i] = match.Index
	}
	m.searchCursor = 0
}

func (m Model) handleOverviewKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.deck.Slides)

	switch msg.String() {
	case "esc", "o", "q":
		m.mode = ModePresent
	case "enter":
		m.current = m.overviewCursor
		m.mode = ModePresent
	case "right", "l":
		m.overviewCursor = min(m.overviewCursor+1, total-1)
	case "left", "h":
		m.overviewCursor = max(m.overviewCursor-1, 0)
	case "down", "j":
		m.overviewCursor = min(m.overviewCursor+m.overviewCols, total-1)
	case "up", "k":
		m.overviewCursor = max(m.overviewCursor-m.overviewCols, 0)
	case "home", "g":
		m.overviewCursor = 0
	case "end", "G":
		m.overviewCursor = total - 1
	}
	return m, nil
}

func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch msg.Button {
	case tea.MouseButtonWheelDown:
		return m.nextSlideOrReveal()
	case tea.MouseButtonWheelUp:
		return m.prevSlideOrReveal()
	case tea.MouseButtonLeft:
		if msg.Action == tea.MouseActionRelease {
			if msg.X < m.width/2 {
				return m.prevSlideOrReveal()
			}
			return m.nextSlideOrReveal()
		}
	}
	return m, nil
}

func (m Model) nextSlideOrReveal() (tea.Model, tea.Cmd) {
	slide := m.deck.Slides[m.current]
	if n := len(slide.Fragments); n > 0 {
		if cur := m.revealStep[m.current]; cur < n {
			m.revealStep[m.current] = cur + 1
			return m, nil
		}
	}
	if m.current >= len(m.deck.Slides)-1 {
		return m, nil
	}
	return m.navigateTo(m.current+1, 1)
}

func (m Model) prevSlideOrReveal() (tea.Model, tea.Cmd) {
	slide := m.deck.Slides[m.current]
	if len(slide.Fragments) > 0 {
		if cur := m.revealStep[m.current]; cur > 0 {
			m.revealStep[m.current] = cur - 1
			return m, nil
		}
	}
	if m.current <= 0 {
		return m, nil
	}
	return m.navigateTo(m.current-1, -1)
}

func (m Model) goToSlide(n int) (tea.Model, tea.Cmd) {
	if n < 0 || n >= len(m.deck.Slides) || n == m.current {
		return m, nil
	}
	dir := 1
	if n < m.current {
		dir = -1
	}
	return m.navigateTo(n, dir)
}

func (m Model) navigateTo(target, direction int) (tea.Model, tea.Cmd) {
	transType := m.config.Transition

	if target < len(m.deck.Slides) {
		if d := m.deck.Slides[target].Directive.Transition; d != "" {
			transType = transition.TypeFromString(d)
		}
	}

	if transType == transition.None {
		m.current = target
		return m, nil
	}

	oldContent := m.renderSlideContent(m.current)
	m.current = target
	newContent := m.renderSlideContent(m.current)

	if transType == transition.SlideLeft && direction < 0 {
		transType = transition.SlideRight
	} else if transType == transition.SlideRight && direction < 0 {
		transType = transition.SlideLeft
	}

	m.transition = transition.State{
		Active:    true,
		Type:      transType,
		Step:      0,
		OldFrame:  oldContent,
		NewFrame:  newContent,
		Direction: direction,
	}
	return m, transition.Tick(1)
}

func (m Model) handleTransitionTick(msg transition.TickMsg) (tea.Model, tea.Cmd) {
	if !m.transition.Active {
		return m, nil
	}
	m.transition.Step = msg.Step
	if msg.Step >= transition.Steps {
		m.transition.Active = false
		return m, nil
	}
	return m, transition.Tick(msg.Step + 1)
}

func (m Model) handleFileChanged() (tea.Model, tea.Cmd) {
	newDeck, err := parser.ParseFile(m.config.FilePath)
	if err != nil {
		return m, watcher.Watch(m.config.FilePath)
	}
	m.deck = newDeck
	m.current = min(m.current, len(m.deck.Slides)-1)
	diagram.ClearCache()
	return m, watcher.Watch(m.config.FilePath)
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}
	if m.renderer == nil {
		return "Loading..."
	}

	switch m.mode {
	case ModeSearch:
		return m.renderSearchView()
	case ModeOverview:
		return m.renderOverviewView()
	default:
		if m.showHelp {
			return m.renderHelp()
		}
		if m.config.PresenterMode {
			return m.renderPresenterMode()
		}
		return m.renderPresentView()
	}
}

func (m Model) renderPresentView() string {
	slideContent := m.renderSlideContent(m.current)
	if m.transition.Active {
		slideContent = m.transition.Render(m.width, m.slideHeight())
	}

	body := slideContent
	if m.showNotes && !m.focusMode {
		if notes := m.deck.Slides[m.current].Notes; notes != "" {
			body = lipgloss.JoinVertical(lipgloss.Left, body, m.renderer.RenderNotes(notes))
		}
	}

	if m.focusMode {
		// Full screen — no chrome
		bodyHeight := lipgloss.Height(body)
		if bodyHeight < m.height {
			body += strings.Repeat("\n", m.height-bodyHeight)
		}
		return body
	}

	bodyHeight := lipgloss.Height(body)
	available := m.height - 2
	if bodyHeight < available {
		body += strings.Repeat("\n", available-bodyHeight)
	}

	return body + "\n" +
		m.renderer.ProgressBar(m.current, len(m.deck.Slides)) + "\n" +
		m.renderer.StatusBar(m.current, len(m.deck.Slides), m.timerStr(), m.statusExtra())
}

func (m Model) renderPresenterMode() string {
	theme := m.renderer.Theme()

	leftWidth := m.width * 2 / 3
	rightWidth := m.width - leftWidth

	leftPane := lipgloss.NewStyle().
		Width(leftWidth).
		Height(m.height - 2).
		Render(m.renderSlideContent(m.current))

	var rightSections []string

	if m.timerOn {
		timerStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(theme.TitleColor).
			Padding(1, 1)
		rightSections = append(rightSections, timerStyle.Render(formatDuration(m.elapsed)))
	}

	slide := m.deck.Slides[m.current]
	if slide.Notes != "" {
		noteHeader := lipgloss.NewStyle().Bold(true).Foreground(theme.AccentColor).Render("Notes")
		noteBody := lipgloss.NewStyle().
			Foreground(theme.NotesForeground).
			Width(rightWidth-4).
			Padding(0, 1).
			Render(slide.Notes)
		rightSections = append(rightSections, noteHeader+"\n"+noteBody)
	}

	if m.current < len(m.deck.Slides)-1 {
		rightSections = append(rightSections, m.renderer.RenderNextSlidePreview(m.deck.Slides[m.current+1].Content))
	}

	rightPane := lipgloss.NewStyle().
		Width(rightWidth).
		Height(m.height-2).
		BorderLeft(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(theme.DimColor).
		Padding(0, 1).
		Render(lipgloss.JoinVertical(lipgloss.Left, rightSections...))

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	return body + "\n" +
		m.renderer.ProgressBar(m.current, len(m.deck.Slides)) + "\n" +
		m.renderer.StatusBar(m.current, len(m.deck.Slides), m.timerStr(), "PRESENTER")
}

func (m Model) renderSearchView() string {
	body := m.renderSlideContent(m.current)

	info := ""
	if len(m.searchResults) > 0 {
		info = lipgloss.NewStyle().
			Foreground(m.renderer.Theme().DimColor).
			Render(fmt.Sprintf(" %d/%d matches", m.searchCursor+1, len(m.searchResults)))
	}

	bodyHeight := lipgloss.Height(body)
	available := m.height - 2
	if info != "" {
		available--
	}
	if bodyHeight < available {
		body += strings.Repeat("\n", available-bodyHeight)
	}
	if info != "" {
		body += "\n" + info
	}

	return body + "\n" + m.renderer.RenderSearchBar(m.searchQuery)
}

func (m Model) renderOverviewView() string {
	thumbnails := make([]string, len(m.deck.Slides))
	for i, slide := range m.deck.Slides {
		lines := strings.Split(slide.Content, "\n")
		if len(lines) > 6 {
			lines = lines[:6]
		}
		thumbnails[i] = strings.Join(lines, "\n")
	}

	grid := m.renderer.RenderOverviewGrid(thumbnails, m.overviewCursor, m.overviewCols)

	gridHeight := lipgloss.Height(grid)
	if gridHeight < m.height-1 {
		grid += strings.Repeat("\n", m.height-1-gridHeight)
	}

	return grid + "\n" + m.renderer.StatusBar(m.overviewCursor, len(m.deck.Slides), "", "OVERVIEW")
}

func (m Model) slideHeight() int {
	h := m.height - 2
	if m.showNotes {
		h -= 5
	}
	return h
}

func (m Model) renderSlideContent(idx int) string {
	if idx < 0 || idx >= len(m.deck.Slides) {
		return ""
	}

	slide := m.deck.Slides[idx]

	var rendered string
	switch {
	case slide.IsTitleSlide:
		rendered = m.renderer.RenderTitleSlide(slide.Content)
	case len(slide.Fragments) > 0:
		rendered = m.renderer.RenderSlideWithFragments(slide.Content, len(slide.Fragments), m.revealStep[idx])
	default:
		rendered = m.renderer.RenderSlide(slide.Content)
	}

	padV, padH := m.slidePadding()
	contentStyle := lipgloss.NewStyle().Width(m.width).Padding(padV, padH)
	if slide.Directive.Background != "" {
		contentStyle = contentStyle.Background(lipgloss.Color(slide.Directive.Background))
	}

	return contentStyle.Render(rendered)
}

// slidePadding returns vertical and horizontal padding based on zoom level.
func (m Model) slidePadding() (int, int) {
	switch m.zoomLevel {
	case 1: // compact
		return 0, 1
	case 2: // spacious
		return 3, 6
	default: // normal
		return 2, 4
	}
}

func (m Model) renderHelp() string {
	theme := m.renderer.Theme()

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.TitleColor).MarginBottom(1)
	keyStyle := lipgloss.NewStyle().Foreground(theme.AccentColor).Bold(true).Width(20)
	descStyle := lipgloss.NewStyle().Foreground(theme.Foreground)
	sectionStyle := lipgloss.NewStyle().Bold(true).Foreground(theme.TitleColor)

	type entry struct{ key, desc string }
	entries := []entry{
		{"→ / l / n / space", "Next slide / reveal"},
		{"← / h / p / bksp", "Previous slide / reveal"},
		{"home / g", "First slide"},
		{"end / G", "Last slide"},
		{"0-9", "Jump to slide (multi-digit)"},
		{"s", "Toggle speaker notes"},
		{"t", "Cycle theme"},
		{"z", "Cycle zoom (compact/normal/spacious)"},
		{"f", "Toggle focus mode (hide chrome)"},
		{"r", "Reset timer"},
		{"c", "Toggle timer"},
		{"/", "Search slides"},
		{"o", "Overview grid"},
		{"?", "Toggle this help"},
		{"q / esc", "Quit"},
	}

	var lines []string
	lines = append(lines, titleStyle.Render("Keyboard Shortcuts"), "")
	for _, e := range entries {
		lines = append(lines, keyStyle.Render(e.key)+descStyle.Render(e.desc))
	}
	lines = append(lines, "", sectionStyle.Render("Mouse"), "")
	lines = append(lines,
		keyStyle.Render("Click left/right")+descStyle.Render("Prev / Next slide"),
		keyStyle.Render("Scroll")+descStyle.Render("Navigate slides"),
		"",
		descStyle.Render("Press any key to close"),
	)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.AccentColor).
		Padding(1, 3).
		Render(strings.Join(lines, "\n"))

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) timerStr() string {
	if !m.timerOn {
		return ""
	}
	return formatDuration(m.elapsed)
}

func (m Model) statusExtra() string {
	var parts []string
	if m.jumpBuf != "" {
		parts = append(parts, "Go: "+m.jumpBuf+"_")
	}
	if m.showNotes {
		parts = append(parts, "NOTES")
	}
	switch m.zoomLevel {
	case 1:
		parts = append(parts, "COMPACT")
	case 2:
		parts = append(parts, "SPACIOUS")
	}
	if n := len(m.deck.Slides[m.current].Fragments); n > 0 {
		parts = append(parts, strconv.Itoa(m.revealStep[m.current])+"/"+strconv.Itoa(n))
	}
	return strings.Join(parts, " | ")
}

func (m *Model) cycleTheme() {
	names := renderer.ThemeNames()
	current := m.renderer.Theme().Name
	for i, name := range names {
		if name == current {
			next := names[(i+1)%len(names)]
			m.renderer.SetTheme(next)
			m.config.Theme = next
			return
		}
	}
	m.renderer.SetTheme(names[0])
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", m, s)
}
