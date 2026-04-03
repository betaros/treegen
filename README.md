# treegen

> Generate a complete directory and file scaffold from a Markdown tree definition.

`treegen` reads a `tree.md` file containing a Unix-style directory tree (the kind produced by the `tree` command or written by hand) and creates every folder and empty file it describes. Inline comments are stripped automatically, so you can annotate your tree without affecting the output.

---

## Features

- **Markdown-aware parser** — ignores code fences, headings, and bullet lists; only acts on actual tree lines (`├──`, `└──`, `│`)
- **Inline comment stripping** — `app.go   # Entry point` → creates `app.go`
- **Multilingual output** — UI strings loaded from JSON files in `i18n/`; auto-detects system language via `$LANG`
- **Dry-run mode** — preview exactly what would be created, without touching the filesystem
- **Verbose mode** — show directory creations and skipped files in addition to new files
- **Safe by default** — existing files are never overwritten, only skipped
- **Zero dependencies** — pure Go standard library

---

## Installation

```bash
git clone https://github.com/yourname/treegen.git
cd treegen
go build -o treegen .
```

Or install directly:

```bash
go install github.com/yourname/treegen@latest
```

---

## Quick Start

1. Create a `tree.md` describing your project layout:

```
goedit/
├── cmd/
│   └── goedit/
│       └── main.go          # Entry point
├── internal/
│   ├── editor/
│   │   ├── buffer.go        # Gap-buffer implementation
│   │   └── cursor.go        # Cursor & selection
│   └── lsp/
│       └── client.go        # LSP JSON-RPC client
├── go.mod
└── README.md
```

2. Run `treegen`:

```bash
treegen tree.md ./myproject
```

3. Done — the full structure exists on disk.

---

## Usage

```
treegen [options] [input.md] [output-directory]
```

| Argument | Default | Description |
|---|---|---|
| `input.md` | `tree.md` | Path to the Markdown file containing the tree |
| `output-directory` | `.` (current directory) | Root under which the structure is created |

### Options

| Flag | Description |
|---|---|
| `-lang <code>` | Language for all output (`de`, `en`, `fr`, `es`, `ja`). Defaults to system language. |
| `-lang-dir <path>` | Directory containing language JSON files. Default: `./i18n` |
| `-dry-run` | Show what would be created without writing anything |
| `-verbose` | Also print directory creations and skipped files |
| `-version` | Print version and exit |
| `-help` | Print usage and exit |

### Examples

```bash
# Use tree.md in the current directory, output here too
treegen

# Specify a different input file and target directory
treegen architecture.md ./scaffold

# Preview without creating anything
treegen --dry-run tree.md ./myproject

# Force German output regardless of system locale
treegen --lang=de tree.md

# Use language files from a custom path
treegen --lang=fr --lang-dir=/etc/treegen/i18n tree.md ./out

# Verbose: see every directory created and every file skipped
treegen --verbose tree.md ./myproject
```

---

## Tree Format

`treegen` understands the standard Unix tree notation:

```
project/
├── src/
│   ├── main.go
│   └── util/
│       └── helper.go
├── docs/
│   └── index.md
└── go.mod
```

**Directory detection rules:**

| Name | Interpreted as |
|---|---|
| `foldername` (no `.`) | Directory |
| `foldername/` (trailing slash) | Directory |
| `filename.ext` (contains `.`) | File |

**Inline comments** — anything after the first whitespace following the name is ignored:

```
├── server.go          # HTTP handler — ignored
└── config.json        // also ignored
```

---

## Internationalization

All user-visible strings are stored in JSON files under `i18n/`. The tool ships with five languages:

| File | Language |
|---|---|
| `i18n/en.json` | English |
| `i18n/de.json` | German |
| `i18n/fr.json` | French |
| `i18n/es.json` | Spanish |
| `i18n/ja.json` | Japanese |

### Adding a new language

1. Copy `i18n/en.json` to `i18n/<code>.json` (e.g. `i18n/pt.json`)
2. Translate every value — keep all keys unchanged
3. Use it: `treegen --lang=pt tree.md`

No recompilation needed. If a language file cannot be loaded, the tool prints a warning and falls back to English. English is also compiled in as a hard fallback, so the binary works correctly even without any `i18n/` directory present.

### Language file structure

```json
{
  "lang":            "en",
  "usage_header":    "Usage:",
  "usage_line":      "  treegen [options] [input.md] [output-directory]",
  "err_read":        "Error reading %q: %v",
  "created_dir":     "📁  %s/",
  "created_file":    "📄  %s",
  "skipped_file":    "⏭   %s (already exists)",
  "summary":         "\n✅  Done: %d created, %d skipped, %d errors\n",
  ...
}
```

Values that contain `%s`, `%q`, or `%d` are Go format strings — preserve them exactly in translations.

---

## Project Layout

```
treegen/
├── main.go       # Parser, creator, CLI, i18n loader
├── i18n/
│   ├── en.json
│   ├── de.json
│   ├── fr.json
│   ├── es.json
│   └── ja.json
└── README.md
```

---

## How It Works

```
tree.md  ──►  Parser  ──►  []entry{path, isDir}  ──►  Creator  ──►  filesystem
                │                                         │
           strips fences,                          MkdirAll / Create
           comments, headers                       skips existing files
```

The parser walks each line, counts indent depth from `│` characters, maintains a path stack, and emits a flat list of `(path, isDir)` pairs. The creator then iterates that list in order, creating directories with `os.MkdirAll` and files with `os.Create`.

---

## License

MIT — see [LICENSE](LICENSE) for details.
