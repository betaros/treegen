package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func main() {
	inputFile := "tree.md"
	if len(os.Args) > 1 {
		inputFile = os.Args[1]
	}

	outputDir := "."
	if len(os.Args) > 2 {
		outputDir = os.Args[2]
	}

	entries, err := parseTree(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fehler beim Lesen von %s: %v\n", inputFile, err)
		os.Exit(1)
	}

	if len(entries) == 0 {
		fmt.Println("Keine Einträge gefunden.")
		return
	}

	created, skipped, errs := createStructure(outputDir, entries)

	fmt.Printf("\n✅ Fertig: %d erstellt, %d übersprungen", created, skipped)
	if errs > 0 {
		fmt.Printf(", %d Fehler", errs)
	}
	fmt.Println()
}

// entry represents a single file or directory parsed from the tree
type entry struct {
	path  string
	isDir bool
}

// parseTree reads a Markdown file and extracts file/directory paths from tree notation.
// Supports: ├──, └──, │, spaces, and comment suffixes after whitespace.
func parseTree(filename string) ([]entry, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var entries []entry
	// depthStack maps visual indent depth → path segment
	type stackItem struct {
		depth int
		name  string
	}
	var stack []stackItem

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()

		// Skip code fences, blank lines, and pure markdown (headers etc.)
		trimmed := strings.TrimSpace(line)
		if trimmed == "" ||
			strings.HasPrefix(trimmed, "```") ||
			strings.HasPrefix(trimmed, "#") ||
			strings.HasPrefix(trimmed, "-") && !strings.ContainsAny(trimmed, "├└│") {
			continue
		}

		// Only process lines that look like tree lines
		if !isTreeLine(line) {
			continue
		}

		depth, name, isDir := parseLine(line)
		if name == "" {
			continue
		}

		// Pop stack entries that are at the same or deeper level
		for len(stack) > 0 && stack[len(stack)-1].depth >= depth {
			stack = stack[:len(stack)-1]
		}

		// Build full path from stack
		parts := make([]string, 0, len(stack)+1)
		for _, s := range stack {
			parts = append(parts, s.name)
		}
		parts = append(parts, name)
		fullPath := filepath.Join(parts...)

		entries = append(entries, entry{path: fullPath, isDir: isDir})

		if isDir {
			stack = append(stack, stackItem{depth: depth, name: name})
		}
	}

	return entries, scanner.Err()
}

// isTreeLine returns true if the line contains tree-drawing characters or
// is indented content that follows a tree block.
func isTreeLine(line string) bool {
	for _, ch := range line {
		switch ch {
		case '├', '└', '│', '─':
			return true
		}
	}
	return false
}

// parseLine extracts the depth, name, and whether it's a directory from one tree line.
// Depth is measured in visual "steps" (each connector symbol = 1 step).
func parseLine(line string) (depth int, name string, isDir bool) {
	// Count the depth by the number of tree prefix groups.
	// Each group is either "│   " or "    " (4 chars) before the final connector.
	prefixEnd := 0
	runes := []rune(line)
	i := 0

	// Count leading indent groups (│ + spaces or just spaces)
	for i < len(runes) {
		// Consume one indent block: either "│   " or "    "
		if runes[i] == '│' {
			depth++
			i++
			// Skip trailing spaces of this group
			for i < len(runes) && runes[i] == ' ' {
				i++
			}
		} else if runes[i] == ' ' {
			// Count spaces — 4 spaces = 1 depth level (fallback for space-only indents)
			spaceCount := 0
			j := i
			for j < len(runes) && runes[j] == ' ' {
				spaceCount++
				j++
			}
			if j < len(runes) && (runes[j] == '│' || runes[j] == '├' || runes[j] == '└') {
				depth += spaceCount / 4
				i = j
			} else {
				break
			}
		} else {
			break
		}
	}

	// Skip the connector (├── or └──)
	if i < len(runes) && (runes[i] == '├' || runes[i] == '└') {
		i++ // ├ or └
		for i < len(runes) && (runes[i] == '─' || runes[i] == ' ') {
			i++
		}
	}

	prefixEnd = i

	// Rest of line is the name + optional comment
	rest := strings.TrimSpace(string(runes[prefixEnd:]))
	if rest == "" {
		return
	}

	// Strip inline comment (everything after first whitespace following the name)
	// e.g. "app.go                   # Einstiegspunkt"
	namePart := rest
	for j, ch := range rest {
		if unicode.IsSpace(ch) {
			namePart = rest[:j]
			break
		}
	}

	name = strings.TrimSpace(namePart)

	// Determine if directory: ends with "/" or has no extension and no dot in last segment
	if strings.HasSuffix(name, "/") {
		name = strings.TrimSuffix(name, "/")
		isDir = true
	} else if !strings.Contains(name, ".") {
		isDir = true
	}

	return
}

// createStructure creates all dirs and empty files under rootDir.
func createStructure(rootDir string, entries []entry) (created, skipped, errs int) {
	for _, e := range entries {
		fullPath := filepath.Join(rootDir, e.path)

		if e.isDir {
			if err := os.MkdirAll(fullPath, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "  ✗ Ordner: %s → %v\n", fullPath, err)
				errs++
			} else {
				fmt.Printf("  📁 %s/\n", e.path)
				created++
			}
		} else {
			// Ensure parent directory exists
			if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
				fmt.Fprintf(os.Stderr, "  ✗ Elternordner für %s → %v\n", fullPath, err)
				errs++
				continue
			}

			// Skip if file already exists
			if _, err := os.Stat(fullPath); err == nil {
				fmt.Printf("  ⏭  %s (existiert bereits)\n", e.path)
				skipped++
				continue
			}

			f, err := os.Create(fullPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  ✗ Datei: %s → %v\n", fullPath, err)
				errs++
				continue
			}
			f.Close()
			fmt.Printf("  📄 %s\n", e.path)
			created++
		}
	}
	return
}
