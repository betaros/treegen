package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const version = "2.0.0"

// ── i18n ─────────────────────────────────────────────────────────────────────

// Messages holds every user-visible string, loaded from a JSON language file.
type Messages struct {
	Lang            string `json:"lang"`
	UsageHeader     string `json:"usage_header"`
	UsageLine       string `json:"usage_line"`
	UsageOptions    string `json:"usage_options"`
	FlagLang        string `json:"flag_lang"`
	FlagLangDir     string `json:"flag_lang_dir"`
	FlagDry         string `json:"flag_dry"`
	FlagVerbose     string `json:"flag_verbose"`
	FlagHelp        string `json:"flag_help"`
	FlagVersion     string `json:"flag_version"`
	DefaultInput    string `json:"default_input"`
	DefaultOutput   string `json:"default_output"`
	ErrRead         string `json:"err_read"`
	ErrNoEntries    string `json:"err_no_entries"`
	ErrMkdir        string `json:"err_mkdir"`
	ErrParent       string `json:"err_parent"`
	ErrCreate       string `json:"err_create"`
	ErrLangLoad     string `json:"err_lang_load"`
	ErrLangFallback string `json:"err_lang_fallback"`
	DryRunHint      string `json:"dry_run_hint"`
	CreatedDir      string `json:"created_dir"`
	CreatedFile     string `json:"created_file"`
	SkippedFile     string `json:"skipped_file"`
	Summary         string `json:"summary"`
	Version         string `json:"version"`
}

// englishFallback is compiled-in so the tool works without any i18n/ directory.
var englishFallback = Messages{
	Lang:            "en",
	UsageHeader:     "Usage:",
	UsageLine:       "  treegen [options] [input.md] [output-directory]",
	UsageOptions:    "Options:",
	FlagLang:        "Language (de, en, fr, es, ja). Default: system language",
	FlagLangDir:     "Directory containing language files (default: ./i18n)",
	FlagDry:         "Dry run – show what would be created without creating files",
	FlagVerbose:     "Verbose output",
	FlagHelp:        "Show help",
	FlagVersion:     "Show version",
	DefaultInput:    "tree.md",
	DefaultOutput:   "current directory",
	ErrRead:         "Error reading %q: %v",
	ErrNoEntries:    "No entries found in %q.",
	ErrMkdir:        "Could not create directory: %s → %v",
	ErrParent:       "Could not create parent directory for %s → %v",
	ErrCreate:       "Could not create file: %s → %v",
	ErrLangLoad:     "Could not load language file %q: %v",
	ErrLangFallback: "Falling back to English.",
	DryRunHint:      "── DRY RUN – no files will be created ──",
	CreatedDir:      "📁  %s/",
	CreatedFile:     "📄  %s",
	SkippedFile:     "⏭   %s (already exists)",
	Summary:         "\n✅  Done: %d created, %d skipped, %d errors\n",
	Version:         "treegen v" + version,
}

// loadMessages finds and parses the JSON file for the requested language.
// Falls back to englishFallback on any error.
func loadMessages(langCode, langDir string) Messages {
	path := filepath.Join(langDir, langCode+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		if langCode != "en" {
			fmt.Fprintf(os.Stderr, englishFallback.ErrLangLoad+"\n", path, err)
			fmt.Fprintln(os.Stderr, englishFallback.ErrLangFallback)
		}
		return englishFallback
	}
	var m Messages
	if err := json.Unmarshal(data, &m); err != nil {
		fmt.Fprintf(os.Stderr, englishFallback.ErrLangLoad+"\n", path, err)
		fmt.Fprintln(os.Stderr, englishFallback.ErrLangFallback)
		return englishFallback
	}
	return m
}

// systemLang returns a two-letter language code from env vars, fallback "en".
func systemLang() string {
	for _, env := range []string{"LANGUAGE", "LANG", "LC_ALL", "LC_MESSAGES"} {
		val := os.Getenv(env)
		if len(val) >= 2 {
			code := strings.ToLower(val[:2])
			switch code {
			case "de", "en", "fr", "es", "ja":
				return code
			}
		}
	}
	return "en"
}

// ── domain types ─────────────────────────────────────────────────────────────

type entry struct {
	path  string
	isDir bool
}

// ── CLI ──────────────────────────────────────────────────────────────────────

