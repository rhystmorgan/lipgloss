package lipgloss

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func checkRender(t *testing.T, name string, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: expected:\n\n%s\n%q\n\nActual output:\n\n%s\n%q\n",
			name, want, want, got, got)
	}
}

// Ported from the fork's v1 TestBorderFunc. v2 counts the border in Width,
// so each width is 2 larger than in v1 for the same output.
func TestBorderDecorationLayout(t *testing.T) {
	tt := []struct {
		name     string
		style    Style
		expected string
	}{
		{
			name: "truncate all strings",
			style: NewStyle().
				Width(18).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Left, "LeftLeftLeftLeft")).
				BorderDecoration(NewBorderDecoration(BorderTop, Center, "CenterCenterCenter")).
				BorderDecoration(NewBorderDecoration(BorderTop, Right, "RightRightRightRight")),
			expected: `┌LeftL─Cent─Right┐
│                │
└────────────────┘`,
		},
		{
			name: "top left title string",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Left, "TITLE")),
			expected: `┌TITLE─────┐
│          │
└──────────┘`,
		},
		{
			name: "top left title stringer",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Left, NewStyle().SetString("TITLE").String)),
			expected: `┌TITLE─────┐
│          │
└──────────┘`,
		},
		{
			name: "top left very long title stringer",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Left, NewStyle().SetString("TitleTitleTitle").String)),
			expected: `┌TitleTitle┐
│          │
└──────────┘`,
		},
		{
			name: "top left title func",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Left,
					func(int, string) string { return "TITLE" })),
			expected: `┌TITLE─────┐
│          │
└──────────┘`,
		},
		{
			name: "top center title",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Center,
					func(int, string) string { return "TITLE" })),
			expected: `┌──TITLE───┐
│          │
└──────────┘`,
		},
		{
			name: "top center title odd width",
			style: NewStyle().
				Width(13).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Center,
					func(int, string) string { return "TITLE" })),
			expected: `┌───TITLE───┐
│           │
└───────────┘`,
		},
		{
			name: "top right title",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Right,
					func(int, string) string { return "TITLE" })),
			expected: `┌─────TITLE┐
│          │
└──────────┘`,
		},
		{
			name: "bottom left status",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderBottom, Left,
					func(int, string) string { return "STATUS" })),
			expected: `┌──────────┐
│          │
└STATUS────┘`,
		},
		{
			name: "bottom center status",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderBottom, Center,
					func(int, string) string { return "STATUS" })),
			expected: `┌──────────┐
│          │
└──STATUS──┘`,
		},
		{
			name: "bottom center status odd width",
			style: NewStyle().
				Width(13).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderBottom, Center,
					func(int, string) string { return "STATUS" })),
			expected: `┌───────────┐
│           │
└──STATUS───┘`,
		},
		{
			name: "bottom right status",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderBottom, Right,
					func(int, string) string { return "STATUS" })),
			expected: `┌──────────┐
│          │
└────STATUS┘`,
		},
		{
			name: "bottom right padded status",
			style: NewStyle().
				Width(14).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderBottom, Right,
					func(_ int, middle string) string { return "│STATUS│" + middle })),
			expected: `┌────────────┐
│            │
└───│STATUS│─┘`,
		},
		{
			name: "func receives the width between the corners",
			style: NewStyle().
				Width(12).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Left,
					func(width int, middle string) string { return strings.Repeat("=", width/2) + middle })),
			expected: `┌=====─────┐
│          │
└──────────┘`,
		},
		{
			name: "content sizes the box",
			style: NewStyle().
				Border(RoundedBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Center, "Hi")),
			expected: `╭─Hi──╮
│hello│
╰─────╯`,
		},
		{
			name: "wide title is truncated on a grapheme boundary",
			style: NewStyle().
				Width(11).
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderTop, Left, "漢字漢字漢字")),
			expected: `┌漢字漢字─┐
│         │
└─────────┘`,
		},
		{
			name: "hidden side is not decorated",
			style: NewStyle().
				Width(12).
				Border(NormalBorder(), false, true, true, true).
				BorderDecoration(NewBorderDecoration(BorderTop, Left, "TITLE")),
			expected: `│          │
└──────────┘`,
		},
	}

	for _, tc := range tt {
		text := ""
		if tc.name == "content sizes the box" {
			text = "hello"
		}
		checkRender(t, tc.name, tc.style.Render(text), tc.expected)
	}
}

