package tui

import (
	"math"
	"strconv"

	ui "github.com/Owloops/termui/v3"
	"github.com/gdamore/tcell/v2"

	"github.com/Owloops/tfjournal/run"
)

const (
	_gradientSteps = 48
	_rgbColorBits  = 64

	_colorMuted       ui.Color = 246
	_colorFaint       ui.Color = 244
	_colorSelectionBg ui.Color = 24
	_colorSelectionFg ui.Color = 255
	_colorBrand       ui.Color = 39
)

var _blueGradient = []gradientStop{
	{at: 0, red: 0x1e, green: 0x40, blue: 0xaf},
	{at: 1, red: 0x60, green: 0xa5, blue: 0xfa},
}

type gradientStop struct {
	at               float64
	red, green, blue int32
}

type palette struct {
	text      ui.Style
	strong    ui.Style
	muted     ui.Style
	faint     ui.Style
	accent    ui.Style
	accentBar ui.Style
	chart     []ui.Style
	selected  ui.Style
	good      ui.Style
	warn      ui.Style
	bad       ui.Style
}

func newPalette() palette {
	return palette{
		text:      ui.NewStyle(ui.ColorClear),
		strong:    ui.NewStyle(ui.ColorClear, ui.ColorClear, ui.ModifierBold),
		muted:     ui.NewStyle(_colorMuted),
		faint:     ui.NewStyle(_colorFaint),
		accent:    ui.NewStyle(_colorBrand, ui.ColorClear, ui.ModifierBold),
		accentBar: ui.NewStyle(ui.ColorBlack, _colorBrand),
		chart:     chartGradient(),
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

// label returns markup that paints name in bold muted grey, for key/value text blocks.
// The accent colour is avoided here because some palettes render it too dark next to the values.
func label(name string) string {
	return "[" + name + ":](fg:" + strconv.Itoa(int(_colorMuted)) + ",mod:bold)"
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

func chartGradient() []ui.Style {
	if strconv.IntSize < _rgbColorBits {
		return []ui.Style{ui.NewStyle(_colorBrand)}
	}

	gradient := make([]ui.Style, 0, _gradientSteps)
	for step := range _gradientSteps {
		position := float64(step) / float64(_gradientSteps-1)
		gradient = append(gradient, ui.NewStyle(gradientColor(_blueGradient, position)))
	}
	return gradient
}

func gradientColor(stops []gradientStop, position float64) ui.Color {
	low, high := stops[0], stops[len(stops)-1]
	for i := 1; i < len(stops); i++ {
		if position <= stops[i].at {
			low, high = stops[i-1], stops[i]
			break
		}
	}

	ratio := (position - low.at) / (high.at - low.at)
	mix := func(from, to int32) int32 {
		return from + int32(math.Round(float64(to-from)*ratio))
	}
	return rgbColor(mix(low.red, high.red), mix(low.green, high.green), mix(low.blue, high.blue))
}

func rgbColor(red, green, blue int32) ui.Color {
	rgb := tcell.NewRGBColor(red, green, blue)
	return ui.Color(rgb) //nolint:gosec // RGB colours carry flag bits above 32, which chartGradient checks fit in int
}