func main() {
	// Pre-parse: detect --lang / --lang-dir before building the real flag set
	// so that flag descriptions are already in the correct language.
	preLang := systemLang()
	preLangDir := "./i18n"
	for i, arg := range os.Args[1:] {
		switch {
		case strings.HasPrefix(arg, "--lang=") || strings.HasPrefix(arg, "-lang="):
			preLang = strings.SplitN(arg, "=", 2)[1]
		case (arg == "--lang" || arg == "-lang") && i+1 < len(os.Args)-1:
			preLang = os.Args[i+2]
		case strings.HasPrefix(arg, "--lang-dir=") || strings.HasPrefix(arg, "-lang-dir="):
			preLangDir = strings.SplitN(arg, "=", 2)[1]
		case (arg == "--lang-dir" || arg == "-lang-dir") && i+1 < len(os.Args)-1:
			preLangDir = os.Args[i+2]
		}
	}

	msg := loadMessages(preLang, preLangDir)

	fs := flag.NewFlagSet("treegen", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)

	var (
		flagLang    = fs.String("lang", preLang, msg.FlagLang)
		flagLangDir = fs.String("lang-dir", preLangDir, msg.FlagLangDir)
		flagDry     = fs.Bool("dry-run", false, msg.FlagDry)
		flagVerbose = fs.Bool("verbose", false, msg.FlagVerbose)
		flagHelp    = fs.Bool("help", false, msg.FlagHelp)
		flagVersion = fs.Bool("version", false, msg.FlagVersion)
	)

	fs.Usage = func() {
		fmt.Println(msg.UsageHeader)
		fmt.Println(msg.UsageLine)
		fmt.Println()
		fmt.Println(msg.UsageOptions)
		fs.PrintDefaults()
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}

	// Reload if --lang changed after initial load
	if *flagLang != preLang || *flagLangDir != preLangDir {
		msg = loadMessages(*flagLang, *flagLangDir)
	}

	if *flagHelp {
		fs.Usage()
		return
	}
	if *flagVersion {
		fmt.Println(msg.Version)
		return
	}

	args := fs.Args()
	inputFile := msg.DefaultInput
	if len(args) > 0 {
		inputFile = args[0]
	}
	outputDir := "."
	if len(args) > 1 {
		outputDir = args[1]
	}

	entries, err := parseTree(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, msg.ErrRead+"\n", inputFile, err)
		os.Exit(1)
	}
	if len(entries) == 0 {
		fmt.Fprintf(os.Stderr, msg.ErrNoEntries+"\n", inputFile)
		os.Exit(1)
	}

	if *flagDry {
		fmt.Println(msg.DryRunHint)
	}

	created, skipped, errs := createStructure(outputDir, entries, *flagDry, *flagVerbose, msg)
	fmt.Printf(msg.Summary, created, skipped, errs)
}

// ── parser ────────────────────────────────────────────────────────────────────

func parseTree(filename string) ([]entry, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	type stackItem struct {
		depth int
		name  string
	}
	var (
		entries []entry
		stack   []stackItem
	)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if trimmed == "" ||
			strings.HasPrefix(trimmed, "```") ||
			strings.HasPrefix(trimmed, "#") ||
			(strings.HasPrefix(trimmed, "-") && !strings.ContainsAny(trimmed, "├└│")) {
			continue
		}
		if !isTreeLine(line) {
			continue
		}

		depth, name, isDir := parseLine(line)
		if name == "" {
			continue
		}

		for len(stack) > 0 && stack[len(stack)-1].depth >= depth {
			stack = stack[:len(stack)-1]
		}

		parts := make([]string, 0, len(stack)+1)
		for _, s := range stack {
			parts = append(parts, s.name)
		}
		parts = append(parts, name)

		entries = append(entries, entry{path: filepath.Join(parts...), isDir: isDir})

		if isDir {
			stack = append(stack, stackItem{depth: depth, name: name})
		}
	}
	return entries, scanner.Err()
}

func isTreeLine(line string) bool {
	for _, ch := range line {
		switch ch {
		case '├', '└', '│', '─':
			return true
		}
	}
	return false
}

func parseLine(line string) (depth int, name string, isDir bool) {
	runes := []rune(line)
	i := 0

	for i < len(runes) {
		if runes[i] == '│' {
			depth++
			i++
			for i < len(runes) && runes[i] == ' ' {
				i++
			}
		} else if runes[i] == ' ' {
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

	if i < len(runes) && (runes[i] == '├' || runes[i] == '└') {
		i++
		for i < len(runes) && (runes[i] == '─' || runes[i] == ' ') {
			i++
		}
	}

	rest := strings.TrimSpace(string(runes[i:]))
	if rest == "" {
		return
	}

	namePart := rest
	for j, ch := range rest {
		if unicode.IsSpace(ch) {
			namePart = rest[:j]
			break
		}
	}
	name = strings.TrimSpace(namePart)

	switch {
	case strings.HasSuffix(name, "/"):
		name = strings.TrimSuffix(name, "/")
		isDir = true
	case !strings.Contains(name, "."):
		isDir = true
	}
	return
}

// ── creator ───────────────────────────────────────────────────────────────────

func createStructure(rootDir string, entries []entry, dryRun, verbose bool, msg Messages) (created, skipped, errs int) {
	for _, e := range entries {
		fullPath := filepath.Join(rootDir, e.path)

		if e.isDir {
			if dryRun {
				fmt.Printf(msg.CreatedDir+"\n", e.path)
				created++
				continue
			}
			if err := os.MkdirAll(fullPath, 0755); err != nil {
				fmt.Fprintf(os.Stderr, msg.ErrMkdir+"\n", fullPath, err)
				errs++
			} else {
				if verbose {
					fmt.Printf(msg.CreatedDir+"\n", e.path)
				}
				created++
			}
			continue
		}

		// File
		if dryRun {
			fmt.Printf(msg.CreatedFile+"\n", e.path)
			created++
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			fmt.Fprintf(os.Stderr, msg.ErrParent+"\n", fullPath, err)
			errs++
			continue
		}
		if _, err := os.Stat(fullPath); err == nil {
			if verbose {
				fmt.Printf(msg.SkippedFile+"\n", e.path)
			}
			skipped++
			continue
		}
		f, err := os.Create(fullPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, msg.ErrCreate+"\n", fullPath, err)
			errs++
			continue
		}
		f.Close()
		fmt.Printf(msg.CreatedFile+"\n", e.path)
		created++
	}
	return
}
