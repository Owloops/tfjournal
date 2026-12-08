package tui

import (
	"image"

	ui "github.com/Owloops/termui/v3"
	uw "github.com/Owloops/tfjournal/widgets"
)

const (
	_percent         = 100
	_sidebarPercent  = 30
	_sidebarMinWidth = 28
	_sidebarMaxWidth = 44
	_searchHeight    = 3
	_minPlaceWidth   = 4
)

// screen draws the dashboard by laying widgets out inside its own rectangle.
type screen struct {
	ui.Block
	app *App
}

func newScreen(app *App) *screen {
	s := &screen{app: app}
	s.Block = *ui.NewBlock()
	s.Border = false
	return s
}

func (s *screen) Draw(buf *ui.Buffer) {
	for _, item := range s.app.layout(s.GetRect()) {
		item.Lock()
		item.Draw(buf)
		item.Unlock()
	}
}

// layout positions every widget inside rect and returns the ones that fit.
func (a *App) layout(rect image.Rectangle) []ui.Drawable {
	var placed []ui.Drawable
	place := func(item ui.Drawable, x1, y1, x2, y2 int) {
		if x2-x1 < _minPlaceWidth || y2 <= y1 {
			return
		}
		item.SetRect(x1, y1, x2, y2)
		placed = append(placed, item)
	}

	place(a.header, rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+1)
	place(a.keybar, rect.Min.X, rect.Max.Y-1, rect.Max.X, rect.Max.Y)

	top, bottom := rect.Min.Y+1, rect.Max.Y-1

	sidebar := min(max(rect.Dx()*_sidebarPercent/_percent, _sidebarMinWidth), _sidebarMaxWidth, max(rect.Dx()-_minPlaceWidth, 0))
	x := rect.Min.X
	place(a.searchWidget, x, top, x+sidebar, top+_searchHeight)
	place(a.runsFrame, x, top+_searchHeight, x+sidebar, bottom)
	x += sidebar

	place(a.tabsBar, x, top, rect.Max.X, top+1)
	place(a.content, x, top+1, rect.Max.X, bottom)

	return placed
}

func (a *App) frame(heading, aside string, focused bool) uw.Frame {
	p := a.pal
	f := uw.Frame{Heading: heading, HeadingStyle: p.muted, Aside: aside, AsideStyle: p.muted, LineStyle: p.faint}
	if focused {
		f.HeadingStyle = p.accent
		f.LineStyle = ui.NewStyle(p.accent.Fg)
	}
	return f
}
