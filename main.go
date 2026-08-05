package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vinaykulk621/gol/internal/logger"
)

type model struct {
	grid   [][]bool
	height int
	width  int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	logger.Log.Info("update message", "msg", msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width

		gridWidth := m.width / 2 // because we are using double spaces as blocks

		grid := make([][]bool, m.height)
		for i := range grid {
			grid[i] = make([]bool, gridWidth)
		}

		totalCells := m.height * gridWidth

		// we fill 25% of the celss
		maxCells := int(0.25 * float64(totalCells))
		logger.Log.Info("cells", "totalCells", totalCells, "maxCells", maxCells)

		var cnt int
		for cnt < maxCells {
			x := rand.Intn(gridWidth)
			y := rand.Intn(m.height)
			if grid[y][x] != true {
				grid[y][x] = true
				cnt += 1
				logger.Log.Info("grid while updating", "x", x, "y", y)
			}
		}
		m.grid = grid

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return nil, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	var b strings.Builder
	for y := 0; y < m.height; y++ {
		for x := 0; x < m.width/2; x++ {
			if m.grid[y][x] == true {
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

func main() {

	err := logger.Init("app.log")
	if err != nil {
		panic(err)
	}
	p := tea.NewProgram(model{}, tea.WithAltScreen(), tea.WithMouseAllMotion())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
