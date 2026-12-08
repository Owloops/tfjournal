package tui

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/Owloops/tfjournal/run"
	"github.com/Owloops/tfjournal/storage"
	uw "github.com/Owloops/tfjournal/widgets"
)

func newTestApp(runs ...*run.Run) *App {
	a := New(nil, runListOptions(), "test")
	a.initWidgets()
	a.runs = runs
	a.filteredRuns = runs
	return a
}

func runListOptions() (o storage.ListOptions) {
	o.Limit = 100
	return o
}

func placedRects(a *App, rect image.Rectangle) map[string]image.Rectangle {
	rects := map[string]image.Rectangle{}
	for _, item := range a.layout(rect) {
		switch item {
		case a.header:
			rects["header"] = item.GetRect()
		case a.keybar:
			rects["keybar"] = item.GetRect()
		case a.searchWidget:
			rects["search"] = item.GetRect()
		case a.runsFrame:
			rects["runs"] = item.GetRect()
		case a.tabsBar:
			rects["tabs"] = item.GetRect()
		case a.content:
			rects["content"] = item.GetRect()
		}
	}
	return rects
}

func TestLayoutPlacesPanels(t *testing.T) {
	a := newTestApp()
	rects := placedRects(a, image.Rect(0, 0, 100, 30))

	want := map[string]image.Rectangle{
		"header":  image.Rect(0, 0, 100, 1),
		"keybar":  image.Rect(0, 29, 100, 30),
		"search":  image.Rect(0, 1, 30, 4),
		"runs":    image.Rect(0, 4, 30, 29),
		"tabs":    image.Rect(30, 1, 100, 2),
		"content": image.Rect(30, 2, 100, 29),
	}
	for name, w := range want {
		if got := rects[name]; got != w {
			t.Errorf("%s = %v, want %v", name, got, w)
		}
	}
	if len(rects) != len(want) {
		t.Errorf("placed %d widgets, want %d", len(rects), len(want))
	}
}

func TestLayoutClampsSidebar(t *testing.T) {
	a := newTestApp()

	wide := placedRects(a, image.Rect(0, 0, 200, 30))["runs"]
	if got := wide.Dx(); got != 44 {
		t.Errorf("sidebar width on 200 columns = %d, want 44", got)
	}

	narrow := placedRects(a, image.Rect(0, 0, 60, 30))["runs"]
	if got := narrow.Dx(); got != 28 {
		t.Errorf("sidebar width on 60 columns = %d, want 28", got)
	}
}

func TestLayoutSkipsTinyRect(t *testing.T) {
	a := newTestApp()
	if got := a.layout(image.Rect(0, 0, 2, 2)); len(got) != 0 {
		t.Errorf("placed %d widgets in a 2x2 rect, want none", len(got))
	}
}

func TestHeaderSpans(t *testing.T) {
	a := newTestApp(&run.Run{
		ID:        "run_1",
		Workspace: "prod",
		Status:    run.StatusFailed,
		Timestamp: time.Date(2026, 7, 2, 15, 41, 0, 0, time.UTC),
	})
	a.selectedIdx = 0

	left, right := a.headerSpans(a.snapshot())
	if got := spansText(left); !strings.Contains(got, "prod") || !strings.Contains(got, " failed ") {
		t.Errorf("header left = %q, want workspace and status pill", got)
	}
	if got := spansText(right); !strings.Contains(got, "✗ 1") || !strings.Contains(got, "limit:100") {
		t.Errorf("header right = %q, want failure count and filters", got)
	}

	empty := newTestApp()
	if got := spansText(empty.leftSpans()); !strings.Contains(got, "no runs recorded") {
		t.Errorf("empty state = %q, want no runs recorded", got)
	}
}

func spansText(spans []uw.Span) string {
	var s strings.Builder
	for _, sp := range spans {
		s.WriteString(sp.Text)
	}
	return s.String()
}

func (a *App) leftSpans() []uw.Span {
	left, _ := a.headerSpans(a.snapshot())
	return left
}
