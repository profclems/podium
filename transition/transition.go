package transition

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Type represents a slide transition effect.
type Type int

const (
	None Type = iota
	Fade
	SlideLeft
	SlideRight
	SlideUp
)

// Duration is how long transitions take.
const Duration = 200 * time.Millisecond

// Steps is the number of animation frames.
const Steps = 6

// TickMsg signals a transition animation frame.
type TickMsg struct {
	Step int
}

// State tracks the current transition animation.
type State struct {
	Active    bool
	Type      Type
	Step      int
	OldFrame  string
	NewFrame  string
	Direction int // 1 = forward, -1 = backward
}

// Tick returns a command that sends the next transition frame.
func Tick(step int) tea.Cmd {
	return tea.Tick(Duration/time.Duration(Steps), func(t time.Time) tea.Msg {
		return TickMsg{Step: step}
	})
}

// Render returns the intermediate frame for the current transition state.
func (s *State) Render(width, height int) string {
	if !s.Active {
		return s.NewFrame
	}

	progress := float64(s.Step) / float64(Steps)

	switch s.Type {
	case Fade:
		return renderFade(s.OldFrame, s.NewFrame, progress, width, height)
	case SlideLeft, SlideRight:
		return renderSlideHorizontal(s.OldFrame, s.NewFrame, progress, width, height, s.Type)
	case SlideUp:
		return renderSlideUp(s.OldFrame, s.NewFrame, progress, height)
	default:
		return s.NewFrame
	}
}

func renderFade(old, new string, progress float64, width, height int) string {
	// Simple fade: show old content for first half, new content for second half
	// with a blank frame in the middle for the "fade" effect
	if progress < 0.3 {
		return old
	}
	if progress < 0.5 {
		// Blank frame
		return strings.Repeat("\n", height)
	}
	return new
}

func renderSlideHorizontal(old, new string, progress float64, width, height int, dir Type) string {
	oldLines := padLines(strings.Split(old, "\n"), width, height)
	newLines := padLines(strings.Split(new, "\n"), width, height)

	offset := int(progress * float64(width))

	var result strings.Builder
	for i := range height {
		oldLine := oldLines[i]
		newLine := newLines[i]

		if dir == SlideLeft {
			// Old slides left, new comes from right
			combined := shiftLine(oldLine, newLine, offset, width)
			result.WriteString(combined)
		} else {
			// Old slides right, new comes from left
			combined := shiftLine(newLine, oldLine, width-offset, width)
			result.WriteString(combined)
		}
		if i < height-1 {
			result.WriteByte('\n')
		}
	}
	return result.String()
}

func renderSlideUp(old, new string, progress float64, height int) string {
	oldLines := strings.Split(old, "\n")
	newLines := strings.Split(new, "\n")

	offset := int(progress * float64(height))

	var result strings.Builder
	for i := range height {
		srcLine := i + offset
		if srcLine < len(oldLines) {
			result.WriteString(oldLines[srcLine])
		} else {
			newIdx := srcLine - len(oldLines)
			if newIdx < len(newLines) {
				result.WriteString(newLines[newIdx])
			}
		}
		if i < height-1 {
			result.WriteByte('\n')
		}
	}
	return result.String()
}

func padLines(lines []string, width, height int) []string {
	result := make([]string, height)
	for i := range height {
		if i < len(lines) {
			line := lines[i]
			if len(line) < width {
				line += strings.Repeat(" ", width-len(line))
			} else if len(line) > width {
				line = line[:width]
			}
			result[i] = line
		} else {
			result[i] = strings.Repeat(" ", width)
		}
	}
	return result
}

func shiftLine(entering, exiting string, offset, width int) string {
	if offset >= width {
		return entering
	}
	// Show the tail of exiting and the head of entering
	exitPart := ""
	if width-offset <= len(exiting) {
		exitPart = exiting[offset:]
	}
	enterPart := ""
	if offset <= len(entering) {
		enterPart = entering[:offset]
	}

	combined := exitPart + enterPart
	if len(combined) > width {
		combined = combined[:width]
	}
	return combined
}

// TypeFromString parses a transition type name.
func TypeFromString(s string) Type {
	switch strings.ToLower(s) {
	case "fade":
		return Fade
	case "slide", "slide-left", "slideleft":
		return SlideLeft
	case "slide-right", "slideright":
		return SlideRight
	case "slide-up", "slideup":
		return SlideUp
	case "none", "":
		return None
	default:
		return Fade
	}
}

// String returns the name of the transition type.
func (t Type) String() string {
	switch t {
	case Fade:
		return "fade"
	case SlideLeft:
		return "slide-left"
	case SlideRight:
		return "slide-right"
	case SlideUp:
		return "slide-up"
	default:
		return "none"
	}
}
