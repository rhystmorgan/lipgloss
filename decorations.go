package lipgloss

// Border decorations: text or functions rendered into a style's border, such
// as a title on the top edge or a status on the bottom edge.
//
// This feature is specific to this fork (based on charmbracelet/lipgloss PR
// #384). It is kept in its own file so merges from upstream stay small.

import (
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// BorderSide represents a side of a border.
type BorderSide int

// BorderSide instances.
const (
	BorderTop BorderSide = iota
	BorderRight
	BorderBottom
	BorderLeft
)

// BorderHorizontalFunc is a decoration function for the top or bottom border.
//
// It receives the width available for decorations (the length of the edge
// between its corners) and the border's middle string, and returns the
// decoration text.
//
// Example:
//
//	lipgloss.NewBorderDecoration(
//	    lipgloss.BorderBottom,
//	    lipgloss.Right,
//	    func(width int, middle string) string {
//	        return fmt.Sprintf("[%d/%d]", index+1, count) + middle
//	    },
//	)
type BorderHorizontalFunc interface {
	func(width int, middle string) string
}

// BorderVerticalFunc is a decoration function for the left or right border.
//
// It is called once per row with the row index, the height of the border and
// the string currently rendered on that row, and returns the string to render
// there instead. Output is truncated or padded to the width of the border.
//
// Example:
//
//	lipgloss.NewBorderDecoration(
//	    lipgloss.BorderRight,
//	    lipgloss.Top,
//	    func(row, height int, middle string) string {
//	        if row == selected {
//	            return "◀"
//	        }
//	        return middle
//	    },
//	)
type BorderVerticalFunc interface {
	func(row, height int, middle string) string
}

// BorderDecorator is the constraint for the values that can decorate a border.
type BorderDecorator interface {
	string | func() string | BorderHorizontalFunc | BorderVerticalFunc
}

// BorderDecoration is a decoration for one position on one side of a border.
// Create one with [NewBorderDecoration] and apply it with
// [Style.BorderDecoration].
type BorderDecoration struct {
	side  BorderSide
	align Position
	st    any
}

// NewBorderDecoration creates a decoration for a side of a border.
//
// align places the decoration along the side: Left, Center or Right for the
// top and bottom; Top, Center or Bottom for the left and right. Each side
// holds one decoration per position.
//
// The decoration can be any of:
//   - string
//   - func() string
//   - func(width int, middle string) string, see [BorderHorizontalFunc]
//   - func(row, height int, middle string) string, see [BorderVerticalFunc]
//     (left and right sides only)
//
// Decorations are rendered as given: style them yourself, for example with
// Style.Render. Decorations that do not fit are truncated, and decorations on
// the same side are kept at least one cell apart.
//
// On the left and right sides each grapheme of the text takes one row.
//
// Example:
//
//	reverse := lipgloss.NewStyle().Reverse(true)
//
//	s := lipgloss.NewStyle().
//	    Border(lipgloss.NormalBorder()).
//	    BorderDecoration(lipgloss.NewBorderDecoration(
//	        lipgloss.BorderTop,
//	        lipgloss.Center,
//	        reverse.Padding(0, 1).Render("BIG TITLE"),
//	    )).
//	    BorderDecoration(lipgloss.NewBorderDecoration(
//	        lipgloss.BorderBottom,
//	        lipgloss.Left,
//	        reverse.SetString("Status: ok").String,
//	    ))
func NewBorderDecoration[S BorderDecorator](side BorderSide, align Position, st S) BorderDecoration {
	return BorderDecoration{
		side:  side,
		align: align,
		st:    st,
	}
}

// BorderDecoration adds a decoration, such as a title or a status, to the
// border. A decoration replaces any earlier one at the same side and
// position. Decorations are only drawn on sides where the border is drawn.
//
// Example:
//
//	lipgloss.NewStyle().
//	    Border(lipgloss.NormalBorder()).
//	    BorderDecoration(lipgloss.NewBorderDecoration(
//	        lipgloss.BorderTop,
//	        lipgloss.Center,
//	        "Title",
//	    ))
func (s Style) BorderDecoration(bd BorderDecoration) Style {
	key, ok := borderDecorationKey(bd.side)
	if !ok || bd.st == nil {
		return s
	}
	s.set(key, bd)
	return s
}

// UnsetBorderDecoration removes the border decorations from all sides.
func (s Style) UnsetBorderDecoration() Style {
	for side := BorderTop; side <= BorderLeft; side++ {
		s.unsetBorderDecorations(side)
	}
	return s
}

// UnsetBorderTopDecoration removes the decorations from the top border.
func (s Style) UnsetBorderTopDecoration() Style {
	s.unsetBorderDecorations(BorderTop)
	return s
}

// UnsetBorderRightDecoration removes the decorations from the right border.
func (s Style) UnsetBorderRightDecoration() Style {
	s.unsetBorderDecorations(BorderRight)
	return s
}

// UnsetBorderBottomDecoration removes the decorations from the bottom border.
func (s Style) UnsetBorderBottomDecoration() Style {
	s.unsetBorderDecorations(BorderBottom)
	return s
}

// UnsetBorderLeftDecoration removes the decorations from the left border.
func (s Style) UnsetBorderLeftDecoration() Style {
	s.unsetBorderDecorations(BorderLeft)
	return s
}

// decorationSlots holds the decorations of one side, by position:
// start (left/top), center, end (right/bottom).
type decorationSlots [3]any

// borderDecorations holds the decorations of every side, indexed by
// BorderSide. Styles share it by pointer and replace it on write, so copies
// of a style never affect each other.
type borderDecorations [4]decorationSlots

func borderDecorationKey(side BorderSide) (propKey, bool) {
	switch side {
	case BorderTop:
		return borderTopDecorationKey, true
	case BorderRight:
		return borderRightDecorationKey, true
	case BorderBottom:
		return borderBottomDecorationKey, true
	case BorderLeft:
		return borderLeftDecorationKey, true
	}
	return 0, false
}

func borderDecorationSide(key propKey) BorderSide {
	switch key { //nolint:exhaustive
	case borderRightDecorationKey:
		return BorderRight
	case borderBottomDecorationKey:
		return BorderBottom
	case borderLeftDecorationKey:
		return BorderLeft
	}
	return BorderTop
}

func decorationSlot(p Position) int {
	switch {
	case p < Center:
		return 0
	case p > Center:
		return 2
	}
	return 1
}

func (s *Style) cloneBorderDecorations() *borderDecorations {
	var d borderDecorations
	if s.borderDecorations != nil {
		d = *s.borderDecorations
	}
	return &d
}

// addBorderDecoration stores a decoration. Called from set.
func (s *Style) addBorderDecoration(bd BorderDecoration) {
	d := s.cloneBorderDecorations()
	d[bd.side][decorationSlot(bd.align)] = bd.st
	s.borderDecorations = d
}

// inheritBorderDecorations copies one side's decorations from i. Called from
// setFrom.
func (s *Style) inheritBorderDecorations(key propKey, i Style) {
	side := borderDecorationSide(key)
	d := s.cloneBorderDecorations()
	if i.borderDecorations != nil {
		d[side] = i.borderDecorations[side]
	}
	s.borderDecorations = d
	s.props = s.props.set(key)
}

func (s *Style) unsetBorderDecorations(side BorderSide) {
	key, ok := borderDecorationKey(side)
	if !ok {
		return
	}
	s.unset(key)
	if s.borderDecorations != nil {
		d := s.cloneBorderDecorations()
		d[side] = decorationSlots{}
		s.borderDecorations = d
	}
}

// getBorderDecorations returns the decorations of a side, and whether there
// are any.
func (s Style) getBorderDecorations(side BorderSide) (decorationSlots, bool) {
	key, ok := borderDecorationKey(side)
	if !ok || !s.isSet(key) || s.borderDecorations == nil {
		return decorationSlots{}, false
	}
	slots := s.borderDecorations[side]
	for _, v := range slots {
		if v != nil {
			return slots, true
		}
	}
	return decorationSlots{}, false
}

// fitDecorations shrinks the widths of the start, center and end decorations
// so they fit in length cells with at least one cell between neighbours. The
// center decoration stays centered. When two decorations collide, the wider
// one gives way.
func fitDecorations(w [3]int, length int) [3]int {
	if length <= 0 {
		return [3]int{}
	}
	for i := range w {
		w[i] = min(max(w[i], 0), length)
	}

	shrink := func(a, b int) {
		if w[a] > w[b] {
			w[a]--
		} else {
			w[b]--
		}
	}

	// Every step shrinks one positive width, so this terminates.
	for {
		l, c, r := w[0], w[1], w[2]
		if c > 0 {
			cs := (length - c) / 2
			if l > 0 && l+1 > cs {
				shrink(0, 1)
				continue
			}
			if r > 0 && cs+c+1 > length-r {
				shrink(2, 1)
				continue
			}
		} else if l > 0 && r > 0 && l+1+r > length {
			shrink(0, 2)
			continue
		}
		return w
	}
}

// resolveHorizontalDecorations turns the decorations of a top or bottom side
// into strings.
func resolveHorizontalDecorations(slots decorationSlots, width int, middle string) [3]string {
	var texts [3]string
	for i, v := range slots {
		switch v := v.(type) {
		case string:
			texts[i] = v
		case func() string:
			texts[i] = v()
		case func(int, string) string:
			texts[i] = v(width, middle)
		}
	}
	return texts
}

// horizontalEdgeCell is one column of an undecorated horizontal edge. A wide
// rune occupies its first column; the columns it covers after that have
// width 0.
type horizontalEdgeCell struct {
	str   string
	width int
}

func horizontalEdgeCells(middle string, length int) []horizontalEdgeCell {
	cells := make([]horizontalEdgeCell, length)
	runes := []rune(middle)
	for col, j := 0, 0; col < length; j = (j + 1) % len(runes) {
		r := string(runes[j])
		w := max(ansi.StringWidth(r), 1)
		cells[col] = horizontalEdgeCell{str: r, width: w}
		col += w
	}
	return cells
}

// renderDecoratedHorizontalEdge renders a top or bottom edge with its
// decorations. width is the full width of the edge, corners included. The
// border parts are styled with fg and bg, or with gradient when it is set;
// the decorations are written as given.
func (s Style) renderDecoratedHorizontalEdge(
	left, middle, right string,
	width int,
	slots decorationSlots,
	fg, bg color.Color,
	gradient []color.Color,
) string {
	if middle == "" {
		middle = " "
	}

	length := max(0, width-ansi.StringWidth(left)-ansi.StringWidth(right))
	texts := resolveHorizontalDecorations(slots, length, middle)

	var ws [3]int
	for i, t := range texts {
		ws[i] = ansi.StringWidth(t)
	}
	fit := fitDecorations(ws, length)
	for i := range texts {
		if fit[i] < ws[i] {
			texts[i] = ansi.Truncate(texts[i], fit[i], "")
			// Wide graphemes can leave a truncated decoration narrower.
			ws[i] = ansi.StringWidth(texts[i])
		}
	}
	starts := [3]int{0, (length - ws[1]) / 2, length - ws[2]}

	// gradient index of column 0 of the edge, after the left corner.
	offset := 0
	if left != "" {
		offset = 1
	}
	gradientAt := func(i int) color.Color {
		return gradient[min(i, len(gradient)-1)]
	}

	var out strings.Builder
	styleCorner := func(corner string, gi int) {
		if corner == "" {
			return
		}
		if len(gradient) > 0 {
			out.WriteString(s.styleBorder(corner, gradientAt(gi), bg))
		} else {
			out.WriteString(s.styleBorder(corner, fg, bg))
		}
	}

	cells := horizontalEdgeCells(middle, length)
	writeRun := func(from, to int) {
		if from >= to {
			return
		}
		var run strings.Builder
		for col := from; col < to; {
			c := cells[col]
			var str string
			var w int
			switch {
			case c.width == 0 || col+c.width > to:
				// Part of a wide rune cut off by a decoration or the edge.
				str, w = " ", 1
			default:
				str, w = c.str, c.width
			}
			if len(gradient) > 0 {
				run.WriteString(s.styleBorder(str, gradientAt(offset+col), bg))
			} else {
				run.WriteString(str)
			}
			col += w
		}
		if len(gradient) > 0 {
			out.WriteString(run.String())
		} else {
			out.WriteString(s.styleBorder(run.String(), fg, bg))
		}
	}

	styleCorner(left, 0)
	col := 0
	for i, t := range texts {
		if ws[i] == 0 {
			continue
		}
		writeRun(col, starts[i])
		out.WriteString(t)
		col = starts[i] + ws[i]
	}
	writeRun(col, length)
	styleCorner(right, offset+length)

	return out.String()
}

// verticalDecoration is a left or right edge with its decorations applied.
type verticalDecoration struct {
	cells     []string
	decorated []bool
}

// has reports whether row i shows a decoration instead of the border.
func (v *verticalDecoration) has(i int) bool {
	return v != nil && i < len(v.decorated) && v.decorated[i]
}

// decorateVerticalEdge applies the decorations of a left or right side.
// border is the side's border string, height the number of rows and
// sideWidth the width of the side in cells.
func decorateVerticalEdge(slots decorationSlots, border string, height, sideWidth int) *verticalDecoration {
	runes := []rune(border)
	v := &verticalDecoration{
		cells:     make([]string, height),
		decorated: make([]bool, height),
	}
	for i := range v.cells {
		v.cells[i] = string(runes[i%len(runes)])
	}

	var parts [3][]string
	var transforms []func(int, int, string) string
	for i, d := range slots {
		var text string
		switch d := d.(type) {
		case string:
			text = d
		case func() string:
			text = d()
		case func(int, string) string:
			text = d(height, border)
		case func(int, int, string) string:
			transforms = append(transforms, d)
		}
		parts[i] = splitStyledString(text)
	}

	fit := fitDecorations([3]int{len(parts[0]), len(parts[1]), len(parts[2])}, height)
	starts := [3]int{0, (height - fit[1]) / 2, height - fit[2]}
	for i := range parts {
		for j, p := range parts[i][:fit[i]] {
			v.cells[starts[i]+j] = fitCell(p, sideWidth)
			v.decorated[starts[i]+j] = true
		}
	}

	for _, t := range transforms {
		for i := range v.cells {
			if nv := t(i, height, v.cells[i]); nv != v.cells[i] {
				v.cells[i] = fitCell(nv, sideWidth)
				v.decorated[i] = true
			}
		}
	}

	return v
}

// fitCell truncates or pads s to exactly width cells.
func fitCell(s string, width int) string {
	s = ansi.Truncate(s, width, "")
	if w := ansi.StringWidth(s); w < width {
		s += strings.Repeat(" ", width-w)
	}
	return s
}

// splitStyledString splits s into graphemes, each wrapped in the escape
// sequences active at that point so it can be rendered on its own.
func splitStyledString(s string) []string {
	if s == "" {
		return nil
	}

	var (
		result []string
		active strings.Builder
		state  byte
	)
	for len(s) > 0 {
		seq, width, n, newState := ansi.DecodeSequence(s, state, nil)
		state = newState
		s = s[n:]

		switch {
		case width > 0:
			if active.Len() == 0 {
				result = append(result, seq)
			} else {
				result = append(result, active.String()+seq+ansi.ResetStyle)
			}
		case isResetStyle(seq):
			active.Reset()
		case ansi.HasEscPrefix(seq) || ansi.HasCsiPrefix(seq):
			active.WriteString(seq)
		}
	}
	return result
}

func isResetStyle(seq string) bool {
	return seq == "\x1b[m" || seq == "\x1b[0m"
}
