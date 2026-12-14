package diff

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestFileListNavigation(t *testing.T) {
	m := NewModel()
	send := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	press := func(code rune) { send(tea.KeyPressMsg{Code: code}) }
	resize := func(height int) { send(tea.WindowSizeMsg{Width: 90, Height: height}) }
	check := func(index, top int) {
		t.Helper()
		view := stripANSI(m.fileListView())
		if m.SelectedFileIndex() != index || m.fileTop != top ||
			!strings.Contains(view, fmt.Sprintf("› file%d (+1, -0)", index)) ||
			!strings.Contains(stripANSI(m.viewport.View()), fmt.Sprintf("file%d", index)) {
			t.Fatalf("want index %d, top %d, got %d, %d\n%s\n%s", index, top, m.selected, m.fileTop, view, m.viewport.View())
		}
	}

	resize(7) // Title and three files.
	press(tea.KeyEnd)
	if m.SelectedFileIndex() != -1 {
		t.Fatal("empty list gained a selection")
	}
	d := &Diff{}
	for i := range 8 {
		d.Files = append(d.Files, File{
			NewPath: fmt.Sprintf("file%d", i),
			Hunks:   []Hunk{{Lines: []Line{{Kind: Addition, Text: fmt.Sprintf("line%d", i)}}}},
		})
	}
	m.LoadTree(d)
	press(tea.KeyUp)
	check(0, 0)
	press('j')
	press(tea.KeyPgDown)
	check(4, 2)
	press(tea.KeyPgUp)
	check(1, 1)
	press('k')
	check(0, 0)
	press(tea.KeyEnd)
	press(tea.KeyDown)
	check(7, 5)
	resize(4)
	check(7, 7)
	resize(15)
	check(7, 0)
	press(tea.KeyTab)
	press(tea.KeyHome)
	check(7, 0)
	press(tea.KeyTab)
	press(tea.KeyHome)
	check(0, 0)
	resize(7)
	press('G')
	check(7, 5)
	m.LoadTree(d)
	check(0, 0)
}

func TestFileListClipsPathsToOneRow(t *testing.T) {
	m := NewModel()
	m.LoadTree(&Diff{Files: []File{{NewPath: "a\n\t界界界界界界界"}, {NewPath: "next"}}})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 42, Height: 6})
	view := next.(Model).fileListView()
	if lipgloss.Width(view) > 12 || lipgloss.Height(view) != 3 || !strings.Contains(view, "next") {
		t.Fatalf("unexpected file list %q", view)
	}
}
