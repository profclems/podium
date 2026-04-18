package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/profclems/podium/parser"
)

type slideJSON struct {
	Content   string `json:"content"`
	Notes     string `json:"notes"`
	Fragments int    `json:"fragments"`
}

type deckJSON struct {
	Slides   []slideJSON `json:"slides"`
	FilePath string      `json:"filePath"`
}

type sseClient struct {
	ch chan struct{}
}

type server struct {
	filePath string
	theme    string
	tmpl     *template.Template
	mu       sync.RWMutex
	deck     *parser.Deck
	clients  map[*sseClient]struct{}
	clientMu sync.Mutex
}

// Serve starts an HTTP server for the slide deck with live reload via SSE.
func Serve(filePath string, port int, theme string) error {
	deck, err := parser.ParseFile(filePath)
	if err != nil {
		return fmt.Errorf("parsing slides: %w", err)
	}

	tmpl, err := template.New("index").Parse(indexHTML)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	s := &server{
		filePath: filePath,
		theme:    theme,
		tmpl:     tmpl,
		deck:     deck,
		clients:  make(map[*sseClient]struct{}),
	}

	go s.watchFile()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /api/slides", s.handleSlides)
	mux.HandleFunc("GET /api/events", s.handleEvents)

	addr := fmt.Sprintf(":%d", port)
	log.Printf("Podium server listening on http://localhost:%d", port)
	return http.ListenAndServe(addr, mux)
}

func (s *server) watchFile() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("Failed to create file watcher: %v", err)
		return
	}
	defer watcher.Close()

	if err := watcher.Add(s.filePath); err != nil {
		log.Printf("Failed to watch file: %v", err)
		return
	}

	var debounce *time.Timer
	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
				if debounce != nil {
					debounce.Stop()
				}
				debounce = time.AfterFunc(150*time.Millisecond, func() {
					deck, err := parser.ParseFile(s.filePath)
					if err != nil {
						log.Printf("Error re-parsing slides: %v", err)
						return
					}
					s.mu.Lock()
					s.deck = deck
					s.mu.Unlock()
					s.notifyClients()
				})
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error: %v", err)
		}
	}
}

func (s *server) notifyClients() {
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	for c := range s.clients {
		select {
		case c.ch <- struct{}{}:
		default:
		}
	}
}

func (s *server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	s.tmpl.Execute(w, map[string]string{
		"Theme": s.theme,
	})
}

func (s *server) handleSlides(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	deck := s.deck
	s.mu.RUnlock()

	d := deckJSON{
		FilePath: deck.FilePath,
		Slides:   make([]slideJSON, len(deck.Slides)),
	}
	for i, slide := range deck.Slides {
		d.Slides[i] = slideJSON{
			Content:   slide.Content,
			Notes:     slide.Notes,
			Fragments: len(slide.Fragments),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(d)
}

func (s *server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	client := &sseClient{ch: make(chan struct{}, 1)}
	s.clientMu.Lock()
	s.clients[client] = struct{}{}
	s.clientMu.Unlock()

	defer func() {
		s.clientMu.Lock()
		delete(s.clients, client)
		s.clientMu.Unlock()
	}()

	fmt.Fprintf(w, "event: connected\ndata: ok\n\n")
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-client.ch:
			fmt.Fprintf(w, "event: reload\ndata: updated\n\n")
			flusher.Flush()
		}
	}
}

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Podium</title>
<script src="https://cdn.jsdelivr.net/npm/marked/marked.min.js"></script>
<link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/github-dark.min.css" id="hljs-theme">
<script src="https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/highlight.min.js"></script>
<script type="module">
  import mermaid from 'https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs';
  mermaid.initialize({ startOnLoad: false, theme: 'dark' });
  window.mermaidAPI = mermaid;
