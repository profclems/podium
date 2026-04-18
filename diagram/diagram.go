package diagram

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var mermaidBlockRe = regexp.MustCompile("(?s)```mermaid\n(.*?)```")

var (
	cacheMu sync.RWMutex
	cache   = make(map[string]string)
)

// Placeholders maps placeholder tags to rendered diagram strings.
type Placeholders struct {
	entries map[string]string
}

// ProcessMermaidBlocks replaces mermaid code blocks with placeholders and
// renders them as terminal-quality box-drawing diagrams.
func ProcessMermaidBlocks(content string, width int) (string, *Placeholders) {
	ph := &Placeholders{entries: make(map[string]string)}

	if !mermaidBlockRe.MatchString(content) {
		return content, ph
	}

	result := mermaidBlockRe.ReplaceAllStringFunc(content, func(match string) string {
		submatch := mermaidBlockRe.FindStringSubmatch(match)
		if len(submatch) < 2 {
			return match
		}

		src := strings.TrimSpace(submatch[1])
		h := sha256.Sum256([]byte(src))
		id := hex.EncodeToString(h[:8])
		placeholder := "PODIUMDIAGRAM" + id

		rendered := getCachedOrRender(src, width)
		ph.entries[placeholder] = rendered

		// Return as its own paragraph — no backticks (inline code adds styling)
		return "\n" + placeholder + "\n"
	})

	return result, ph
}

func getCachedOrRender(src string, width int) string {
	h := sha256.Sum256([]byte(src))
	key := hex.EncodeToString(h[:]) + ":" + strconv.Itoa(width)

	cacheMu.RLock()
	if cached, ok := cache[key]; ok {
		cacheMu.RUnlock()
		return cached
	}
	cacheMu.RUnlock()

	rendered := renderDiagram(src, width)

	cacheMu.Lock()
	cache[key] = rendered
	cacheMu.Unlock()

	return rendered
}

// ClearCache clears the diagram render cache.
func ClearCache() {
	cacheMu.Lock()
	clear(cache)
	cacheMu.Unlock()
}

// ReplacePlaceholders substitutes diagram placeholders in glamour-rendered output.
// Glamour wraps placeholder text in ANSI codes and padding spaces. We replace
// the entire line(s) containing the placeholder to remove all glamour styling.
func ReplacePlaceholders(rendered string, ph *Placeholders) string {
	if ph == nil || len(ph.entries) == 0 {
		return rendered
	}

	for placeholder, diag := range ph.entries {
		lines := strings.Split(rendered, "\n")
		var result []string
		for _, line := range lines {
			if strings.Contains(line, placeholder) {
				// Replace the entire glamour-styled line with the raw diagram
				result = append(result, diag)
			} else {
				result = append(result, line)
			}
		}
		rendered = strings.Join(result, "\n")
	}

	return rendered
}

func renderDiagram(src string, _ int) string {
	lines := strings.Split(src, "\n")
	if len(lines) == 0 {
		return src
	}

	header := strings.TrimSpace(lines[0])
	lower := strings.ToLower(header)

	switch {
	case strings.HasPrefix(lower, "graph ") || strings.HasPrefix(lower, "flowchart "):
		dir := "LR"
		parts := strings.Fields(header)
		if len(parts) >= 2 {
			dir = strings.ToUpper(parts[len(parts)-1])
		}
		return renderFlowchart(lines[1:], dir)
	case strings.HasPrefix(lower, "sequencediagram"):
		return renderSequence(lines[1:])
	default:
		return renderGenericBox(src)
	}
}

// ── Node & Edge parsing ──

type fnode struct {
	id, label, shape string
}

type fedge struct {
	from, to, label string
}

var (
	nodeRe  = regexp.MustCompile(`(\w+)(?:\[([^\]]+)\]|\(([^)]+)\)|\{([^}]+)\}|\(\[([^\]]+)\]\))?`)
	arrowRe = regexp.MustCompile(`(\w+(?:\[[^\]]*\]|\([^)]*\)|\{[^}]*\}|\(\[[^\]]*\]\))?)\s*(-+->?|=+=>?|-.->)(?:\|([^|]*)\|)?\s*(\w+(?:\[[^\]]*\]|\([^)]*\)|\{[^}]*\}|\(\[[^\]]*\]\))?)`)
)

