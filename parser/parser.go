package parser

import (
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Directive represents a per-slide configuration override.
type Directive struct {
	Transition string `yaml:"transition"`
	Background string `yaml:"background"`
	Class      string `yaml:"class"`
	Align      string `yaml:"align"`
}

// Fragment represents an incremental reveal item.
type Fragment struct {
	Content string
	Index   int
}

// Slide represents a single slide parsed from markdown.
type Slide struct {
	Content      string
	Notes        string
	Directive    Directive
	Fragments    []Fragment
	IsTitleSlide bool
}

// Frontmatter holds deck-level configuration from YAML frontmatter.
type Frontmatter struct {
	Title      string `yaml:"title"`
	Author     string `yaml:"author"`
	Date       string `yaml:"date"`
	Theme      string `yaml:"theme"`
	Transition string `yaml:"transition"`
	CodeTheme  string `yaml:"code_theme"`
	Footer     string `yaml:"footer"`
}

// Deck represents a parsed collection of slides.
type Deck struct {
	Slides      []Slide
	Frontmatter Frontmatter
	FilePath    string
}

// ParseFile reads and parses a markdown file into a Deck.
func ParseFile(path string) (*Deck, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(data), path), nil
}

// Parse splits markdown content into slides.
func Parse(content string, filePath string) *Deck {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	fm, body := extractFrontmatter(content)
	rawSlides := splitSlides(body)

	slides := make([]Slide, 0, len(rawSlides))
	for _, raw := range rawSlides {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}

		slide := Slide{}
		slide.Directive, raw = extractDirectives(raw)
		slide.Fragments, raw = extractFragments(raw)

		if before, after, ok := strings.Cut(raw, "\n???"); ok {
			slide.Content = strings.TrimSpace(before)
			slide.Notes = strings.TrimSpace(after)
		} else if after, ok := strings.CutPrefix(raw, "???"); ok {
			slide.Notes = strings.TrimSpace(after)
		} else {
			slide.Content = raw
		}

		slide.IsTitleSlide = isTitleSlide(slide.Content)
		slides = append(slides, slide)
	}

	if len(slides) == 0 {
		slides = append(slides, Slide{Content: "# No slides found"})
	}

	return &Deck{
		Slides:      slides,
		Frontmatter: fm,
		FilePath:    filePath,
	}
}

func extractFrontmatter(content string) (Frontmatter, string) {
	var fm Frontmatter

	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, "---") {
		return fm, content
	}

	rest := content[3:]
	before, after, ok := strings.Cut(rest, "\n---")
	if !ok {
		return fm, content
	}

	_ = yaml.Unmarshal([]byte(strings.TrimSpace(before)), &fm)
	return fm, after
}

var (
	directiveRe   = regexp.MustCompile(`<!--\s*([\w-]+)\s*:\s*(.+?)\s*-->`)
	fragmentSufRe = regexp.MustCompile(`\{\.fragment\}\s*$`)
)

func extractDirectives(content string) (Directive, string) {
	var d Directive

	for _, m := range directiveRe.FindAllStringSubmatch(content, -1) {
		value := strings.TrimSpace(m[2])
		switch strings.ToLower(m[1]) {
		case "transition":
			d.Transition = value
		case "background", "bg":
			d.Background = value
		case "class":
			d.Class = value
		case "align":
			d.Align = value
		}
	}

	cleaned := directiveRe.ReplaceAllString(content, "")
	return d, strings.TrimSpace(cleaned)
}

func extractFragments(content string) ([]Fragment, string) {
	lines := strings.Split(content, "\n")
	var fragments []Fragment
	var cleanLines []string
	fragIdx := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if after, ok := strings.CutPrefix(trimmed, ">- "); ok {
			fragments = append(fragments, Fragment{Content: after, Index: fragIdx})
			fragIdx++
			cleanLines = append(cleanLines, strings.Replace(line, ">- ", "- ", 1))
		} else if fragmentSufRe.MatchString(trimmed) {
			cleaned := fragmentSufRe.ReplaceAllString(line, "")
			fragments = append(fragments, Fragment{Content: strings.TrimSpace(cleaned), Index: fragIdx})
			fragIdx++
			cleanLines = append(cleanLines, cleaned)
		} else {
			cleanLines = append(cleanLines, line)
		}
	}

	return fragments, strings.Join(cleanLines, "\n")
}

func isTitleSlide(content string) bool {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	headingCount := 0
	nonEmpty := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		nonEmpty++
		if strings.HasPrefix(trimmed, "#") {
			headingCount++
		}
	}

	return nonEmpty > 0 && nonEmpty <= 3 && headingCount == nonEmpty
}

func splitSlides(content string) []string {
	var slides []string
	var current strings.Builder
	lines := strings.Split(content, "\n")
	inCodeBlock := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
		}

		if !inCodeBlock && trimmed == "---" && i > 0 {
			slides = append(slides, current.String())
			current.Reset()
			continue
		}

		if current.Len() > 0 || trimmed != "" {
			if current.Len() > 0 {
				current.WriteByte('\n')
			}
			current.WriteString(line)
		}
	}

	if current.Len() > 0 {
		slides = append(slides, current.String())
	}

	return slides
}
