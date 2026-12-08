package widgets

import (
	ui "github.com/Owloops/termui/v3"
)

// SearchBox shows the current search text inside a Frame.
type SearchBox struct {
	ui.Block
	Frame     Frame
	Text      string
	TextStyle ui.Style
}

func NewSearchBox() *SearchBox {
	return &SearchBox{Block: *ui.NewBlock()}
}

func (sb *SearchBox) Draw(buf *ui.Buffer) {
	rect := sb.GetRect()
	sb.Frame.Draw(buf, rect)
	inner := sb.Frame.Inner(rect)
	if inner.Empty() {
		return
	}

	DrawText(buf, sb.Text, sb.TextStyle, inner.Min.X, inner.Min.Y, inner.Max.X)
}
