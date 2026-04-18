package image

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Protocol represents a terminal image rendering protocol.
type Protocol int

const (
	None   Protocol = iota
	ITerm2          // iTerm2 / WezTerm inline image protocol
	Kitty           // Kitty terminal graphics protocol
)

var (
	detectedProtocol Protocol
	detectOnce       sync.Once
)

// DetectProtocol determines which inline image protocol the current terminal supports.
// The result is cached after the first call.
func DetectProtocol() Protocol {
	detectOnce.Do(func() {
		switch os.Getenv("TERM_PROGRAM") {
		case "iTerm.app", "WezTerm":
			detectedProtocol = ITerm2
			return
		}
		if os.Getenv("TERM") == "xterm-kitty" || os.Getenv("KITTY_WINDOW_ID") != "" {
			detectedProtocol = Kitty
			return
		}
		detectedProtocol = None
	})
	return detectedProtocol
}

// RenderImage reads the file at path and returns terminal escape sequences to
// display it inline. Returns a plain-text placeholder if the terminal doesn't
// support inline images.
func RenderImage(path string, _, _ int) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading image file: %w", err)
	}

	encoded := base64.StdEncoding.EncodeToString(data)

	switch DetectProtocol() {
	case ITerm2:
		return renderITerm2(encoded), nil
	case Kitty:
		return renderKitty(encoded), nil
	default:
		return fmt.Sprintf("[Image: %s]", filepath.Base(path)), nil
	}
}

// RenderImageFromURL downloads the image at the given URL and renders it.
func RenderImageFromURL(url string, maxWidth, maxHeight int) (string, error) {
	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return "", fmt.Errorf("fetching image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetching image: HTTP %d", resp.StatusCode)
	}

	tmp, err := os.CreateTemp("", "podium-img-*")
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	tmp.Close()

	return RenderImage(tmpName, maxWidth, maxHeight)
}

func renderITerm2(encoded string) string {
	var b strings.Builder
	b.Grow(len(encoded) + 80)
	b.WriteString("\033]1337;File=inline=1;width=auto;height=auto;preserveAspectRatio=1:")
	b.WriteString(encoded)
	b.WriteString("\a")
	return b.String()
}

func renderKitty(encoded string) string {
	const chunkSize = 4096

	if len(encoded) <= chunkSize {
		return "\033_Gf=100,t=d,a=T;" + encoded + "\033\\"
	}

	var b strings.Builder
	b.Grow(len(encoded) + 100)
	for i := 0; i < len(encoded); i += chunkSize {
		end := min(i+chunkSize, len(encoded))
		chunk := encoded[i:end]

		switch {
		case i == 0:
			fmt.Fprintf(&b, "\033_Gf=100,t=d,a=T,m=1;%s\033\\", chunk)
		case end == len(encoded):
			fmt.Fprintf(&b, "\033_Gm=0;%s\033\\", chunk)
		default:
			fmt.Fprintf(&b, "\033_Gm=1;%s\033\\", chunk)
		}
	}

	return b.String()
}
