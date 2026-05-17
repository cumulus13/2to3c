// Package config loads 2to3c settings from an INI config file
// using github.com/cumulus13/go-config-get.
//
// Config file name: 2to3c.ini
// Auto-discovered via XDG / platform standard locations.
//
// [colors]
// timestamp        = cyan
// deprecation_warn = yellow
// skipping         = #FFA500
// refactored       = #00BFFF
// diff_header      = bold-white
// diff_old         = red
// diff_new         = green
// diff_context     = white
// hunk_header      = magenta
// files_modified   = bold-lightgreen
// error            = bold-lightred
// info             = white
//
// [display]
// show_emoji = true
// show_stats = true

package config

import (
	"os"

	"github.com/cumulus13/go-config-get/configget"
)

// Colors holds a color spec string for each line category.
// Any value accepted by go-make_colors works: named, hex (#FF0000),
// 3-digit hex (#F00), no-hash hex (FF0000), abbreviations,
// combined spec (bold-red-yellow), or rich markup ([bold red]).
type Colors struct {
	Timestamp       string
	DeprecationWarn string
	Skipping        string
	Refactored      string
	DiffHeader      string
	DiffOld         string
	DiffNew         string
	DiffContext     string
	HunkHeader      string
	FilesModified   string
	Error           string
	Info            string
}

// Display holds display-related flags.
type Display struct {
	ShowEmoji bool
	ShowStats bool
}

// Config is the parsed runtime configuration.
type Config struct {
	Colors  Colors
	Display Display
	NoColor bool // set by -no-color flag or MAKE_COLORS=0
}

var defaults = Config{
	Colors: Colors{
		Timestamp:       "cyan",
		DeprecationWarn: "yellow",
		Skipping:        "#FFA500",
		Refactored:      "#00BFFF",
		DiffHeader:      "bold-white",
		DiffOld:         "red",
		DiffNew:         "green",
		DiffContext:     "white",
		HunkHeader:      "magenta",
		FilesModified:   "bold-lightgreen",
		Error:           "bold-lightred",
		Info:            "white",
	},
	Display: Display{
		ShowEmoji: true,
		ShowStats: true,
	},
}

// Load reads config from cfgPath (if non-empty) or auto-discovers 2to3c.ini.
func Load(cfgPath string) *Config {
	cfg := defaults

	if os.Getenv("MAKE_COLORS") == "0" {
		cfg.NoColor = true
	}

	var cg *configget.ConfigGet
	if cfgPath != "" {
		cg = configget.New(cfgPath, "2to3c", configget.Options{})
	} else {
		cg = configget.New("2to3c.ini", "2to3c", configget.Options{})
	}

	c := cg.WithSection("colors")
	cfg.Colors.Timestamp = c.String("timestamp", defaults.Colors.Timestamp)
	cfg.Colors.DeprecationWarn = c.String("deprecation_warn", defaults.Colors.DeprecationWarn)
	cfg.Colors.Skipping = c.String("skipping", defaults.Colors.Skipping)
	cfg.Colors.Refactored = c.String("refactored", defaults.Colors.Refactored)
	cfg.Colors.DiffHeader = c.String("diff_header", defaults.Colors.DiffHeader)
	cfg.Colors.DiffOld = c.String("diff_old", defaults.Colors.DiffOld)
	cfg.Colors.DiffNew = c.String("diff_new", defaults.Colors.DiffNew)
	cfg.Colors.DiffContext = c.String("diff_context", defaults.Colors.DiffContext)
	cfg.Colors.HunkHeader = c.String("hunk_header", defaults.Colors.HunkHeader)
	cfg.Colors.FilesModified = c.String("files_modified", defaults.Colors.FilesModified)
	cfg.Colors.Error = c.String("error", defaults.Colors.Error)
	cfg.Colors.Info = c.String("info", defaults.Colors.Info)

	d := cg.WithSection("display")
	cfg.Display.ShowEmoji = d.Bool("show_emoji", defaults.Display.ShowEmoji)
	cfg.Display.ShowStats = d.Bool("show_stats", defaults.Display.ShowStats)

	return &cfg
}