func parseNode(raw string) fnode {
	m := nodeRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return fnode{id: raw, label: raw, shape: "box"}
	}
	n := fnode{id: m[1], shape: "box"}
	switch {
	case m[2] != "":
		n.label, n.shape = m[2], "box"
	case m[3] != "":
		n.label, n.shape = m[3], "round"
	case m[4] != "":
		n.label, n.shape = m[4], "diamond"
	case m[5] != "":
		n.label, n.shape = m[5], "stadium"
	default:
		n.label = m[1]
	}
	return n
}

// chainArrowRe splits chained arrows like "A --> B --> C" into segments
var chainArrowRe = regexp.MustCompile(`\s*(-+->?|=+=>?|-.->)(?:\|([^|]*)\|)?\s*`)

func parseGraph(lines []string) (map[string]fnode, []fedge, []string) {
	nodes := make(map[string]fnode)
	var edges []fedge
	var order []string

	addNode := func(n fnode) {
		if _, ok := nodes[n.id]; !ok {
			nodes[n.id] = n
			order = append(order, n.id)
		}
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(line, "style") ||
			strings.HasPrefix(line, "class") || strings.HasPrefix(line, "click") ||
			strings.HasPrefix(line, "linkStyle") || strings.HasPrefix(line, "subgraph") ||
			line == "end" {
			continue
		}

		// Split on arrows to handle chained expressions like A --> B --> C
		parts := chainArrowRe.Split(line, -1)
		arrows := chainArrowRe.FindAllStringSubmatch(line, -1)

		if len(parts) < 2 {
			// No arrows found — standalone node
			n := parseNode(line)
			addNode(n)
			continue
		}

		// Parse each node in the chain
		chainNodes := make([]fnode, len(parts))
		for i, p := range parts {
			chainNodes[i] = parseNode(strings.TrimSpace(p))
			addNode(chainNodes[i])
		}

		// Create edges between consecutive nodes
		for i := 0; i < len(chainNodes)-1; i++ {
			label := ""
			if i < len(arrows) && len(arrows[i]) > 2 {
				label = arrows[i][2]
			}
			edges = append(edges, fedge{from: chainNodes[i].id, to: chainNodes[i+1].id, label: label})
		}
	}
	return nodes, edges, order
}

// ── Box-drawing node rendering ──

// Unicode box characters
const (
	boxH  = '─'
	boxV  = '│'
	boxTL = '┌'
	boxTR = '┐'
	boxBL = '└'
	boxBR = '┘'
	rndTL = '╭'
	rndTR = '╮'
	rndBL = '╰'
	rndBR = '╯'
	arwR  = '>'
	arwL  = '<'
	arwD  = 'v'
	arwU  = '^'
)

func runeLen(s string) int {
	return len([]rune(s))
}

func drawBox(label, shape string) []string {
	w := runeLen(label) + 4 // 1 border + 1 pad each side
	hBar := strings.Repeat(string(boxH), w-2)

	var tl, tr, bl, br rune
	switch shape {
	case "round", "stadium":
		tl, tr, bl, br = rndTL, rndTR, rndBL, rndBR
	case "diamond":
		tl, tr, bl, br = boxTL, boxTR, boxBL, boxBR
	default:
		tl, tr, bl, br = boxTL, boxTR, boxBL, boxBR
	}

	top := string(tl) + hBar + string(tr)
	mid := string(boxV) + " " + label + " " + string(boxV)
	if shape == "diamond" {
		mid = "< " + label + " >"
	}
	bot := string(bl) + hBar + string(br)

	return []string{top, mid, bot}
}

func boxWidth(label string) int {
	return runeLen(label) + 4
}

// ── Canvas-based rendering ──

// conn tracks which directions a cell connects to.
type conn struct {
	up, down, left, right bool
}

type canvas struct {
	cells [][]rune
	conns [][]conn
	w, h  int
}

func newCanvas(w, h int) *canvas {
	cells := make([][]rune, h)
	conns := make([][]conn, h)
	for i := range cells {
		cells[i] = make([]rune, w)
		conns[i] = make([]conn, w)
		for j := range cells[i] {
			cells[i][j] = ' '
		}
	}
	return &canvas{cells: cells, conns: conns, w: w, h: h}
}