</script>
<style>
/* ---- CSS Custom Properties for Theming ---- */
:root {
  --bg: #1a1b26;
  --fg: #c0caf5;
  --title: #7aa2f7;
  --accent: #bb9af7;
  --code-bg: #24283b;
  --progress-bar: #7aa2f7;
  --progress-empty: #3b4261;
  --status-bg: #24283b;
  --status-fg: #a9b1d6;
  --notes-bg: #1f2335;
  --notes-fg: #9aa5ce;
  --font-sans: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
  --font-mono: 'SF Mono', 'Fira Code', 'Cascadia Code', Consolas, monospace;
}

/* Theme: dark (default) */
[data-theme="dark"] {
  --bg: #1a1b26; --fg: #c0caf5; --title: #7aa2f7; --accent: #bb9af7;
  --code-bg: #24283b; --progress-bar: #7aa2f7; --progress-empty: #3b4261;
  --status-bg: #24283b; --status-fg: #a9b1d6;
  --notes-bg: #1f2335; --notes-fg: #9aa5ce;
}
[data-theme="light"] {
  --bg: #f5f5f5; --fg: #343b58; --title: #34548a; --accent: #5a4a78;
  --code-bg: #e9e9ed; --progress-bar: #34548a; --progress-empty: #d5d6db;
  --status-bg: #e9e9ed; --status-fg: #343b58;
  --notes-bg: #e9e9ed; --notes-fg: #565a6e;
}
[data-theme="dracula"] {
  --bg: #282a36; --fg: #f8f8f2; --title: #bd93f9; --accent: #ff79c6;
  --code-bg: #44475a; --progress-bar: #bd93f9; --progress-empty: #44475a;
  --status-bg: #44475a; --status-fg: #f8f8f2;
  --notes-bg: #383a59; --notes-fg: #6272a4;
}
[data-theme="solarized"] {
  --bg: #002b36; --fg: #839496; --title: #268bd2; --accent: #2aa198;
  --code-bg: #073642; --progress-bar: #268bd2; --progress-empty: #073642;
  --status-bg: #073642; --status-fg: #93a1a1;
  --notes-bg: #073642; --notes-fg: #657b83;
}
[data-theme="nord"] {
  --bg: #2e3440; --fg: #d8dee9; --title: #88c0d0; --accent: #b48ead;
  --code-bg: #3b4252; --progress-bar: #88c0d0; --progress-empty: #3b4252;
  --status-bg: #3b4252; --status-fg: #e5e9f0;
  --notes-bg: #3b4252; --notes-fg: #81a1c1;
}

/* ---- Reset & Base ---- */
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

html, body {
  height: 100%; width: 100%;
  font-family: var(--font-sans);
  background: var(--bg);
  color: var(--fg);
  overflow: hidden;
}

/* ---- Layout ---- */
#app {
  display: flex;
  flex-direction: column;
  height: 100vh;
}

/* ---- Slide Area ---- */
#slide-container {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem 4rem;
  overflow-y: auto;
}

#slide-content {
  max-width: 960px;
  width: 100%;
  line-height: 1.7;
  font-size: 1.25rem;
}

#slide-content h1 {
  font-size: 2.8rem; color: var(--title); margin-bottom: 1rem;
  border-bottom: 2px solid var(--accent); padding-bottom: 0.5rem;
}
#slide-content h2 {
  font-size: 2.2rem; color: var(--title); margin-bottom: 0.8rem;
}
#slide-content h3 {
  font-size: 1.6rem; color: var(--title); margin-bottom: 0.6rem;
}
#slide-content h4, #slide-content h5, #slide-content h6 {
  color: var(--title); margin-bottom: 0.5rem;
}

#slide-content p { margin-bottom: 1rem; }
#slide-content ul, #slide-content ol { margin-bottom: 1rem; padding-left: 2rem; }
#slide-content li { margin-bottom: 0.4rem; }
#slide-content strong { color: var(--accent); }
#slide-content a { color: var(--accent); text-decoration: underline; }

#slide-content blockquote {
  border-left: 4px solid var(--accent);
  padding: 0.5rem 1rem;
  margin: 1rem 0;
  background: var(--code-bg);
  border-radius: 4px;
}

