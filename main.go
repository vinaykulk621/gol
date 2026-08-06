package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vinaykulk621/gol/internal/logger"
)

type updateGridTick time.Time

type model struct {
	grid   [][]bool
	height int
	width  int
}

func (m model) gol() {

	for x := 0; x < m.height; x++ {
		for y := 0; y < m.width/2; y++ {
			logger.Log.Info("gol coord", "x", x, "y", y)
			neighbours := 0

			//left
			if y != 0 {
				if m.grid[x][y-1] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("left passed", "neighbours", neighbours)

			//right
			if y+1 < m.width/2 {
				if m.grid[x][y+1] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("right passed", "neighbours", neighbours)

			//up
			if x != 0 {
				if m.grid[x-1][y] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("up passed", "neighbours", neighbours)

			//down
			if x+1 < m.height {
				if m.grid[x+1][y] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("down passed", "neighbours", neighbours)

			// left-top
			if y != 0 && x != 0 {
				if m.grid[x-1][y-1] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("left top", "neighbours", neighbours)

			// right-top
			if y+1 < m.width/2 && x != 0 {
				if m.grid[x-1][y+1] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("right top", "neighbours", neighbours)

			// left-bottom
			if y != 0 && x+1 < m.height {
				if m.grid[x+1][y-1] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("left bottom", "neighbours", neighbours)

			// right-bottom
			if y+1 < m.height/2 && x+1 < m.height {
				if m.grid[x+1][y+1] == true {
					neighbours += 1
				}
			}
			logger.Log.Info("right bottom", "neighbours", neighbours)

			// 1. If a live cell has less than 2 neighbours then it dies
			if m.grid[x][y] == true && neighbours < 2 {
				m.grid[x][y] = false
			}

			// 2. If a live cell has 2 or 3 neighbours then it lives
			if m.grid[x][y] == true && (neighbours == 2 || neighbours == 3) {
				// we don't need to do anyway,
				// but to show the rules we mark it again to true
				m.grid[x][y] = true
			}

			// 3. If a live cell has more than 3 neighbours then it dies
			if m.grid[x][y] == true && neighbours > 3 {
				m.grid[x][y] = false
			}

			// 4. If a dead cell has exactly 3 neighbours then it lives
			if m.grid[x][y] == false && neighbours == 3 {
				m.grid[x][y] = true
			}
		}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(1*time.Millisecond, func(t time.Time) tea.Msg {
		return updateGridTick(t)
	})
}

func (m model) Init() tea.Cmd {
	return tickCmd()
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

		// we fill 12% of the celss
		maxCells := int(0.12 * float64(totalCells))
		logger.Log.Info("cells", "totalCells", totalCells, "maxCells", maxCells)

		var cnt int
		for cnt < maxCells {
			y := rand.Intn(gridWidth)
			x := rand.Intn(m.height)
			if grid[x][y] != true {
				grid[x][y] = true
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

	case updateGridTick:
		m.gol()
		return m, tickCmd()
	}
	return m, nil
}

func (m model) View() string {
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
