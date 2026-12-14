package diff

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Digits resize the terminal, '-' clears the tree, '+' reloads it, and
// tab changes focus. Other bytes exercise the file list's navigation keys.
func FuzzFileListNavigation(f *testing.F) {
	f.Add(uint8(8), "7jfbgG49k-kk+G")
	f.Add(uint8(0), "0jG+4d")
	f.Add(uint8(24), "9dd4u\tGgj\tj0G5")
	f.Fuzz(func(t *testing.T, count uint8, events string) {
		if len(events) > 64 {
			return
		}
		tree := &Diff{Files: make([]File, count)}
		for i := range tree.Files {
			tree.Files[i].NewPath = fmt.Sprintf("file-%d", i)
		}
		m := NewModel()
		m.LoadTree(tree)
		for i := range len(events) {
			key := events[i]
			before := m.SelectedFileIndex()
			switch {
			case key == '-':
				m.LoadTree(nil)
			case key == '+':
				m.LoadTree(tree)
			default:
				var msg tea.Msg = tea.KeyPressMsg{Code: rune(key)}
				resize := key >= '0' && key <= '9'
				if resize {
					msg = tea.WindowSizeMsg{Width: 90, Height: int(key - '0')}
				}
				next, _ := m.Update(msg)
				preserve := resize || m.FocusedPane() == FocusDiff || key == '\t'
				m = next.(Model)
				if preserve && m.SelectedFileIndex() != before {
					t.Fatalf("selection changed outside file navigation at step %d", i)
				}
			}
			n, selected := len(m.tree.Files), m.SelectedFileIndex()
			if n == 0 {
				if selected != -1 || m.fileTop != 0 || len(m.fileLabels) != 0 {
					t.Fatal("stale state after clearing the list")
				}
				continue
			}
			if key == '+' && (selected != 0 || m.fileTop != 0) {
				t.Fatal("reload did not reset the list")
			}
			if selected < 0 || selected >= n || m.fileTop < 0 || m.fileTop > selected || selected >= m.fileTop+m.fileRows() {
				t.Fatalf("step %d: selection %d outside visible files (top %d, rows %d, files %d)", i, selected, m.fileTop, m.fileRows(), n)
			}
			if m.height >= 4 && !strings.Contains(ansi.Strip(m.fileListView()), "› "+tree.Files[selected].Path()+" ") {
				t.Fatalf("step %d: selected file missing from sidebar", i)
			}
		}
	})
}

// Paths may contain arbitrary bytes. Each label must stay on one terminal row.
func FuzzFileListPath(f *testing.F) {
	f.Add("src/main.go", uint8(32))
	f.Add("evil\u202Etxt.exe", uint8(32))
	f.Add("\u202A\u202B\u202C\u202D\u2066\u2067\u2068\u2069", uint8(24))
	f.Add("line\u2028paragraph\u2029end", uint8(32))
	f.Add("zero\u200B\u200C\u200Dwidth", uint8(20))
	f.Add("a\n\r\t\x1b[31m\xff", uint8(24))
	f.Add("界e\u0301👩‍💻", uint8(6))
	f.Add("", uint8(1))
	f.Fuzz(func(t *testing.T, path string, cells uint8) {
		if len(path) > 4096 {
			return
		}
		m := NewModel()
		m.LoadTree(&Diff{Files: []File{{NewPath: path}}})
		for _, r := range m.fileLabels[0] {
			if unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
				t.Fatalf("unexpected %U in label %q", r, m.fileLabels[0])
			}
		}
		width := int(cells)
		m.width, m.height = (width+2)*3, 4
		view := m.fileListView()
		plain := ansi.Strip(view)
		if !utf8.ValidString(plain) || strings.IndexFunc(plain, unicode.IsControl) >= 0 || lipgloss.Width(view) > width {
			t.Fatalf("invalid row for %d cells: %q", width, view)
		}
	})
}
