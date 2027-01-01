# About this fork

This is a fork of [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss)
with **border decorations** added: text or functions drawn into a border, such
as a title on the top edge, a status on the bottom edge or a marker on a row.
The feature is based on upstream PR
[#384](https://github.com/charmbracelet/lipgloss/pull/384), which upstream has
not merged.

- Module path: `github.com/rhystmorgan/lipgloss/v2`
- Based on upstream: **v2.1.2**

```go
import "github.com/rhystmorgan/lipgloss/v2"
```

Apart from the module path and the additions below, the API is the same as
upstream lipgloss v2. To move code from v1 to v2, see
[UPGRADE_GUIDE_V2.md](UPGRADE_GUIDE_V2.md).

## Border decorations

```go
reverse := lipgloss.NewStyle().Reverse(true)

box := lipgloss.NewStyle().
	Width(42).
	Height(12).
	Border(lipgloss.NormalBorder()).
	// A string.
	BorderDecoration(lipgloss.NewBorderDecoration(
		lipgloss.BorderTop, lipgloss.Center,
		reverse.Padding(0, 1).Render("BIG TITLE"),
	)).
	// func(width int, middle string) string: width is the room between the
	// corners, middle the border string.
	BorderDecoration(lipgloss.NewBorderDecoration(
		lipgloss.BorderBottom, lipgloss.Right,
		func(width int, middle string) string {
			return reverse.Render(fmt.Sprintf("[%d/%d]", index+1, count)) + middle
		},
	)).
	// func() string.
	BorderDecoration(lipgloss.NewBorderDecoration(
		lipgloss.BorderBottom, lipgloss.Left,
		reverse.SetString("Status: ok").String,
	)).
	// On the left and right, each grapheme takes one row.
	BorderDecoration(lipgloss.NewBorderDecoration(
		lipgloss.BorderLeft, lipgloss.Center,
		"VERTICAL",
	)).
	// func(row, height int, middle string) string: called for every row.
	BorderDecoration(lipgloss.NewBorderDecoration(
		lipgloss.BorderRight, lipgloss.Top,
		func(row, height int, middle string) string {
			if row == selected {
				return "▶"
			}
			return middle
		},
	))
```

Run the example with `cd examples && go run ./border/decorations`.

How it works:

- Each side holds one decoration per position: Left/Top, Center, Right/Bottom.
  Adding another at the same side and position replaces it.
- Decorations are written as given, so style them yourself. The border around
  them keeps its own colors, gradients included.
- Decorations that don't fit are truncated, and decorations on the same side
  stay at least one cell apart.
- Decorations only appear on sides where the border is drawn.
- `Inherit` copies decorations for sides the style doesn't decorate itself.
- To remove them: `UnsetBorderDecoration` (all sides), or
  `UnsetBorderTopDecoration`, `UnsetBorderRightDecoration`,
  `UnsetBorderBottomDecoration`, `UnsetBorderLeftDecoration`.

## Where the fork differs from upstream

| File | Change |
| --- | --- |
| `decorations.go`, `decorations_test.go` | The feature and its tests (fork only) |
| `borders.go` | Hooks in `applyBorder` for decorated edges |
| `style.go` | Four decoration keys and one `Style` field |
| `set.go` | Decoration cases in `set` and `setFrom` |
| `examples/border/decorations` | Example (fork only) |
| everything importing lipgloss | Module path, rewritten by `scripts/rename-module.sh` |

## Syncing with upstream

```sh
# Once:
git remote add upstream https://github.com/charmbracelet/lipgloss.git

# Each sync, for example to v2.2.0:
git fetch upstream --tags
git checkout -b sync/v2.2.0 master
git merge v2.2.0
```

1. **Resolve conflicts.** Files that only differ by module path (import lines,
   `go.mod`, `examples/go.mod`, `examples/go.sum`, README): take upstream's
   version (`git checkout --theirs <file>`); the next step renames them again.
   In `borders.go`, `style.go` and `set.go`, keep upstream's changes and put
   back the fork's hooks listed above.
2. **Rename again:** `./scripts/rename-module.sh`
3. **Check:**
   ```sh
   go build ./... && go vet ./... && go test ./...
   (cd examples && go build ./... && go run ./border/decorations)
   ```
4. Update "Based on upstream" at the top of this file, commit, and merge the
   branch into `master`.