#slide-content pre {
  background: var(--code-bg);
  border-radius: 8px;
  padding: 1.2rem;
  margin: 1rem 0;
  overflow-x: auto;
  font-size: 0.95rem;
}
#slide-content code {
  font-family: var(--font-mono);
}
#slide-content :not(pre) > code {
  background: var(--code-bg);
  padding: 0.15rem 0.4rem;
  border-radius: 4px;
  font-size: 0.9em;
}

#slide-content table {
  border-collapse: collapse;
  margin: 1rem 0;
  width: 100%;
}
#slide-content th, #slide-content td {
  border: 1px solid var(--progress-empty);
  padding: 0.5rem 0.8rem;
  text-align: left;
}
#slide-content th {
  background: var(--code-bg);
  color: var(--title);
  font-weight: 600;
}
#slide-content img {
  max-width: 100%;
  height: auto;
  border-radius: 8px;
}
#slide-content hr {
  border: none;
  border-top: 1px solid var(--progress-empty);
  margin: 1.5rem 0;
}
.mermaid-block {
  background: var(--code-bg);
  border-radius: 8px;
  padding: 1.2rem;
  margin: 1rem 0;
  text-align: center;
}
.mermaid-block svg {
  max-width: 100%;
  height: auto;
}
.mermaid-block pre.mermaid {
  font-family: var(--font-mono);
  font-size: 0.95rem;
  color: var(--fg);
  white-space: pre;
  margin: 0;
  background: none;
  padding: 0;
  text-align: left;
}

/* ---- Notes Panel ---- */
#notes-panel {
  display: none;
  background: var(--notes-bg);
  color: var(--notes-fg);
  padding: 0.8rem 1.5rem;
  border-top: 1px solid var(--progress-empty);
  max-height: 25vh;
  overflow-y: auto;
  font-size: 0.95rem;
  line-height: 1.5;
}
#notes-panel.visible { display: block; }
#notes-panel .notes-label {
  font-weight: 700;
  color: var(--accent);
  margin-bottom: 0.3rem;
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

/* ---- Progress Bar ---- */
#progress-bar {
  height: 3px;
  background: var(--progress-empty);
  flex-shrink: 0;
}
#progress-fill {
  height: 100%;
  background: var(--progress-bar);
  transition: width 0.3s ease;
  width: 0%;
}

/* ---- Status Bar ---- */
#status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--status-bg);
  color: var(--status-fg);
  padding: 0.4rem 1rem;
  font-size: 0.85rem;
  flex-shrink: 0;
  gap: 1rem;
}
#status-bar .brand { font-weight: 700; }
#status-bar .controls {
  display: flex; align-items: center; gap: 1rem;
}
#theme-select {
  background: var(--bg);
  color: var(--fg);
  border: 1px solid var(--progress-empty);
  border-radius: 4px;
  padding: 0.15rem 0.4rem;
  font-size: 0.8rem;
  cursor: pointer;
}
#status-bar .counter { font-variant-numeric: tabular-nums; }

/* ---- Help Overlay ---- */
#help-overlay {
  display: none;
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.6);
  z-index: 100;
  align-items: center;
  justify-content: center;
}
#help-overlay.visible { display: flex; }
#help-box {
  background: var(--bg);
  border: 1px solid var(--accent);
  border-radius: 12px;
  padding: 2rem;
  max-width: 500px;
  width: 90%;
}
#help-box h3 { color: var(--title); margin-bottom: 1rem; }
#help-box table { width: 100%; }
#help-box td {
  padding: 0.25rem 0.5rem;
  border: none;
}
#help-box td:first-child {
  color: var(--accent);
  font-weight: 600;
  font-family: var(--font-mono);
  font-size: 0.85rem;
  white-space: nowrap;
}
#help-box .close-hint {
  color: var(--notes-fg);
  font-size: 0.85rem;
  margin-top: 1rem;
  text-align: center;
}

