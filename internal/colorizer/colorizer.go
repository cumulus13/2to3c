// Package colorizer classifies each line of 2to3 output and applies
// ANSI color using github.com/cumulus13/go-make_colors.
//
// Priority order for line classification:
//   1. DeprecationWarning / deprecated / may not be able to parse
//   2. RefactoringTool: Skipping …
//   3. RefactoringTool: Refactored …
//   4. RefactoringTool: Files that were … / trailing filenames
//   5. RefactoringTool: (other info)
//   6. Diff header (--- / +++)
//   7. Diff hunk header (@@ …)
//   8. Diff removal line (-)
//   9. Diff addition line (+)
//  10. Diff context line (space-prefixed, inside diff block)
//  11. Timestamp lines [HH:MM:SS.xx] …
//  12. Fallthrough — line returned unchanged

package colorizer

import (
	"fmt"
	"strings"

	mc "github.com/cumulus13/go-make_colors/pkg/makecolors"

	"github.com/cumulus13/2to3c/internal/config"
)

// Colorizer applies color to 2to3 output lines.
type Colorizer struct {
	cfg    *config.Config
	inDiff bool
	stats  struct {
		refactored int
		skipped    int
		warnings   int
	}
}

// New returns a ready Colorizer for the given config.
func New(cfg *config.Config) *Colorizer {
	return &Colorizer{cfg: cfg}
}

// Colorize classifies line and returns its colored (or plain) version.
func (c *Colorizer) Colorize(line string) string {
	col := c.cfg.Colors

	switch {
	// ── Deprecation / Python runtime warnings ────────────────────────────
	case isDeprecation(line):
		c.stats.warnings++
		return c.paint(line, col.DeprecationWarn)

	// ── RefactoringTool status lines ─────────────────────────────────────
	case isSkipping(line):
		c.stats.skipped++
		return emoji(c.cfg, "⏭️  ") + c.paint(line, col.Skipping)

	case isRefactored(line):
		c.stats.refactored++
		return emoji(c.cfg, "✏️  ") + c.paint(line, col.Refactored)

	case isFilesModified(line):
		return emoji(c.cfg, "📝 ") + c.paint(line, col.FilesModified)

	case isRefactoringToolInfo(line):
		return c.paint(line, col.Info)

	// ── Diff header lines (--- / +++) ─────────────────────────────────────
	case isDiffHeader(line):
		c.inDiff = true
		return emoji(c.cfg, "📄 ") + c.paint(line, col.DiffHeader)

	// ── Lines below only apply once we are inside a diff block ────────────
	case c.inDiff && isHunkHeader(line):
		return c.paint(line, col.HunkHeader)

	case c.inDiff && isDiffRemoval(line):
		return emoji(c.cfg, "➖ ") + c.paint(line, col.DiffOld)

	case c.inDiff && isDiffAddition(line):
		return emoji(c.cfg, "➕ ") + c.paint(line, col.DiffNew)

	case c.inDiff && isDiffContext(line):
		return c.paint(line, col.DiffContext)

	// ── Timestamp line  [HH:MM:SS.xx] path >> cmd ────────────────────────
	case isTimestamp(line):
		return c.colorizeTimestamp(line)

	default:
		return line
	}
}

// Error returns an error-styled string.
func (c *Colorizer) Error(msg string) string {
	if c.cfg.NoColor {
		return "ERROR: " + msg
	}
	return c.paint("ERROR: "+msg, c.cfg.Colors.Error)
}

// PrintStats prints a summary line to stdout.
func (c *Colorizer) PrintStats() {
	if !c.cfg.Display.ShowStats {
		return
	}
	line := fmt.Sprintf(
		"── Summary ── refactored: %d  skipped: %d  warnings: %d",
		c.stats.refactored, c.stats.skipped, c.stats.warnings,
	)
	fmt.Println()
	fmt.Println(c.paint(line, "bold-cyan"))
}

// ── internal helpers ──────────────────────────────────────────────────────────

// paint applies a go-make_colors spec to text.
// spec may be named ("red"), hex ("#FF0000"), combined ("bold-red-yellow"),
// abbreviation ("lr"), or rich markup ("[bold red]…[/]").
// When cfg.NoColor is true the text is returned unchanged.
func (c *Colorizer) paint(text, spec string) string {
	if c.cfg.NoColor || spec == "" {
		return text
	}
	return mc.Sprint(text, spec, "")
}

// colorizeTimestamp colours the [HH:MM:SS] bracket in the timestamp colour
// and the rest of the line in the info colour.
func (c *Colorizer) colorizeTimestamp(line string) string {
	end := strings.Index(line, "]")
	if end < 0 {
		return c.paint(line, c.cfg.Colors.Timestamp)
	}
	return c.paint(line[:end+1], c.cfg.Colors.Timestamp) +
		c.paint(line[end+1:], c.cfg.Colors.Info)
}

func emoji(cfg *config.Config, e string) string {
	if cfg.Display.ShowEmoji {
		return e
	}
	return ""
}

// ── line classifiers ──────────────────────────────────────────────────────────

func isDeprecation(l string) bool {
	return strings.Contains(l, "DeprecationWarning") ||
		strings.Contains(l, "deprecated") ||
		strings.Contains(l, "may not be able to parse")
}

func isSkipping(l string) bool {
	return strings.HasPrefix(l, "RefactoringTool: Skipping")
}

func isRefactored(l string) bool {
	return strings.HasPrefix(l, "RefactoringTool: Refactored")
}

func isFilesModified(l string) bool {
	return strings.HasPrefix(l, "RefactoringTool: Files that were") ||
		(strings.HasPrefix(l, "RefactoringTool:") &&
			strings.HasSuffix(strings.TrimSpace(l), ".py"))
}

func isRefactoringToolInfo(l string) bool {
	return strings.HasPrefix(l, "RefactoringTool:")
}

func isDiffHeader(l string) bool {
	return strings.HasPrefix(l, "--- ") || strings.HasPrefix(l, "+++ ")
}

func isHunkHeader(l string) bool {
	return strings.HasPrefix(l, "@@ ")
}

func isDiffRemoval(l string) bool {
	return strings.HasPrefix(l, "-") && !strings.HasPrefix(l, "---")
}

func isDiffAddition(l string) bool {
	return strings.HasPrefix(l, "+") && !strings.HasPrefix(l, "+++")
}

func isDiffContext(l string) bool {
	return len(l) > 0 && l[0] == ' '
}

func isTimestamp(l string) bool {
	return len(l) > 0 && l[0] == '[' && strings.Contains(l, ":")
}
