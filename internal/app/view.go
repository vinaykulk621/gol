package app

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *Model) View() string {
	if m.height <= 0 || m.width/2 <= 0 || m.grid == nil {
		return ""
	}

	var b strings.Builder
	for x := 0; x < m.height; x++ {
		for y := 0; y < m.width/2; y++ {
			if m.grid[x][y] == true {
				box := lipgloss.
					NewStyle().
					Background(lipgloss.Color("#EE82EE")).
					Render("  ")
				b.WriteString(box)
			} else {
				b.WriteString("  ")
			}
		}

		b.WriteString("\n")
	}
	return b.String()
}