func TestBorderDecorationVertical(t *testing.T) {
	tt := []struct {
		name     string
		style    Style
		expected string
	}{
		{
			name: "left center text and right row marker",
			style: NewStyle().
				Border(RoundedBorder()).
				BorderDecoration(NewBorderDecoration(BorderLeft, Center, "ABC")).
				BorderDecoration(NewBorderDecoration(BorderRight, Top,
					func(row, _ int, middle string) string {
						if row == 3 {
							return "◀"
						}
						return middle
					})),
			expected: `╭─────╮
│one  │
Atwo  │
Bthree│
Cfour ◀
│five │
╰─────╯`,
		},
		{
			name: "top and bottom positions, truncated",
			style: NewStyle().
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderLeft, Top, "TTTTTT")).
				BorderDecoration(NewBorderDecoration(BorderLeft, Bottom, "bb")),
			expected: `┌─────┐
Tone  │
Ttwo  │
│three│
bfour │
bfive │
└─────┘`,
		},
		{
			name: "multi-byte and wide graphemes",
			style: NewStyle().
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderRight, Top, "é漢")),
			// The wide grapheme does not fit the 1-cell side: it becomes a blank.
			expected: "┌─────┐\n│one  é\n│two   \n│three│\n│four │\n│five │\n└─────┘",
		},
		{
			name: "func receives the height",
			style: NewStyle().
				Border(NormalBorder()).
				BorderDecoration(NewBorderDecoration(BorderLeft, Bottom,
					func(height int, _ string) string { return strings.Repeat("x", height-3) })),
			expected: `┌─────┐
│one  │
│two  │
│three│
xfour │
xfive │
└─────┘`,
		},
	}

	for _, tc := range tt {
		checkRender(t, tc.name, tc.style.Render("one\ntwo\nthree\nfour\nfive"), tc.expected)
	}
}

func TestBorderDecorationStyled(t *testing.T) {
	red := Color("1")
	s := NewStyle().
		Width(10).
		Border(NormalBorder()).
		BorderTop(true).BorderRight(false).BorderBottom(false).BorderLeft(false).
		BorderForeground(red).
		BorderDecoration(NewBorderDecoration(BorderTop, Center, NewStyle().Reverse(true).Render("T")))

	// Border parts are styled; the decoration is written as given, and the
	// line is not styled a second time.
	want := "\x1b[31m────\x1b[m" + "\x1b[7mT\x1b[m" + "\x1b[31m─────\x1b[m"
	got := strings.SplitN(s.Render("x"), "\n", 2)[0]
	checkRender(t, "styled top", got, want)

	plain := s.BorderDecoration(NewBorderDecoration(BorderTop, Center, "T"))
	want = "\x1b[31m────\x1b[m" + "T" + "\x1b[31m─────\x1b[m"
	got = strings.SplitN(plain.Render("x"), "\n", 2)[0]
	checkRender(t, "plain top", got, want)
}

func TestBorderDecorationBlend(t *testing.T) {
	base := NewStyle().
		Width(12).
		Border(NormalBorder()).
		BorderForegroundBlend(Color("#ff0000"), Color("#0000ff"))
	decorated := base.
		BorderDecoration(NewBorderDecoration(BorderTop, Center, "AB")).
		BorderDecoration(NewBorderDecoration(BorderLeft, Top, "L"))

	plainOut := base.Render("x\ny")
	decoOut := decorated.Render("x\ny")

	checkRender(t, "blend layout", ansi.Strip(decoOut), `┌────AB────┐
Lx         │
│y         │
└──────────┘`)

	// Away from the decorations the border keeps the same gradient colors.
	plainLines := strings.Split(plainOut, "\n")
	decoLines := strings.Split(decoOut, "\n")
	for i := 2; i < len(plainLines); i++ {
		if plainLines[i] != decoLines[i] {
			t.Errorf("row %d changed:\nplain %q\ndeco  %q", i, plainLines[i], decoLines[i])
		}
	}
	// Row 1: only the left cell is replaced by the decoration.
	afterLeft := plainLines[1][strings.Index(plainLines[1], ansi.ResetStyle)+len(ansi.ResetStyle):]
	checkRender(t, "decorated row", decoLines[1], "L"+afterLeft)
	// Top: the corners keep their gradient colors.
	for _, corner := range []string{"┌", "┐"} {
		if a, b := sgrBefore(plainLines[0], corner), sgrBefore(decoLines[0], corner); a != b {
			t.Errorf("corner %s: color %q, want %q", corner, b, a)
		}
	}
}

