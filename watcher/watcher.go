package watcher

import (
	"time"

	"github.com/fsnotify/fsnotify"

	tea "github.com/charmbracelet/bubbletea"
)

// FileChangedMsg is sent when the watched file changes.
type FileChangedMsg struct{}

// Watch returns a tea.Cmd that watches a file for changes and sends
// a FileChangedMsg when the file is modified. It debounces rapid changes.
func Watch(path string) tea.Cmd {
	return func() tea.Msg {
		w, err := fsnotify.NewWatcher()
		if err != nil {
			return nil
		}
		if err := w.Add(path); err != nil {
			w.Close()
			return nil
		}

		debounce := time.NewTimer(0)
		debounce.Stop()
		defer debounce.Stop()

		for {
			select {
			case event, ok := <-w.Events:
				if !ok {
					return nil
				}
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
					debounce.Reset(150 * time.Millisecond)
				}
			case <-debounce.C:
				w.Close()
				return FileChangedMsg{}
			case _, ok := <-w.Errors:
				if !ok {
					return nil
				}
			}
		}
	}
}
