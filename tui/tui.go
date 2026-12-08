package tui

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	ui "github.com/Owloops/termui/v3"
	"github.com/Owloops/termui/v3/widgets"

	"github.com/Owloops/tfjournal/run"
	"github.com/Owloops/tfjournal/storage"
	uw "github.com/Owloops/tfjournal/widgets"
)

const (
	_runsHeading    = "Runs"
	_searchHeading  = "Search"
	_noRunSelected  = "No run selected"
	_searchIdleText = "/ to search"
	_noRunsMessage  = "No runs found. Use 'tfjournal -- terraform apply' to record runs."
	_brand          = " tfjournal "
	_headerGap      = "  "
	_noFilters      = "no filters"
	_helpHint       = "?:help"
)

type viewMode int

const (
	viewModeDetails viewMode = iota
	viewModeEvents
	viewModeTimeline
	viewModeOutput
)

type focusPanel int

const (
	focusRuns focusPanel = iota
	focusContent
)

var _tabs = []struct {
	mode  viewMode
	key   string
	label string
}{
	{viewModeDetails, "d", "Details"},
	{viewModeEvents, "e", "Events"},
	{viewModeTimeline, "t", "Timeline"},
	{viewModeOutput, "o", "Output"},
}

type App struct {
	store        storage.Store
	hybrid       *storage.HybridStore
	listOpts     storage.ListOptions
	version      string
	pal          palette
	runs         []*run.Run
	filteredRuns []*run.Run
	selectedIdx  int
	searchMode   bool
	searchQuery  string
	showHelp     bool
	focus        focusPanel
	viewMode     viewMode
	outputScroll int

	screen       *screen
	header       *uw.Bar
	keybar       *uw.Bar
	tabsBar      *uw.Bar
	searchWidget *uw.SearchBox
	runsFrame    *uw.Framed
	runsList     *widgets.List
	content      *uw.Framed
	detailsView  *widgets.Paragraph
	eventsTable  *widgets.Table
	ganttChart   *GanttChart
	outputView   *widgets.List

	mu        sync.Mutex
	isLoading bool
	isOffline bool
}

type snapshot struct {
	runs      []*run.Run
	filtered  []*run.Run
	selected  *run.Run
	isLoading bool
	isOffline bool
}

func New(store storage.Store, opts storage.ListOptions, version string) *App {
	a := &App{
		store:       store,
		listOpts:    opts,
		selectedIdx: 0,
		showHelp:    true,
		viewMode:    viewModeDetails,
		version:     version,
		pal:         newPalette(),
	}
	if h, ok := store.(*storage.HybridStore); ok {
		a.hybrid = h
	}
	return a
}

func (a *App) Run() error {
	if err := ui.Init(); err != nil {
		return fmt.Errorf("failed to initialize termui: %w", err)
	}
	defer ui.Close()

	if err := a.loadRuns(); err != nil {
		return err
	}

	a.initWidgets()
	a.screen = newScreen(a)
	a.termSize()
	a.refresh()
	return a.eventLoop()
}

func (a *App) termSize() {
	width, height := ui.TerminalDimensions()
	a.screen.SetRect(0, 0, width, height)
}

func (a *App) loadRuns() error {
	if a.hybrid != nil {
		return a.loadRunsHybrid()
	}
	runs, err := a.store.ListRuns(a.listOpts)
	if err != nil {
		return fmt.Errorf("failed to load runs: %w", err)
	}
	a.runs = runs
	a.filteredRuns = runs
	return nil
}

func (a *App) loadRunsHybrid() error {
	localRuns, err := a.hybrid.ListRunsLocal(a.listOpts)
	if err != nil {
		return fmt.Errorf("failed to load runs: %w", err)
	}

	a.mu.Lock()
	a.runs = localRuns
	a.filteredRuns = localRuns
	a.isLoading = true
	a.mu.Unlock()

	go a.fetchS3Runs()
	return nil
}

func (a *App) fetchS3Runs() {
	allRuns, err := a.store.ListRuns(a.listOpts)

	a.mu.Lock()
	a.isLoading = false
	if err == nil {
		a.runs = allRuns
		a.filteredRuns = filterRuns(allRuns, a.searchQuery)
		a.isOffline = false
	} else {
		a.isOffline = true
	}
	a.mu.Unlock()

	a.clampSelection()
	a.render()
}

