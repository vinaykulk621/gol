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

		grid := make([][]bool, m.height)
		for i := range grid {
			grid[i] = make([]bool, m.width)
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
	colors := []string{"#EE82EE", "#FF0000", "#FFFFFF", "#6E2619"}
	for y := 0; y < m.height; y++ {
		for x := 0; x < m.width; x++ {
			randomIndex := rand.Intn(len(colors))
			selected := colors[randomIndex]

			box := lipgloss.
				NewStyle().
				Background(lipgloss.Color(selected)).
				Render("  ")
			logger.Log.Info("box string val", "box", box, "x", x, "y", y)
			b.WriteString(box)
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