// sgrBefore returns the escape sequence written just before glyph in s.
func sgrBefore(s, glyph string) string {
	i := strings.Index(s, glyph)
	if i < 0 {
		return ""
	}
	j := strings.LastIndex(s[:i], "\x1b[")
	if j < 0 {
		return ""
	}
	return s[j:i]
}

func TestBorderDecorationCopiesAreIndependent(t *testing.T) {
	base := NewStyle().Width(12).Border(NormalBorder()).
		BorderDecoration(NewBorderDecoration(BorderTop, Left, "A"))
	before := base.Render("")

	derived := base.BorderDecoration(NewBorderDecoration(BorderTop, Right, "B"))

	checkRender(t, "base unchanged", base.Render(""), before)
	checkRender(t, "derived", derived.Render(""), `┌A────────B┐
│          │
└──────────┘`)
}

func TestUnsetBorderDecoration(t *testing.T) {
	all := NewStyle().Border(NormalBorder()).
		BorderDecoration(NewBorderDecoration(BorderTop, Left, "T")).
		BorderDecoration(NewBorderDecoration(BorderRight, Top, "R")).
		BorderDecoration(NewBorderDecoration(BorderBottom, Left, "B")).
		BorderDecoration(NewBorderDecoration(BorderLeft, Top, "L"))
	plain := NewStyle().Border(NormalBorder())

	tt := []struct {
		name     string
		style    Style
		expected string
	}{
		{"decorated", all, "┌T──┐\nLab R\n└B──┘"},
		{"top", all.UnsetBorderTopDecoration(), "┌───┐\nLab R\n└B──┘"},
		{"right", all.UnsetBorderRightDecoration(), "┌T──┐\nLab │\n└B──┘"},
		{"bottom", all.UnsetBorderBottomDecoration(), "┌T──┐\nLab R\n└───┘"},
		{"left", all.UnsetBorderLeftDecoration(), "┌T──┐\n│ab R\n└B──┘"},
		{"all", all.UnsetBorderDecoration(), plain.Render("ab ")},
		{
			"set again after unset",
			all.UnsetBorderTopDecoration().BorderDecoration(NewBorderDecoration(BorderTop, Right, "X")),
			"┌──X┐\nLab R\n└B──┘",
		},
	}
	for _, tc := range tt {
		checkRender(t, tc.name, tc.style.Render("ab "), tc.expected)
	}

	checkRender(t, "unset leaves the original", all.Render("ab "), "┌T──┐\nLab R\n└B──┘")
}

func TestInheritBorderDecoration(t *testing.T) {
	parent := NewStyle().Border(NormalBorder()).
		BorderDecoration(NewBorderDecoration(BorderTop, Left, "L")).
		BorderDecoration(NewBorderDecoration(BorderTop, Right, "R")).
		BorderDecoration(NewBorderDecoration(BorderBottom, Center, "C"))

	child := NewStyle().Width(9).Inherit(parent)
	checkRender(t, "inherits every slot", child.Render(""), `┌L─────R┐
│       │
└───C───┘`)

	// A side the child already decorates is kept as is.
	own := NewStyle().Width(9).
		BorderDecoration(NewBorderDecoration(BorderTop, Center, "X")).
		Inherit(parent)
	checkRender(t, "child side wins", own.Render(""), `┌───X───┐
│       │
└───C───┘`)
}