func (a *App) initWidgets() {
	p := a.pal

	a.header = uw.NewBar()
	a.keybar = uw.NewBar()
	a.tabsBar = uw.NewBar()

	a.searchWidget = uw.NewSearchBox()

	a.runsList = widgets.NewList()
	a.runsList.WrapText = false
	a.runsList.TextStyle = p.text
	a.runsList.SelectedRowStyle = p.selected
	a.runsFrame = uw.NewFramed(a.runsList, &a.runsList.Block)

	a.detailsView = widgets.NewParagraph()
	a.detailsView.TextStyle = p.text

	a.eventsTable = widgets.NewTable()
	a.eventsTable.TextStyle = p.text
	a.eventsTable.RowSeparator = false

	a.ganttChart = NewGanttChart()
	a.ganttChart.BarColor = _colorBrand
	a.ganttChart.PendingColor = ui.ColorYellow
	a.ganttChart.LabelStyle = p.text
	a.ganttChart.HeaderStyle = p.strong

	a.outputView = widgets.NewList()
	a.outputView.WrapText = false
	a.outputView.TextStyle = p.text
	a.outputView.SelectedRowStyle = p.selected

	a.content = uw.NewFramed(a.detailsView, &a.detailsView.Block)
	a.setContentBody()
}

func (a *App) setContentBody() {
	switch a.viewMode {
	case viewModeEvents:
		a.content.Body, a.content.BodyBlock = a.eventsTable, &a.eventsTable.Block
	case viewModeTimeline:
		a.content.Body, a.content.BodyBlock = a.ganttChart, &a.ganttChart.Block
	case viewModeOutput:
		a.content.Body, a.content.BodyBlock = a.outputView, &a.outputView.Block
	default:
		a.content.Body, a.content.BodyBlock = a.detailsView, &a.detailsView.Block
	}
}

func (a *App) snapshot() snapshot {
	a.mu.Lock()
	defer a.mu.Unlock()

	s := snapshot{runs: a.filteredRuns, isLoading: a.isLoading, isOffline: a.isOffline}
	if a.selectedIdx >= 0 && a.selectedIdx < len(a.filteredRuns) {
		s.selected = a.filteredRuns[a.selectedIdx]
		s.filtered = a.filteredRuns
	}
	return s
}

func (a *App) render() {
	a.prepare()
	ui.Render(a.screen)
}

// prepare syncs widget chrome (frames, header, keybar, tabs) with the current state.
func (a *App) prepare() {
	p := a.pal
	s := a.snapshot()
	focusRuns := !a.searchMode && a.focus == focusRuns

	a.header.Left, a.header.Right = a.headerSpans(s)
	a.keybar.Left = a.keyHintSpans()
	a.keybar.Right = []uw.Span{{Text: a.storageNote(), Style: p.muted}}
	if a.version != "" {
		a.keybar.Right = append(a.keybar.Right, uw.Span{Text: _headerGap + a.version, Style: p.faint})
	}
	a.tabsBar.Left = a.tabSpans()
	a.tabsBar.Right = a.syncSpans(s)

	searchAside := ""
	if a.searchMode && a.searchQuery != "" {
		searchAside = fmt.Sprintf("%d of %d match", len(a.filteredRuns), len(a.runs))
	}
	a.searchWidget.Frame = a.frame(_searchHeading, searchAside, a.searchMode)
	a.searchWidget.TextStyle = p.muted
	a.searchWidget.Text = _searchIdleText
	if a.searchMode {
		a.searchWidget.TextStyle = p.strong
		a.searchWidget.Text = "/" + a.searchQuery
	}

	runsAside := strconv.Itoa(len(s.runs))
	if len(s.runs) != len(a.runs) {
		runsAside = fmt.Sprintf("%d/%d", len(s.runs), len(a.runs))
	}
	a.runsFrame.Frame = a.frame(_runsHeading, runsAside, focusRuns)

	a.content.Frame = a.frame(tabLabel(a.viewMode), a.contentAside(s), a.focus == focusContent)
	a.runsList.SelectedRow = a.selectedIdx
}