/* ---- Responsive ---- */
@media (max-width: 768px) {
  #slide-container { padding: 1rem 1.5rem; }
  #slide-content { font-size: 1rem; }
  #slide-content h1 { font-size: 2rem; }
  #slide-content h2 { font-size: 1.6rem; }
}

/* ---- Print / PDF Export ---- */
@media print {
  html, body {
    background: white;
    color: #222;
    overflow: visible;
    height: auto;
  }
  #app { height: auto; display: block; }

  .slide-page {
    page-break-after: always;
    page-break-inside: avoid;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 2cm;
  }
  .slide-page:last-child { page-break-after: auto; }
  .slide-page .slide-print-content {
    max-width: 800px;
    width: 100%;
    font-size: 14pt;
    line-height: 1.6;
  }
  .slide-page .slide-print-content h1 {
    font-size: 28pt; color: #333;
    border-bottom: 2px solid #666; padding-bottom: 0.3em;
  }
  .slide-page .slide-print-content h2 { font-size: 22pt; color: #333; }
  .slide-page .slide-print-content h3 { font-size: 16pt; color: #444; }
  .slide-page .slide-print-content pre {
    background: #f4f4f4;
    border: 1px solid #ddd;
    padding: 1em;
    font-size: 10pt;
  }
  .slide-page .slide-print-content code { font-size: 10pt; }
  .slide-page .slide-print-content table {
    border-collapse: collapse;
  }
  .slide-page .slide-print-content th,
  .slide-page .slide-print-content td {
    border: 1px solid #ccc;
    padding: 0.3em 0.6em;
  }
  .slide-page .slide-print-content th { background: #eee; }
  .slide-page .slide-print-content strong { color: #444; }
  .slide-page .slide-print-content a { color: #0366d6; }

  #slide-container, #notes-panel, #progress-bar,
  #status-bar, #help-overlay, #print-pages-hidden { display: none !important; }
  #print-pages { display: block !important; }
}
#print-pages { display: none; }
</style>
</head>
<body data-theme="{{.Theme}}">
<div id="app">
  <div id="slide-container">
    <div id="slide-content"></div>
  </div>
  <div id="notes-panel">
    <div class="notes-label">Speaker Notes</div>
    <div id="notes-content"></div>
  </div>
  <div id="progress-bar"><div id="progress-fill"></div></div>
  <div id="status-bar">
    <span class="brand">podium</span>
    <div class="controls">
      <select id="theme-select">
        <option value="dark">Dark</option>
        <option value="light">Light</option>
        <option value="dracula">Dracula</option>
        <option value="solarized">Solarized</option>
        <option value="nord">Nord</option>
      </select>
      <span class="counter" id="slide-counter">1 / 1</span>
    </div>
  </div>
</div>

<div id="help-overlay">
  <div id="help-box">
    <h3>Keyboard Shortcuts</h3>
    <table>
      <tr><td>&rarr; / l / space</td><td>Next slide</td></tr>
      <tr><td>&larr; / h / backspace</td><td>Previous slide</td></tr>
      <tr><td>Home / g</td><td>First slide</td></tr>
      <tr><td>End / G</td><td>Last slide</td></tr>
      <tr><td>1-9</td><td>Jump to slide</td></tr>
      <tr><td>s</td><td>Toggle speaker notes</td></tr>
      <tr><td>t</td><td>Cycle theme</td></tr>
      <tr><td>?</td><td>Toggle this help</td></tr>
    </table>
    <div class="close-hint">Press any key to close</div>
  </div>
</div>

<div id="print-pages"></div>

<script>
(function() {
  "use strict";

  // ---- Highlight.js theme mapping ----
  const hljsThemes = {
    dark: "github-dark",
    light: "github",
    dracula: "dracula",
    solarized: "solarized-dark",
    nord: "nord"
  };

  // ---- State ----
  let slides = [];
  let current = 0;
  let revealStep = {};  // slide index -> number of visible fragments
  let notesVisible = false;
  const themes = ["dark", "light", "dracula", "solarized", "nord"];

  // ---- DOM refs ----
  const slideContent = document.getElementById("slide-content");
  const notesPanel = document.getElementById("notes-panel");
  const notesContent = document.getElementById("notes-content");
  const progressFill = document.getElementById("progress-fill");
  const slideCounter = document.getElementById("slide-counter");
  const themeSelect = document.getElementById("theme-select");
  const helpOverlay = document.getElementById("help-overlay");
  const hljsLink = document.getElementById("hljs-theme");
  const printPages = document.getElementById("print-pages");

  // ---- Marked config ----
  var mermaidId = 0;
  var mermaidRenderer = {
    code: function(token) {
      if (token.lang === "mermaid") {
        var id = "mermaid-" + (mermaidId++);
        return '<div class="mermaid-block" data-mermaid-id="' + id + '">' +
          '<pre class="mermaid">' + token.text + '</pre></div>';
      }
      var highlighted;
      if (token.lang && hljs.getLanguage(token.lang)) {
        highlighted = hljs.highlight(token.text, { language: token.lang }).value;
      } else {
        highlighted = token.text.replace(/</g, "&lt;").replace(/>/g, "&gt;");
      }
      return '<pre><code class="hljs language-' + (token.lang || '') + '">' + highlighted + '</code></pre>';
    }
  };
  marked.use({ renderer: mermaidRenderer });

  async function renderMermaidBlocks(container) {
    if (!window.mermaidAPI) return;
    var blocks = container.querySelectorAll(".mermaid-block pre.mermaid");
    for (var i = 0; i < blocks.length; i++) {
      var pre = blocks[i];
      var parent = pre.parentElement;
      var src = pre.textContent;
      var id = parent.dataset.mermaidId || ("mermaid-r-" + i);
      try {
        var result = await window.mermaidAPI.render(id, src);
        parent.innerHTML = result.svg;
      } catch(e) {
        // leave the source text visible on error
      }
    }
  }

  // ---- Set initial theme ----
  themeSelect.value = document.body.dataset.theme || "dark";

  // ---- Functions ----
  function render() {
    if (slides.length === 0) return;
    const slide = slides[current];
    slideContent.innerHTML = marked.parse(slide.content || "");
    renderMermaidBlocks(slideContent);

    // Hide unrevealed fragments
    if (slide.fragments > 0) {
      var visible = revealStep[current] || 0;
      var items = slideContent.querySelectorAll("li");
      var fragIdx = 0;
      items.forEach(function(li) {
        // Count list items as potential fragments
        if (fragIdx < slide.fragments) {
          if (fragIdx >= visible) {
            li.style.visibility = "hidden";
          }
          fragIdx++;
        }
      });
    }

    if (slide.notes) {
      notesContent.innerHTML = marked.parse(slide.notes);
    } else {
      notesContent.innerHTML = "<em>No notes for this slide.</em>";
    }
    var pct = slides.length <= 1 ? 100 : (current / (slides.length - 1)) * 100;
    progressFill.style.width = pct + "%";
    var fragInfo = "";
    if (slide.fragments > 0) {
      fragInfo = " (" + (revealStep[current] || 0) + "/" + slide.fragments + ")";
    }
    slideCounter.textContent = (current + 1) + " / " + slides.length + fragInfo;
    buildPrintPages();
  }

  function buildPrintPages() {
    printPages.innerHTML = "";
    slides.forEach(function(slide) {
      const page = document.createElement("div");
      page.className = "slide-page";
      const inner = document.createElement("div");
      inner.className = "slide-print-content";
      inner.innerHTML = marked.parse(slide.content || "");
      page.appendChild(inner);
      printPages.appendChild(page);
    });
  }

  function nextSlide() {
    var slide = slides[current];
    if (slide && slide.fragments > 0) {
      var vis = revealStep[current] || 0;
      if (vis < slide.fragments) {
        revealStep[current] = vis + 1;
        render();
        return;
      }
    }
    if (current < slides.length - 1) { current++; render(); }
  }
  function prevSlide() {
    var slide = slides[current];
    if (slide && slide.fragments > 0) {
      var vis = revealStep[current] || 0;
      if (vis > 0) {
        revealStep[current] = vis - 1;
        render();
        return;
      }
    }
    if (current > 0) { current--; render(); }
  }
  function goToSlide(n) {
    if (n >= 0 && n < slides.length) { current = n; render(); }
  }

  var mermaidThemes = {
    dark: "dark", light: "default", dracula: "dark",
    solarized: "dark", nord: "dark"
  };

  function setTheme(name) {
    document.body.dataset.theme = name;
    themeSelect.value = name;
    var hljsName = hljsThemes[name] || "github-dark";
    hljsLink.href = "https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/" + hljsName + ".min.css";
    if (window.mermaidAPI) {
      window.mermaidAPI.initialize({ theme: mermaidThemes[name] || "dark" });
      render();
    }
  }

  function cycleTheme() {
    const cur = document.body.dataset.theme;
    const idx = themes.indexOf(cur);
    const next = themes[(idx + 1) % themes.length];
    setTheme(next);
  }

  function toggleNotes() {
    notesVisible = !notesVisible;
    notesPanel.classList.toggle("visible", notesVisible);
  }

  function toggleHelp() {
    helpOverlay.classList.toggle("visible");
  }

  // ---- Fetch slides ----
  function fetchSlides() {
    fetch("/api/slides")
      .then(function(r) { return r.json(); })
      .then(function(data) {
        slides = data.slides || [];
        if (current >= slides.length) current = Math.max(0, slides.length - 1);
        render();
      })
      .catch(function(err) { console.error("Failed to fetch slides:", err); });
  }

  // ---- SSE live reload ----
  function connectSSE() {
    const es = new EventSource("/api/events");
    es.addEventListener("reload", function() {
      fetchSlides();
    });
    es.addEventListener("connected", function() {
      console.log("Podium: live reload connected");
    });
    es.onerror = function() {
      es.close();
      setTimeout(connectSSE, 2000);
    };
  }

  // ---- Keyboard navigation ----
  document.addEventListener("keydown", function(e) {
    // If help is visible, any key closes it
    if (helpOverlay.classList.contains("visible")) {
      helpOverlay.classList.remove("visible");
      e.preventDefault();
      return;
    }

    switch (e.key) {
      case "ArrowRight": case "l": case "n": case " ": case "Enter": case "PageDown":
        e.preventDefault(); nextSlide(); break;
      case "ArrowLeft": case "h": case "p": case "Backspace": case "PageUp":
        e.preventDefault(); prevSlide(); break;
      case "Home": case "g":
        e.preventDefault(); goToSlide(0); break;
      case "End": case "G":
        e.preventDefault(); goToSlide(slides.length - 1); break;
      case "s":
        e.preventDefault(); toggleNotes(); break;
      case "t":
        e.preventDefault(); cycleTheme(); break;
      case "?":
        e.preventDefault(); toggleHelp(); break;
      default:
        // Number keys 1-9 to jump
        if (e.key >= "1" && e.key <= "9") {
          e.preventDefault();
          goToSlide(parseInt(e.key) - 1);
        }
    }
  });

  // ---- Touch support ----
  let touchStartX = 0;
  document.addEventListener("touchstart", function(e) {
    touchStartX = e.changedTouches[0].screenX;
  });
  document.addEventListener("touchend", function(e) {
    const dx = e.changedTouches[0].screenX - touchStartX;
    if (Math.abs(dx) > 50) {
      if (dx < 0) nextSlide(); else prevSlide();
    }
  });

  // ---- Theme selector ----
  themeSelect.addEventListener("change", function() {
    setTheme(this.value);
  });

  // ---- Init ----
  fetchSlides();
  connectSSE();
})();
</script>
</body>
</html>
`
