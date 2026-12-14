package diff

import (
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Keep sidebar labels on one row and make invisible formatting controls visible.
func singleLinePath(path string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return '�'
		}
		return r
	}, path)
}

// Reserve a title row unless only the selection fits.
func (m Model) fileRows() int { return max(1, m.height-4) }

func (m *Model) revealFile() {
	rows := m.fileRows()
	m.fileTop = max(m.fileTop, m.selected-rows+1)
	m.fileTop = max(0, min(m.fileTop, m.selected, len(m.fileLabels)-rows))
}

func (m *Model) navigateFiles(key string) {
	if len(m.fileLabels) == 0 {
		return
	}
	next := m.selected
	switch key {
	case "up", "k":
		next--
	case "down", "j":
		next++
	case "pgup", "b", "u":
		next -= m.fileRows()
	case "pgdown", "f", "d":
		next += m.fileRows()
	case "home", "g":
		next = 0
	case "end", "G":
		next = len(m.fileLabels) - 1
	default:
		return
	}
	next = max(0, min(next, len(m.fileLabels)-1))
	if next != m.selected {
		m.selected = next
		m.revealFile()
		m.viewport.SetContent(RenderFile(m.tree.Files[next]))
		m.viewport.SetYOffset(0)
	}
}

func (m Model) fileListView() string {
	width := m.width/3 - 2
	if width < 1 || m.height < 4 {
		return ""
	}
	active := lipgloss.NewStyle().Foreground(ColorActiveBorder).Bold(true)
	var lines []string
	if m.height > 4 {
		lines = append(lines, active.Render(ansi.Truncate("Changed Files", width, "…")))
	}
	end := min(len(m.fileLabels), m.fileTop+m.fileRows())
	for i := m.fileTop; i < end; i++ {
		prefix := "  "
		if i == m.selected {
			prefix = "› "
		}
		line := ansi.Truncate(prefix+m.fileLabels[i], width, "…")
		if i == m.selected {
			line = active.Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