func (a *App) headerSpans(s snapshot) (left, right []uw.Span) {
	p := a.pal
	gap := uw.Span{Text: _headerGap, Style: p.text}

	left = []uw.Span{{Text: _brand, Style: p.accentBar}, gap}
	switch {
	case s.selected == nil && len(a.runs) == 0:
		left = append(left, uw.Span{Text: "no runs recorded", Style: p.muted})
	case s.selected == nil:
		left = append(left, uw.Span{Text: _noRunSelected, Style: p.muted})
	default:
		r := s.selected
		status := statusStyle(p, r.Status)
		left = append(left,
			uw.Span{Text: truncate(r.Workspace, 28), Style: p.strong},
			gap,
			uw.Span{Text: statusPill(r.Status), Style: pill(status)},
			gap,
			uw.Span{Text: r.Timestamp.Format("01-02 15:04"), Style: p.faint},
		)
	}

	ok, failed, running := 0, 0, 0
	for _, r := range s.filtered {
		switch r.Status {
		case run.StatusSuccess:
			ok++
		case run.StatusFailed:
			failed++
		case run.StatusRunning:
			running++
		}
	}
	right = []uw.Span{
		{Text: "✓ ", Style: p.good}, {Text: strconv.Itoa(ok), Style: p.text},
		{Text: "  ✗ ", Style: p.bad}, {Text: strconv.Itoa(failed), Style: p.text},
	}
	if running > 0 {
		right = append(right, uw.Span{Text: "  ● ", Style: p.warn}, uw.Span{Text: strconv.Itoa(running), Style: p.text})
	}
	if filters := a.filtersText(); filters != _noFilters {
		right = append(right, gap, uw.Span{Text: filters, Style: p.muted})
	}
	return left, right
}

func statusPill(s run.Status) string {
	switch s {
	case run.StatusSuccess:
		return " success "
	case run.StatusFailed:
		return " failed "
	case run.StatusRunning:
		return " running "
	case run.StatusCanceled:
		return " canceled "
	default:
		return " " + string(s) + " "
	}
}

func (a *App) tabSpans() []uw.Span {
	p := a.pal
	spans := make([]uw.Span, 0, len(_tabs)*2)
	for _, tab := range _tabs {
		keyStyle, labelStyle := p.muted, p.muted
		if tab.mode == a.viewMode {
			keyStyle, labelStyle = p.accent, p.strong
		}
		spans = append(spans,
			uw.Span{Text: tab.key + ":", Style: keyStyle},
			uw.Span{Text: tab.label + _headerGap, Style: labelStyle},
		)
	}
	return spans
}

func tabLabel(mode viewMode) string {
	for _, tab := range _tabs {
		if tab.mode == mode {
			return tab.label
		}
	}
	return ""
}

func (a *App) syncSpans(s snapshot) []uw.Span {
	p := a.pal
	switch {
	case a.hybrid == nil:
		return nil
	case s.isLoading:
		return []uw.Span{{Text: "syncing…", Style: p.warn}}
	case s.isOffline:
		return []uw.Span{{Text: "offline", Style: p.bad}}
	default:
		return []uw.Span{{Text: "s:sync", Style: p.faint}}
	}
}

func (a *App) contentAside(s snapshot) string {
	if s.selected == nil {
		return ""
	}
	switch a.viewMode {
	case viewModeOutput:
		if n := len(a.outputView.Rows); n > 0 {
			return fmt.Sprintf("%d lines", n)
		}
	case viewModeEvents:
		if n := len(s.selected.Resources); n > 0 {
			return fmt.Sprintf("%d resources", n)
		}
	case viewModeTimeline:
		if d := s.selected.Duration(); d > 0 {
			return d.String()
		}
	}
	return ""
}

type keyHint struct {
	key  string
	desc string
}

func (a *App) keyHintSpans() []uw.Span {
	p := a.pal
	if !a.showHelp {
		return []uw.Span{{Text: "?", Style: p.accent}, {Text: " help", Style: p.muted}}
	}

	var hints []keyHint
	switch {
	case a.searchMode:
		hints = []keyHint{{"type", "filter"}, {"esc", "close"}}
	case a.focus == focusContent:
		hints = []keyHint{{"↑↓", "scroll"}, {"pgup/pgdn", "page"}, {"esc", "back"}, {"d/e/t/o", "views"}}
	default:
		hints = []keyHint{{"↑↓", "navigate"}, {"enter", "open"}, {"/", "search"}, {"d/e/t/o", "views"}}
		if a.hybrid != nil {
			hints = append(hints, keyHint{"s", "sync"})
		}
	}
	hints = append(hints, keyHint{"?", "help"}, keyHint{"q", "quit"})

	spans := make([]uw.Span, 0, len(hints)*2)
	for _, hint := range hints {
		spans = append(spans,
			uw.Span{Text: hint.key, Style: p.accent},
			uw.Span{Text: " " + hint.desc + _headerGap, Style: p.muted},
		)
	}
	return spans
}

