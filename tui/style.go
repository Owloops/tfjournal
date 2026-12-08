package tui

import (
	ui "github.com/Owloops/termui/v3"

	"github.com/Owloops/tfjournal/run"
)

const (
	_colorMuted       ui.Color = 246
	_colorFaint       ui.Color = 244
	_colorSelectionBg ui.Color = 24
	_colorSelectionFg ui.Color = 255
	_colorBrand       ui.Color = 39
)

type palette struct {
	text      ui.Style
	strong    ui.Style
	muted     ui.Style
	faint     ui.Style
	accent    ui.Style
	accentBar ui.Style
	selected  ui.Style
	good      ui.Style
	warn      ui.Style
	bad       ui.Style
}

// newPalette picks fixed 256-colour values that stay readable on both light and
// dark terminal backgrounds: dark selection backgrounds with white text, mid
// greys for secondary text, and named colours for status.
func newPalette() palette {
	return palette{
		text:      ui.NewStyle(ui.ColorClear),
		strong:    ui.NewStyle(ui.ColorClear, ui.ColorClear, ui.ModifierBold),
		muted:     ui.NewStyle(_colorMuted),
		faint:     ui.NewStyle(_colorFaint),
		accent:    ui.NewStyle(_colorBrand, ui.ColorClear, ui.ModifierBold),
		accentBar: ui.NewStyle(ui.ColorBlack, _colorBrand),
		selected:  ui.NewStyle(_colorSelectionFg, _colorSelectionBg, ui.ModifierBold),
		good:      ui.NewStyle(ui.ColorGreen, ui.ColorClear, ui.ModifierBold),
		warn:      ui.NewStyle(ui.ColorYellow, ui.ColorClear, ui.ModifierBold),
		bad:       ui.NewStyle(ui.ColorRed, ui.ColorClear, ui.ModifierBold),
	}
}

// pill returns style with black text on its colour. Bold black renders as bright
// black in many terminals, which washes out on a coloured pill.
func pill(style ui.Style) ui.Style {
	return ui.NewStyle(ui.ColorBlack, style.Fg)
}

// label returns the plain default-coloured label for a key/value text block. It
// deliberately uses no markup: the terminal's default text colour is the one
// colour guaranteed to be readable on any palette.
func label(name string) string {
	return name + ":"
}

func statusStyle(p palette, s run.Status) ui.Style {
	switch s {
	case run.StatusSuccess:
		return p.good
	case run.StatusFailed:
		return p.bad
	case run.StatusRunning:
		return p.warn
	default:
		return p.muted
	}
}
