package scaffold

import (
	"os"
	"path/filepath"
)

const defaultTemplate = `---
title: My Presentation
author: Your Name
date: 2024
theme: dark
transition: fade
---

# My Presentation

### Your Name

Press **→** to begin

---

## Agenda

- First Topic
- Second Topic
- Third Topic

???

Remember to introduce yourself and set expectations for timing.

---

## First Topic

Key points about the first topic:

- Point one with **emphasis**
- Point two with details
- Point three with a conclusion

---

## Code Example

` + "```go" + `
package main

import "fmt"

func main() {
    fmt.Println("Hello, Podium!")
}
` + "```" + `

---

## Incremental Reveals

These points appear one at a time:

>- First point revealed
>- Second point revealed
>- Third point revealed

???

Use incremental reveals to control the flow of information.

---

## Diagram

` + "```mermaid" + `
graph LR
    A[Write Slides] --> B[Present]
    B --> C[Profit]
` + "```" + `

---

<!-- background: #1a1b26 -->

## Custom Styling

This slide has a custom background color set via a directive.

---

# Thank You!

### Questions?

---
`

// Init creates a new presentation file from the default template.
func Init(path string) error {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(defaultTemplate), 0o644)
}