func (a *App) storageNote() string {
	if a.hybrid != nil {
		return "local + s3"
	}
	return "local"
}

func (a *App) filtersText() string {
	opts := a.listOpts
	var parts []string

	if opts.Status != "" {
		parts = append(parts, "status:"+string(opts.Status))
	}
	if !opts.Since.IsZero() {
		parts = append(parts, "since:custom")
	}
	if opts.Program != "" {
		parts = append(parts, "program:"+opts.Program)
	}
	if opts.Branch != "" {
		parts = append(parts, "branch:"+opts.Branch)
	}
	if opts.HasChanges {
		parts = append(parts, "has-changes")
	}
	if opts.Limit > 0 {
		parts = append(parts, fmt.Sprintf("limit:%d", opts.Limit))
	}

	if len(parts) == 0 {
		return _noFilters
	}
	return strings.Join(parts, " · ")
}

func (a *App) updateRunsList() {
	s := a.snapshot()

	if len(s.runs) == 0 {
		a.runsList.Rows = []string{_noRunsMessage}
		return
	}

	rows := make([]string, len(s.runs))
	for i, r := range s.runs {
		rows[i] = runRow(r, a.hybrid != nil)
	}
	a.runsList.Rows = rows
}

func runRow(r *run.Run, synced bool) string {
	icon, color := "✓", "green"
	switch r.Status {
	case run.StatusFailed:
		icon, color = "✗", "red"
	case run.StatusRunning:
		icon, color = "●", "yellow"
	}

	syncIcon := ""
	if synced {
		switch r.SyncStatus {
		case run.SyncStatusLocal:
			syncIcon = " [↑](fg:yellow)"
		case run.SyncStatusRemote:
			syncIcon = " [↓](fg:blue)"
		case run.SyncStatusSynced:
			syncIcon = " [✓](fg:cyan)"
		}
	}

	return fmt.Sprintf("[%s](fg:%s) %s %s %s%s",
		icon, color, r.Timestamp.Format("01-02 15:04"), r.ChangeSummary(), truncate(r.Workspace, 16), syncIcon)
}

func (a *App) clampSelection() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.selectedIdx >= len(a.filteredRuns) {
		a.selectedIdx = len(a.filteredRuns) - 1
	}
	if a.selectedIdx < 0 {
		a.selectedIdx = 0
	}
}

func (a *App) updateDetails() {
	a.updateDetailsWithOutput(true)
}

func (a *App) updateDetailsWithOutput(loadOutput bool) {
	s := a.snapshot()

	if s.selected == nil {
		a.detailsView.Text = _noRunSelected
		a.eventsTable.Rows = [][]string{{_noRunSelected}}
		a.outputView.Rows = []string{_noRunSelected}
		return
	}

	r := s.selected
	switch a.viewMode {
	case viewModeDetails:
		a.updateDetailsPane(r)
	case viewModeEvents:
		a.updateEventsTable(r)
	case viewModeTimeline:
		a.ganttChart.SetData(r)
	case viewModeOutput:
		if loadOutput {
			a.updateOutputPane(r)
		}
	}
}

func (a *App) updateDetailsPane(r *run.Run) {
	details := fmt.Sprintf(`%s        %s
%s  %s
%s     %s
%s    %s
%s   %s
%s    %s
%s    %s
%s       %s
%s    %s`,
		label("Run"), r.ID,
		label("Workspace"), r.Workspace,
		label("Status"), formatStatus(r.Status),
		label("Started"), r.Timestamp.Format("2006-01-02 15:04:05"),
		label("Duration"), r.Duration().String(),
		label("Program"), r.Program,
		label("Command"), strings.Join(r.Command, " "),
		label("User"), r.User,
		label("Changes"), r.ChangeSummary(),
	)

	if r.Git != nil {
		gitLine := fmt.Sprintf("%s (%s)", r.Git.Commit, r.Git.Branch)
		if r.Git.Dirty {
			gitLine += " [dirty]"
		}
		details += fmt.Sprintf("\n%s        %s", label("Git"), gitLine)
	}

	if r.CI != nil {
		details += fmt.Sprintf("\n%s         %s", label("CI"), r.CI.Provider)
		if r.CI.Workflow != "" {
			details += fmt.Sprintf("\n%s   %s", label("Workflow"), r.CI.Workflow)
		}
	}

	if len(r.Resources) > 0 {
		details += "\n\n[Resources:](fg:yellow)"
		for _, res := range r.Resources {
			icon := "+"
			color := "green"
			switch res.Action {
			case "update":
				icon = "~"
				color = "yellow"
			case "destroy":
				icon = "-"
				color = "red"
			}
			details += fmt.Sprintf("\n  [%s](fg:%s) %s", icon, color, res.Address)
		}
	}

	a.detailsView.Text = details
}