func TestFitDecorations(t *testing.T) {
	tt := []struct {
		name     string
		widths   [3]int
		length   int
		expected [3]int
	}{
		{"lll-cc-rrr", [3]int{10, 10, 10}, 10, [3]int{3, 2, 3}},
		{"lll-ccc-rrrr", [3]int{10, 10, 10}, 12, [3]int{3, 3, 4}},
		{"lllll-rrrr", [3]int{10, 0, 10}, 10, [3]int{5, 0, 4}},
		{"lllllll-rr", [3]int{10, 0, 2}, 10, [3]int{7, 0, 2}},
		{"ll-rrrrrrr", [3]int{2, 0, 20}, 10, [3]int{2, 0, 7}},
		{"lll-cc----", [3]int{10, 10, 0}, 10, [3]int{3, 2, 0}},
		{"---ccc-rrr", [3]int{0, 10, 10}, 10, [3]int{0, 3, 3}},
		{"fits", [3]int{2, 2, 2}, 10, [3]int{2, 2, 2}},
		{"zero length", [3]int{3, 3, 3}, 0, [3]int{0, 0, 0}},
		{"negative length", [3]int{3, 3, 3}, -1, [3]int{0, 0, 0}},
		{"length one", [3]int{3, 3, 3}, 1, [3]int{1, 0, 0}},
		{"center only", [3]int{0, 20, 0}, 7, [3]int{0, 7, 0}},
	}
	for _, tc := range tt {
		if got := fitDecorations(tc.widths, tc.length); got != tc.expected {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.expected, got)
		}
	}
}

// TestFitDecorationsInvariants checks every small combination: the results
// fit, keep a gap between neighbours and the function always returns.
func TestFitDecorationsInvariants(t *testing.T) {
	for length := 0; length <= 12; length++ {
		for l := 0; l <= 14; l++ {
			for c := 0; c <= 14; c++ {
				for r := 0; r <= 14; r++ {
					w := fitDecorations([3]int{l, c, r}, length)
					if w[0] > l || w[1] > c || w[2] > r || w[0] < 0 || w[1] < 0 || w[2] < 0 {
						t.Fatalf("%v in %d: got %v", [3]int{l, c, r}, length, w)
					}
					type span struct{ from, to int }
					var spans []span
					if w[0] > 0 {
						spans = append(spans, span{0, w[0]})
					}
					if w[1] > 0 {
						cs := (length - w[1]) / 2
						spans = append(spans, span{cs, cs + w[1]})
					}
					if w[2] > 0 {
						spans = append(spans, span{length - w[2], length})
					}
					for i, s := range spans {
						if s.from < 0 || s.to > length {
							t.Fatalf("%v in %d: %v out of bounds", [3]int{l, c, r}, length, w)
						}
						if i > 0 && s.from <= spans[i-1].to {
							t.Fatalf("%v in %d: %v overlap or touch", [3]int{l, c, r}, length, w)
						}
					}
				}
			}
		}
	}
}

func TestSplitStyledString(t *testing.T) {
	tt := []struct {
		input    string
		expected []string
	}{
		{"", nil},
		{"abc", []string{"a", "b", "c"}},
		{"VERTICAL", []string{"V", "E", "R", "T", "I", "C", "A", "L"}},
		{"\x1b[41mabc\x1b[0m", []string{"\x1b[41ma\x1b[m", "\x1b[41mb\x1b[m", "\x1b[41mc\x1b[m"}},
		{"a\x1b[1mb\x1b[mc", []string{"a", "\x1b[1mb\x1b[m", "c"}},
		{"\x1b[1m\x1b[31mab", []string{"\x1b[1m\x1b[31ma\x1b[m", "\x1b[1m\x1b[31mb\x1b[m"}},
		{"é漢👍🏽", []string{"é", "漢", "👍🏽"}},
	}
	for _, tc := range tt {
		got := splitStyledString(tc.input)
		if len(got) != len(tc.expected) {
			t.Errorf("%q: expected %q, got %q", tc.input, tc.expected, got)
			continue
		}
		for i := range got {
			if got[i] != tc.expected[i] {
				t.Errorf("%q item %d: expected %q, got %q", tc.input, i, tc.expected[i], got[i])
			}
		}
	}
}
