# 2to3c

**Colorized output wrapper for Python's `2to3` refactoring tool.**

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go](https://img.shields.io/badge/Go-1.22+-blue.svg)](https://golang.org)

---

## Features

| Feature | Description |
|---|---|
| 🎨 Per-category colors | Deprecations, skipped fixers, refactored files, diff hunks — each its own color |
| 🔢 Hex colors | `#FF6347`, `FF6347`, `#F63`, named, abbreviations, combined specs — full go-make_colors syntax |
| ⚙️ INI config | Per-user config via `go-config-get` with XDG-aware auto-discovery |
| ➕➖ Diff colors | Green additions, red removals, magenta hunk headers |
| 😀 Emoji | Optional emoji prefixes on key lines |
| 📊 Summary | Optional stats line (refactored / skipped / warnings) |
| 🔗 Two modes | Pipe: `2to3 … \| 2to3c`  ·  Direct: `2to3c -w file.py` |

---

## Build

```bash
go mod tidy
go build -o 2to3c ./cmd/2to3c         # Linux / macOS
go build -o 2to3c.exe ./cmd/2to3c     # Windows
```

Install globally:

```bash
go install github.com/cumulus13/2to3c/cmd/2to3c@latest
```

---

## Usage

### Pipe mode

```bash
2to3 -w test.py | 2to3c
```

### Direct mode

```bash
2to3c -w test.py
2to3c -w -n test.py      # no backup files
```

### Flags

```
-v            Print version and exit
-c <file>     Config file path (default: auto-discover 2to3c.ini)
-no-color     Disable colored output
-w            Pass -w to 2to3 (write changes in-place)
-n            Pass -n to 2to3 (no backup files)
```

---

## Configuration

Copy `2to3c.ini` to one of the auto-discovered locations:

| Platform | Locations (in priority order) |
|---|---|
| Linux / macOS | `~/.config/2to3c/2to3c.ini`, `~/.2to3c.ini`, `/etc/2to3c/2to3c.ini` |
| Windows | `%APPDATA%\2to3c\2to3c.ini`, `%USERPROFILE%\.2to3c.ini` |

Or pass explicitly: `2to3c -c /path/to/2to3c.ini -w file.py`

### `2to3c.ini`

```ini
[colors]
timestamp        = cyan
deprecation_warn = yellow
skipping         = #FFA500
refactored       = #00BFFF
diff_header      = bold-white
diff_old         = red
diff_new         = green
diff_context     = white
hunk_header      = magenta
files_modified   = bold-lightgreen
error            = bold-lightred
info             = white

[display]
show_emoji = true
show_stats = true
```

Color values accept any `go-make_colors` syntax:

| Syntax | Example |
|---|---|
| Named | `red`, `green`, `lightcyan`, `magenta` |
| Hex 6-digit | `#FF0000` or `FF0000` |
| Hex 3-digit | `#F00` |
| Abbreviation | `r`, `g`, `lb`, `lc`, `lw` |
| Combined spec | `bold-red-yellow` (attrs + fg + bg, any order, `-` `_` or `,`) |

---

## Environment variables

| Variable | Effect |
|---|---|
| `MAKE_COLORS=0` | Disable all color output |
| `MAKE_COLORS_FORCE=1` | Force ANSI output even when piped |
| `MAKE_COLORS_DEBUG=1` | Print color-parsing debug to stderr |

---

## Sample output

```
[18:46:19.62] C:\PROJECTS\psyslog >> 2to3 -w test.py    ← cyan timestamp
⏭️  RefactoringTool: Skipping optional fixer: buffer     ← orange
⏭️  RefactoringTool: Skipping optional fixer: idioms     ← orange
✏️  RefactoringTool: Refactored test.py                  ← sky blue
📄 --- test.py     (original)                            ← bold white
📄 +++ test.py     (refactored)                          ← bold white
    @@ -123,8 +123,8 @@                                  ← magenta
➖ -        import ConfigParser                          ← red
➕ +        import configparser                          ← green
📝 RefactoringTool: Files that were modified:            ← bold lightgreen
📝 RefactoringTool:   test.py

── Summary ── refactored: 1  skipped: 4  warnings: 1
```

---

## Project structure

```
2to3c/
├── cmd/
│   └── 2to3c/
│       └── main.go                CLI entry point
├── internal/
│   ├── colorizer/
│   │   └── colorizer.go           Line classifier + color application
│   └── config/
│       └── config.go              INI config loader (go-config-get)
├── 2to3c.ini                      Default / example config
├── .gitignore
├── go.mod
└── README.md
```

---

## 👤 Author
        
[Hadi Cahyadi](mailto:cumulus13@gmail.com)
    

[![Buy Me a Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/cumulus13)

[![Donate via Ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/cumulus13)
 
[Support me on Patreon](https://www.patreon.com/cumulus13)

---

## License

License: [MIT © Hadi Cahyadi](LICENSE)