func (c *canvas) set(x, y int, ch rune) {
	if x >= 0 && x < c.w && y >= 0 && y < c.h {
		c.cells[y][x] = ch
	}
}

// setEdge sets a cell using the connection-tracking system.
// It merges connections and picks the correct junction character.
func (c *canvas) setEdge(x, y int, cn conn) {
	if x < 0 || x >= c.w || y < 0 || y >= c.h {
		return
	}
	// Merge with existing connections
	existing := c.conns[y][x]
	merged := conn{
		up:    existing.up || cn.up,
		down:  existing.down || cn.down,
		left:  existing.left || cn.left,
		right: existing.right || cn.right,
	}
	c.conns[y][x] = merged
	c.cells[y][x] = junctionChar(merged)
}

func junctionChar(cn conn) rune {
	u, d, l, r := cn.up, cn.down, cn.left, cn.right

	switch {
	case u && d && l && r:
		return '┼'
	case u && d && l:
		return '┤'
	case u && d && r:
		return '├'
	case u && l && r:
		return '┴'
	case d && l && r:
		return '┬'
	case u && d:
		return boxV
	case l && r:
		return boxH
	case d && r:
		return boxTL
	case d && l:
		return boxTR
	case u && r:
		return boxBL
	case u && l:
		return boxBR
	case u, d:
		return boxV
	case l, r:
		return boxH
	default:
		return ' '
	}
}

func (c *canvas) writeStr(x, y int, s string) {
	col := 0
	for _, ch := range s {
		c.set(x+col, y, ch)
		col++
	}
}

