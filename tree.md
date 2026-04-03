# Projektstruktur goedit

```
goedit/
├── cmd/
│   └── goedit/
│       └── main.go                  # Einstiegspunkt
│
├── internal/
│   ├── app/
│   │   ├── app.go                   # App-Lifecycle, DI-Container
│   │   └── config.go                # Globale Konfiguration laden
│   │
│   ├── editor/
│   │   ├── editor.go                # Kern-Editor-Logik
│   │   ├── buffer.go                # Text-Buffer (Rope oder Gap-Buffer)
│   │   ├── cursor.go                # Cursor & Selektion
│   │   ├── history.go               # Undo/Redo-Stack
│   │   └── viewport.go              # Sichtbarer Bereich / Scrolling
│   │
│   ├── syntax/
│   │   ├── highlighter.go           # Highlighting-Interface
│   │   ├── chroma.go                # Chroma-Implementierung
│   │   └── treesitter.go            # Tree-sitter-Implementierung (optional)
│   │
│   ├── lsp/
│   │   ├── client.go                # LSP JSON-RPC Client
│   │   ├── protocol.go              # LSP-Typen (basierend auf LSP-Spec)
│   │   ├── server_manager.go        # Startet/Stoppt LSP-Server per Sprache
│   │   └── features/
│   │       ├── completion.go        # Auto-Vervollständigung
│   │       ├── diagnostics.go       # Fehler & Warnungen
│   │       ├── hover.go             # Hover-Dokumentation
│   │       └── definition.go        # Go-to-Definition
│   │
│   ├── workspace/
│   │   ├── workspace.go             # Projekt-Root, offene Ordner
│   │   ├── filetree.go              # Dateibaum-Modell
│   │   └── watcher.go               # Datei-System-Watcher (fsnotify)
│   │
│   ├── ui/
│   │   ├── window.go                # Haupt-Fenster
│   │   ├── layout.go                # Panel-Layout (Sidebar, Editor, Terminal)
│   │   ├── panels/
│   │   │   ├── editor_panel.go      # Editor-Tabs & Split-Views
│   │   │   ├── sidebar_panel.go     # Dateibaum, Suche, Git
│   │   │   ├── terminal_panel.go    # Integriertes Terminal
│   │   │   └── statusbar.go         # Statusleiste unten
│   │   ├── widgets/
│   │   │   ├── tab_bar.go           # Tab-Leiste
│   │   │   ├── code_view.go         # Das eigentliche Code-Widget
│   │   │   ├── minimap.go           # Minimap (rechts)
│   │   │   ├── gutter.go            # Zeilennummern & Git-Diff-Marker
│   │   │   └── command_palette.go   # Cmd+P Befehlspalette
│   │   └── theme/
│   │       ├── theme.go             # Theme-Interface
│   │       └── dark.go              # Dark-Mode-Implementierung
│   │
│   ├── extensions/
│   │   ├── registry.go              # Extension-Registry
│   │   ├── loader.go                # Lädt Extensions zur Laufzeit
│   │   └── api.go                   # Public API für Extensions
│   │
│   ├── keybinding/
│   │   ├── keymap.go                # Tastenkombinationen (vim/emacs/default)
│   │   └── handler.go               # Event → Command Dispatch
│   │
│   └── events/
│       ├── bus.go                   # Zentraler Event-Bus (Pub/Sub)
│       └── events.go                # Alle Event-Typen definiert
│
├── pkg/
│   ├── rope/
│   │   └── rope.go                  # Rope-Datenstruktur für großen Text
│   └── jsonrpc/
│       └── client.go                # Generischer JSON-RPC 2.0 Client
│
├── configs/
│   ├── default_settings.json
│   └── default_keybindings.json
│
├── assets/
│   ├── icons/
│   └── themes/
│
├── go.mod
├── go.sum
└── README.md
```