func (a *App) updateOutputPane(r *run.Run) {
	a.outputView.Rows = []string{"Loading output..."}
	a.outputView.SelectedRow = 0
	a.outputScroll = 0

	go func() {
		output, err := a.store.GetOutput(r.ID)

		a.mu.Lock()
		stale := a.selectedIdx >= len(a.filteredRuns) || a.filteredRuns[a.selectedIdx].ID != r.ID
		a.mu.Unlock()
		if stale {
			return
		}

		if err != nil {
			a.outputView.Rows = []string{"No output available"}
		} else if len(output) == 0 {
			a.outputView.Rows = []string{"No output recorded for this run."}
		} else {
			a.outputView.Rows = strings.Split(string(output), "\n")
		}
		a.outputView.SelectedRow = 0
		a.outputScroll = 0
		a.render()
	}()
}

func (a *App) updateEventsTable(r *run.Run) {
	if len(r.Resources) == 0 {
		a.eventsTable.Rows = [][]string{{"No resource events recorded"}}
		a.eventsTable.RowStyles = nil
		return
	}

	rows := [][]string{{"Action", "Resource", "Duration", "Status"}}
	for _, res := range r.Resources {
		action := "+"
		switch res.Action {
		case "update":
			action = "~"
		case "destroy":
			action = "-"
		}

		status := "✓"
		switch res.Status {
		case "failed":
			status = "✗"
		case "running", "":
			status = "●"
		}

		duration := "-"
		if res.DurationMs > 0 {
			duration = fmt.Sprintf("%dms", res.DurationMs)
		}

		rows = append(rows, []string{action, res.Address, duration, status})
	}

	a.eventsTable.Rows = rows
	a.eventsTable.RowStyles = map[int]ui.Style{0: a.pal.strong}
}

func (a *App) eventLoop() error {
	uiEvents := ui.PollEvents()

	for {
		e := <-uiEvents

		if a.searchMode {
			switch e.ID {
			case "<Escape>":
				a.exitSearch()
			case "<Backspace>", "<C-8>":
				if len(a.searchQuery) > 0 {
					a.searchQuery = a.searchQuery[:len(a.searchQuery)-1]
					a.applySearch()
				} else {
					a.render()
				}
			default:
				if len(e.ID) == 1 {
					a.searchQuery += e.ID
					a.applySearch()
				}
			}
			continue
		}

		if a.focus == focusContent {
			switch e.ID {
			case "<Escape>":
				a.focus = focusRuns
				a.render()
			case "j", "<Down>":
				a.scrollContent(1)
			case "k", "<Up>":
				a.scrollContent(-1)
			case "<PageDown>":
				a.scrollContentPage(1)
			case "<PageUp>":
				a.scrollContentPage(-1)
			case "g":
				a.scrollContentTop()
			case "G":
				a.scrollContentBottom()
			case "/":
				a.enterSearch()
			case "e":
				a.switchView(viewModeEvents)
			case "t":
				a.switchView(viewModeTimeline)
			case "d":
				a.switchView(viewModeDetails)
			case "o":
				a.switchView(viewModeOutput)
			case "?":
				a.showHelp = !a.showHelp
				a.render()
			case "q", "<C-c>":
				return nil
			}
			continue
		}

		switch e.ID {
		case "q", "<C-c>":
			return nil
		case "<Resize>":
			if payload, ok := e.Payload.(ui.Resize); ok {
				a.screen.SetRect(0, 0, payload.Width, payload.Height)
				a.render()
			}
		case "j", "<Down>":
			a.navigate(1)
		case "k", "<Up>":
			a.navigate(-1)
		case "g":
			a.selectedIdx = 0
			a.updateDetails()
			a.render()
		case "G":
			if len(a.filteredRuns) > 0 {
				a.selectedIdx = len(a.filteredRuns) - 1
				a.updateDetails()
				a.render()
			}
		case "<Enter>":
			a.focus = focusContent
			a.render()
		case "e":
			a.switchView(viewModeEvents)
		case "t":
			a.switchView(viewModeTimeline)
		case "d":
			a.switchView(viewModeDetails)
		case "o":
			a.switchView(viewModeOutput)
		case "s":
			if a.hybrid != nil {
				a.syncRuns()
			}
		case "/":
			a.enterSearch()
		case "?":
			a.showHelp = !a.showHelp
			a.render()
		}
	}
}

