package widgets

import (
	"image"

	ui "github.com/Owloops/termui/v3"
	rw "github.com/mattn/go-runewidth"
)

// RowList is a non-wrapping list that highlights the selected row with a
// background while keeping each cell's own foreground colour, so status icons
// stay green or red under the selection.
type RowList struct {
	ui.Block
	Rows             []string
	SelectedRow      int
	TextStyle        ui.Style
	SelectedRowStyle ui.Style

	topRow int
}

func NewRowList() *RowList {
	return &RowList{
		Block:            *ui.NewBlock(),
		TextStyle:        ui.NewStyle(ui.ColorClear),
		SelectedRowStyle: ui.NewStyle(ui.ColorWhite, ui.Color(24), ui.ModifierBold),
	}
}

func (l *RowList) Draw(buf *ui.Buffer) {
	l.Block.Draw(buf)
	if len(l.Rows) == 0 {
		return
	}

	height := l.Inner.Dy()
	if height <= 0 {
		return
	}
	l.SelectedRow = max(0, min(l.SelectedRow, len(l.Rows)-1))
	if l.SelectedRow >= l.topRow+height {
		l.topRow = l.SelectedRow - height + 1
	}
	if l.SelectedRow < l.topRow {
		l.topRow = l.SelectedRow
	}

	point := l.Inner.Min
	for row := l.topRow; row < len(l.Rows) && point.Y < l.Inner.Max.Y; row++ {
		cells := ui.ParseStyles(l.Rows[row], l.TextStyle)
		for _, cell := range cells {
			if point.X >= l.Inner.Max.X {
				buf.SetCell(ui.NewCell(ui.ELLIPSES, cells[len(cells)-1].Style), image.Pt(l.Inner.Max.X-1, point.Y))
				break
			}
			style := cell.Style
			if row == l.SelectedRow {
				style = l.selectedStyle(style)
			}
			buf.SetCell(ui.NewCell(cell.Rune, style), point)
			point = point.Add(image.Pt(rw.RuneWidth(cell.Rune), 0))
		}
		point = image.Pt(l.Inner.Min.X, point.Y+1)
	}

	if l.topRow > 0 {
		buf.SetCell(ui.NewCell(ui.UP_ARROW, l.TextStyle), image.Pt(l.Inner.Max.X-1, l.Inner.Min.Y))
	}
	if l.topRow+height < len(l.Rows) {
		buf.SetCell(ui.NewCell(ui.DOWN_ARROW, l.TextStyle), image.Pt(l.Inner.Max.X-1, l.Inner.Max.Y-1))
	}
}

func (l *RowList) selectedStyle(style ui.Style) ui.Style {
	if style.Fg == ui.ColorClear {
		style.Fg = l.SelectedRowStyle.Fg
	}
	style.Bg = l.SelectedRowStyle.Bg
	style.Modifier |= l.SelectedRowStyle.Modifier
	return style
}

func (l *RowList) ScrollTop() {
	l.SelectedRow = 0
}

func (l *RowList) ScrollBottom() {
	l.SelectedRow = len(l.Rows) - 1
}

func (l *RowList) ScrollPageDown() {
	l.ScrollAmount(l.Inner.Dy())
}

func (l *RowList) ScrollPageUp() {
	l.ScrollAmount(-l.Inner.Dy())
}

func (l *RowList) ScrollAmount(delta int) {
	l.SelectedRow = max(0, min(l.SelectedRow+delta, len(l.Rows)-1))
}