func (c *canvas) String() string {
	var lines []string
	for _, row := range c.cells {
		lines = append(lines, strings.TrimRight(string(row), " "))
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// ── Flowchart rendering ──

func renderFlowchart(lines []string, dir string) string {
	nodes, edges, order := parseGraph(lines)
	if len(nodes) == 0 {
		return renderGenericBox(strings.Join(lines, "\n"))
	}

	chains := buildChains(edges, order)

	if dir == "TD" || dir == "TB" {
		return renderFlowchartTD(nodes, edges, chains)
	}
	return renderFlowchartLR(nodes, edges, chains)
}

func renderFlowchartLR(nodes map[string]fnode, edges []fedge, _ [][]string) string {
	const nodeH = 3
	const vGap = 2
	const hGap = 3

	// Assign depth (column rank) using BFS
	outgoing := make(map[string][]string)
	incoming := make(map[string][]string)
	for _, e := range edges {
		outgoing[e.from] = append(outgoing[e.from], e.to)
		incoming[e.to] = append(incoming[e.to], e.from)
	}

	depth := make(map[string]int)
	ranks := make(map[int][]string)

	var roots []string
	for id := range nodes {
		if len(incoming[id]) == 0 {
			roots = append(roots, id)
		}
	}
	if len(roots) == 0 {
		for id := range nodes {
			roots = append(roots, id)
			break
		}
	}

	queue := make([]string, len(roots))
	copy(queue, roots)
	visited := make(map[string]bool)
	for _, r := range roots {
		depth[r] = 0
		visited[r] = true
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, next := range outgoing[id] {
			d := depth[id] + 1
			if !visited[next] || d > depth[next] {
				depth[next] = d
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	for id, d := range depth {
		ranks[d] = append(ranks[d], id)
	}

	maxDepth := 0
	for d := range ranks {
		if d > maxDepth {
			maxDepth = d
		}
	}

	// Calculate column x positions (cumulative width of widest node per rank + gaps)
	type placed struct {
		x, y, w int
	}
	positions := make(map[string]placed)

	colX := make([]int, maxDepth+1) // x start of each column
	colW := make([]int, maxDepth+1) // width of widest node in column

	for d := 0; d <= maxDepth; d++ {
		for _, id := range ranks[d] {
			w := boxWidth(nodes[id].label)
			if w > colW[d] {
				colW[d] = w
			}
		}
	}

	curX := 0
	arrowSpace := hGap // space for arrow between columns
	for d := 0; d <= maxDepth; d++ {
		colX[d] = curX
		curX += colW[d]
		if d < maxDepth {
			curX += arrowSpace
		}
	}
	totalW := curX

	// Place nodes: each rank's nodes stacked vertically
	maxY := 0
	for d := 0; d <= maxDepth; d++ {
		ids := ranks[d]
		curY := 0
		for _, id := range ids {
			w := boxWidth(nodes[id].label)
			x := colX[d] + (colW[d]-w)/2 // center in column
			positions[id] = placed{x: x, y: curY, w: w}
			curY += nodeH + vGap
		}
		if curY-vGap > maxY {
			maxY = curY - vGap
		}
	}

	// Center each column's nodes vertically
	for d := 0; d <= maxDepth; d++ {
		ids := ranks[d]
		if len(ids) == 0 {
			continue
		}
		lastP := positions[ids[len(ids)-1]]
		colH := lastP.y + nodeH
		offset := (maxY - colH) / 2
		for _, id := range ids {
			p := positions[id]
			p.y += offset
			positions[id] = p
		}
	}

	cv := newCanvas(totalW+2, maxY+1)

	// Draw nodes
	for id, p := range positions {
		n := nodes[id]
		box := drawBox(n.label, n.shape)
		for row, line := range box {
			cv.writeStr(p.x, p.y+row, line)
		}
	}

	// Draw edges using connection-aware junctions
	for _, e := range edges {
		fromP, fromOk := positions[e.from]
		toP, toOk := positions[e.to]
		if !fromOk || !toOk {
			continue
		}

		fromMidY := fromP.y + 1
		toMidY := toP.y + 1

		startX := fromP.x + fromP.w
		endX := toP.x - 1

		if fromMidY == toMidY {
			// Straight horizontal
			for x := startX; x < endX; x++ {
				cv.setEdge(x, fromMidY, conn{left: true, right: true})
			}
			cv.set(endX, fromMidY, arwR)
		} else {
			// L-shaped routing through a jog column
			jogX := startX + 1

			// Horizontal from source to jog
			cv.setEdge(startX, fromMidY, conn{left: true, right: true})

			// Jog corner at source row
			cv.setEdge(jogX, fromMidY, conn{
				left: true,
				down: fromMidY < toMidY,
				up:   fromMidY > toMidY,
			})

			// Vertical along jog column
			minY, maxYJ := fromMidY, toMidY
			if minY > maxYJ {
				minY, maxYJ = maxYJ, minY
			}
			for y := minY + 1; y < maxYJ; y++ {
				cv.setEdge(jogX, y, conn{up: true, down: true})
			}

			// Jog corner at target row
			cv.setEdge(jogX, toMidY, conn{
				right: true,
				up:    fromMidY < toMidY,
				down:  fromMidY > toMidY,
			})

			// Horizontal from jog to target
			for x := jogX + 1; x < endX; x++ {
				cv.setEdge(x, toMidY, conn{left: true, right: true})
			}
			cv.set(endX, toMidY, arwR)
		}
	}

	return cv.String()
}

func renderFlowchartTD(nodes map[string]fnode, edges []fedge, _ [][]string) string {
	const vGap = 2
	const hGap = 4
	const nodeH = 3

	// Assign depth (rank) to each node using BFS from roots
	outgoing := make(map[string][]string)
	incoming := make(map[string][]string)
	for _, e := range edges {
		outgoing[e.from] = append(outgoing[e.from], e.to)
		incoming[e.to] = append(incoming[e.to], e.from)
	}

	depth := make(map[string]int)
	ranks := make(map[int][]string) // depth -> node ids

	// Find roots (no incoming edges)
	var roots []string
	for id := range nodes {
		if len(incoming[id]) == 0 {
			roots = append(roots, id)
		}
	}
	if len(roots) == 0 {
		// Cycle — pick first node
		for id := range nodes {
			roots = append(roots, id)
			break
		}
	}

	// BFS to assign depths
	queue := make([]string, len(roots))
	copy(queue, roots)
	visited := make(map[string]bool)
	for _, r := range roots {
		depth[r] = 0
		visited[r] = true
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, next := range outgoing[id] {
			d := depth[id] + 1
			if !visited[next] || d > depth[next] {
				depth[next] = d
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	for id, d := range depth {
		ranks[d] = append(ranks[d], id)
	}

	// Layout: each rank is a row; nodes in same rank placed side-by-side
	type placed struct {
		x, y, w int
	}
	positions := make(map[string]placed)

	maxW := 0
	maxDepth := 0
	for d := range ranks {
		if d > maxDepth {
			maxDepth = d
		}
	}

	for d := 0; d <= maxDepth; d++ {
		ids := ranks[d]
		rowY := d * (nodeH + vGap)

		totalW := 0
		for _, id := range ids {
			totalW += boxWidth(nodes[id].label)
		}
		totalW += max(len(ids)-1, 0) * hGap
		if totalW > maxW {
			maxW = totalW
		}

		curX := 0
		for _, id := range ids {
			w := boxWidth(nodes[id].label)
			positions[id] = placed{x: curX, y: rowY, w: w}
			curX += w + hGap
		}
	}

	// Center each rank horizontally
	for d := 0; d <= maxDepth; d++ {
		ids := ranks[d]
		if len(ids) == 0 {
			continue
		}
		// Find rightmost edge
		rightmost := 0
		for _, id := range ids {
			p := positions[id]
			if p.x+p.w > rightmost {
				rightmost = p.x + p.w
			}
		}
		offset := (maxW - rightmost) / 2
		for _, id := range ids {
			p := positions[id]
			p.x += offset
			positions[id] = p
		}
	}

	totalH := (maxDepth+1)*nodeH + maxDepth*vGap
	cv := newCanvas(maxW+4, totalH+1)

	// Draw nodes
	for id, p := range positions {
		n := nodes[id]
		box := drawBox(n.label, n.shape)
		for row, line := range box {
			cv.writeStr(p.x, p.y+row, line)
		}
	}

	// Draw edges using connection-aware junctions
	for _, e := range edges {
		fromP, fromOk := positions[e.from]
		toP, toOk := positions[e.to]
		if !fromOk || !toOk {
			continue
		}

		fromMidX := fromP.x + fromP.w/2
		toMidX := toP.x + toP.w/2

		startY := fromP.y + nodeH
		endY := toP.y - 1

		if fromMidX == toMidX {
			// Straight vertical
			for y := startY; y < endY; y++ {
				cv.setEdge(fromMidX, y, conn{up: true, down: true})
			}
			cv.set(fromMidX, endY, arwD)
		} else {
			// L-shaped: vertical down, horizontal jog, vertical down
			jogY := startY

			// Vertical from source to jog row
			cv.setEdge(fromMidX, jogY, conn{up: true, down: false, left: fromMidX > toMidX, right: fromMidX < toMidX})

			// Horizontal jog
			minX, maxXJ := fromMidX, toMidX
			if minX > maxXJ {
				minX, maxXJ = maxXJ, minX
			}
			for x := minX + 1; x < maxXJ; x++ {
				cv.setEdge(x, jogY, conn{left: true, right: true})
			}

			// Target corner
			cv.setEdge(toMidX, jogY, conn{down: true, left: toMidX > fromMidX, right: toMidX < fromMidX})

			// Vertical down to target
			for y := jogY + 1; y < endY; y++ {
				cv.setEdge(toMidX, y, conn{up: true, down: true})
			}
			cv.set(toMidX, endY, arwD)
		}
	}

	return cv.String()
}

func buildChains(edges []fedge, order []string) [][]string {
	isTarget := make(map[string]bool)
	outgoing := make(map[string][]string)
	for _, e := range edges {
		isTarget[e.to] = true
		outgoing[e.from] = append(outgoing[e.from], e.to)
	}

	var starts []string
	for _, id := range order {
		if !isTarget[id] {
			starts = append(starts, id)
		}
	}
	if len(starts) == 0 && len(order) > 0 {
		starts = []string{order[0]}
	}

	visited := make(map[string]bool)
	var chains [][]string

	for _, start := range starts {
		if visited[start] {
			continue
		}
		chain := []string{start}
		visited[start] = true
		cur := start
		for {
			nexts := outgoing[cur]
			if len(nexts) == 0 {
				break
			}
			next := nexts[0]
			if visited[next] {
				break
			}
			chain = append(chain, next)
			visited[next] = true
			cur = next
			for _, alt := range nexts[1:] {
				if !visited[alt] {
					starts = append(starts, alt)
				}
			}
		}
		chains = append(chains, chain)
	}

	return chains
}

// ── Sequence diagram rendering ──

var (
	seqParticipantRe = regexp.MustCompile(`(?i)participant\s+(\w+)(?:\s+as\s+(.+))?`)
	seqArrowRe       = regexp.MustCompile(`(\w+)\s*(->>?|-->>?)\s*(\w+)\s*:\s*(.+)`)
)

func renderSequence(lines []string) string {
	type participant struct{ id, label string }
	type message struct{ from, to, label, style string }

	var participants []participant
	known := make(map[string]bool)
	var messages []message

	addP := func(id string) {
		if !known[id] {
			participants = append(participants, participant{id, id})
			known[id] = true
		}
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}

		if m := seqParticipantRe.FindStringSubmatch(line); m != nil {
			label := m[1]
			if m[2] != "" {
				label = m[2]
			}
			if !known[m[1]] {
				participants = append(participants, participant{m[1], label})
				known[m[1]] = true
			}
			continue
		}

		if m := seqArrowRe.FindStringSubmatch(line); m != nil {
			addP(m[1])
			addP(m[3])
			messages = append(messages, message{m[1], m[3], m[4], m[2]})
		}
	}

	if len(participants) == 0 {
		return renderGenericBox(strings.Join(lines, "\n"))
	}

	// Column width based on widest participant or message
	colWidth := 20
	for _, p := range participants {
		if runeLen(p.label)+4 > colWidth {
			colWidth = runeLen(p.label) + 4
		}
	}

	positions := make(map[string]int)
	for i, p := range participants {
		positions[p.id] = i
	}

	totalW := colWidth * len(participants)
	totalH := 4 + len(messages)*2 + 1 // header boxes + gap + messages + footer
	cv := newCanvas(totalW, totalH)

	// Draw participant boxes at top and compute lifeline x positions
	lifelineX := make([]int, len(participants))
	for i, p := range participants {
		bw := boxWidth(p.label)
		x := i*colWidth + (colWidth-bw)/2
		box := drawBox(p.label, "box")
		for row, line := range box {
			cv.writeStr(x, row, line)
		}
		lifelineX[i] = x + bw/2
	}

	// Draw lifelines and messages
	baseY := 4 // one row gap after boxes
	for msgIdx, msg := range messages {
		y := baseY + msgIdx*2

		// Draw lifelines at this row
		for i := range participants {
			cv.set(lifelineX[i], y, boxV)
		}

		fromX := lifelineX[positions[msg.from]]
		toX := lifelineX[positions[msg.to]]

		if fromX == toX {
			continue
		}

		startX, endX := fromX, toX
		if startX > endX {
			startX, endX = endX, startX
		}

		isDashed := strings.Contains(msg.style, "--")

		for x := startX + 1; x < endX; x++ {
			if isDashed {
				cv.set(x, y, '┄')
			} else {
				cv.set(x, y, boxH)
			}
		}

		if fromX < toX {
			cv.set(endX, y, arwR)
		} else {
			cv.set(startX, y, arwL)
		}

		// Label above arrow
		labelY := y - 1
		if labelY >= 0 {
			mid := (fromX + toX) / 2
			labelX := max(mid-runeLen(msg.label)/2, 0)
			for i := range participants {
				cv.set(lifelineX[i], labelY, boxV)
			}
			cv.writeStr(labelX, labelY, msg.label)
		}
	}

	footerY := baseY + len(messages)*2
	for i := range participants {
		cv.set(lifelineX[i], footerY, boxV)
	}

	return cv.String()
}

// ── Generic fallback ──

func renderGenericBox(src string) string {
	lines := strings.Split(src, "\n")
	maxLen := 0
	for _, line := range lines {
		maxLen = max(maxLen, runeLen(line))
	}
	boxWidth := max(maxLen, 12)

	var b strings.Builder
	hBar := strings.Repeat(string(boxH), boxWidth-9)
	b.WriteString(string(boxTL) + string(boxH) + " diagram " + hBar + string(boxTR) + "\n")

	for _, line := range lines {
		b.WriteString(string(boxV) + " ")
		b.WriteString(line)
		b.WriteString(strings.Repeat(" ", boxWidth-runeLen(line)))
		b.WriteString(" " + string(boxV) + "\n")
	}

	b.WriteString(string(boxBL) + strings.Repeat(string(boxH), boxWidth+2) + string(boxBR))
	return b.String()
}