func (a *App) enterSearch() {
	a.searchMode = true
	a.searchQuery = ""
	a.render()
}

func (a *App) exitSearch() {
	a.searchMode = false
	a.searchQuery = ""
	a.applySearch()
}

func (a *App) scrollContent(delta int) {
	if a.viewMode != viewModeOutput {
		return
	}
	totalRows := len(a.outputView.Rows)
	visibleRows := a.outputView.Inner.Dy()
	if totalRows <= visibleRows {
		return
	}

	a.outputScroll = max(0, min(a.outputScroll+delta, totalRows-visibleRows))
	if delta > 0 {
		a.outputView.SelectedRow = min(a.outputScroll+visibleRows-1, totalRows-1)
	} else {
		a.outputView.SelectedRow = a.outputScroll
	}
	a.render()
}

func (a *App) scrollContentPage(delta int) {
	if a.viewMode != viewModeOutput {
		return
	}
	if delta > 0 {
		a.outputView.ScrollPageDown()
	} else {
		a.outputView.ScrollPageUp()
	}
	a.render()
}

func (a *App) scrollContentTop() {
	if a.viewMode != viewModeOutput {
		return
	}
	a.outputView.ScrollTop()
	a.render()
}

func (a *App) scrollContentBottom() {
	if a.viewMode != viewModeOutput {
		return
	}
	a.outputView.ScrollBottom()
	a.render()
}

func (a *App) syncRuns() {
	a.mu.Lock()
	if a.isLoading {
		a.mu.Unlock()
		return
	}
	a.isLoading = true
	a.mu.Unlock()

	a.render()
	go a.uploadAndRefresh()
}

func (a *App) uploadAndRefresh() {
	_, _ = a.hybrid.Sync()
	a.refreshSyncStatus()
}

func (a *App) refreshSyncStatus() {
	remoteIDs, err := a.hybrid.ListS3RunIDs()

	a.mu.Lock()
	a.isLoading = false
	if err == nil {
		for _, r := range a.runs {
			if remoteIDs[r.ID] {
				r.SyncStatus = run.SyncStatusSynced
			} else {
				r.SyncStatus = run.SyncStatusLocal
			}
		}
	}
	a.mu.Unlock()

	a.updateRunsList()
	a.render()
}

func (a *App) switchView(mode viewMode) {
	if a.viewMode == mode {
		return
	}
	a.viewMode = mode
	a.setContentBody()
	a.updateDetails()
	a.render()
}

func (a *App) navigate(direction int) {
	if len(a.filteredRuns) == 0 {
		return
	}

	a.selectedIdx = max(0, min(a.selectedIdx+direction, len(a.filteredRuns)-1))
	a.updateDetailsWithOutput(a.viewMode == viewModeOutput)
	a.render()
}

func (a *App) applySearch() {
	var selectedID string
	if a.selectedIdx < len(a.filteredRuns) {
		selectedID = a.filteredRuns[a.selectedIdx].ID
	}

	if a.searchQuery == "" {
		a.filteredRuns = a.runs
	} else {
		a.filteredRuns = filterRuns(a.runs, a.searchQuery)
	}

	a.selectedIdx = 0
	for i, r := range a.filteredRuns {
		if r.ID == selectedID {
			a.selectedIdx = i
			break
		}
	}

	a.updateRunsList()
	a.updateDetails()
	a.render()
}

func (a *App) refresh() {
	a.clampSelection()
	a.updateRunsList()
	a.updateDetails()
	a.render()
}

func formatStatus(s run.Status) string {
	switch s {
	case run.StatusSuccess:
		return "[✓ success](fg:green)"
	case run.StatusFailed:
		return "[✗ failed](fg:red)"
	case run.StatusRunning:
		return "[● running](fg:yellow)"
	case run.StatusCanceled:
		return "[○ canceled](fg:white)"
	default:
		return string(s)
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
