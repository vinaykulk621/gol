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
type randomKillTick time.Time
type randomAliveTick time.Time

type model struct {
	grid            [][]bool
	height          int
	width           int
	totalCellsCount int
	liveCellsCount  int
}

func (m *model) gol() {

	logger.Log.Info("before update", "livecells", m.liveCellsCount)
	for x := 0; x < m.height; x++ {
		for y := 0; y < m.width/2; y++ {
			neighbours := 0

			//left
			if y != 0 {
				if m.grid[x][y-1] == true {
					neighbours += 1
				}
			}

			//right
			if y+1 < m.width/2 {
				if m.grid[x][y+1] == true {
					neighbours += 1
				}
			}

			//up
			if x != 0 {
				if m.grid[x-1][y] == true {
					neighbours += 1
				}
			}

			//down
			if x+1 < m.height {
				if m.grid[x+1][y] == true {
					neighbours += 1
				}
			}

			// left-top
			if y != 0 && x != 0 {
				if m.grid[x-1][y-1] == true {
					neighbours += 1
				}
			}

			// right-top
			if y+1 < m.width/2 && x != 0 {
				if m.grid[x-1][y+1] == true {
					neighbours += 1
				}
			}

			// left-bottom
			if y != 0 && x+1 < m.height {
				if m.grid[x+1][y-1] == true {
					neighbours += 1
				}
			}

			// right-bottom
			if y+1 < m.height/2 && x+1 < m.height {
				if m.grid[x+1][y+1] == true {
					neighbours += 1
				}
			}

			// 1. If a live cell has less than 2 neighbours then it dies
			if m.grid[x][y] == true && neighbours < 2 {
				m.grid[x][y] = false
				m.liveCellsCount -= 1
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
				m.liveCellsCount -= 1
			}

			// 4. If a dead cell has exactly 3 neighbours then it lives
			if m.grid[x][y] == false && neighbours == 3 {
				m.grid[x][y] = true
				m.liveCellsCount += 1
			}
		}
	}
	logger.Log.Info("after update", "livecells", m.liveCellsCount)
}

// we randomly resurrect 3% of dead cells
func (m *model) resurrectCellsFunc() {
	// resurrecting 3% of dead cells
	toResurrectCellCount := int(0.03 * float64(m.totalCellsCount-m.liveCellsCount))
	curResurrectedCellCount := 0
	logger.Log.Info("Alive func called", "totaolliveCells", m.liveCellsCount, "cellsTOBeResurrected", toResurrectCellCount)

	if toResurrectCellCount <= 0 {
		return
	}

	for curResurrectedCellCount < toResurrectCellCount {
		x := rand.Intn(m.height)
		y := rand.Intn(m.width / 2)
		if m.grid[x][y] == false {
			m.grid[x][y] = true
			curResurrectedCellCount += 1
			logger.Log.Info("aliving", "x", x, "y", y, "curResurrectionCount", curResurrectedCellCount)
		}
	}
	m.liveCellsCount += curResurrectedCellCount
	logger.Log.Info("Done")
}

// we randomly kill 10% of live cells
func (m *model) killCellsFunc() {
	// killing 50% of all liveCells
	toKillCellsCount := int(0.5 * float64(m.liveCellsCount))
	curKillCount := 0
	logger.Log.Info("Kill func called", "totaolliveCells", m.liveCellsCount, "cellsToBeKilled", toKillCellsCount)

	if toKillCellsCount <= 0 {
		return
	}

	for curKillCount < toKillCellsCount {
		x := rand.Intn(m.height)
		y := rand.Intn(m.width / 2)
		if m.grid[x][y] == true {
			m.grid[x][y] = false
			curKillCount += 1
			logger.Log.Info("killing", "x", x, "y", y, "curKillCount", curKillCount)
		}
	}
	m.liveCellsCount -= toKillCellsCount
	logger.Log.Info("Done")
}

// kill 50% of active cells every 7 seconds
func randomKillCmd() tea.Cmd {
	return tea.Tick(7*time.Second, func(t time.Time) tea.Msg {
		return randomKillTick(t)
	})

}

func randomAliveCmd() tea.Cmd {
	return tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
		return randomAliveTick(t)
	})
}

func gridUpdateCmd() tea.Cmd {
	return tea.Tick(70*time.Millisecond, func(t time.Time) tea.Msg {
		return updateGridTick(t)
	})
}

func tickCmd() tea.Cmd {
	return tea.Batch(
		gridUpdateCmd(),
		randomKillCmd(),
		randomAliveCmd(),
	)
}

func (m *model) Init() tea.Cmd {
	return tickCmd()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
		m.totalCellsCount = totalCells

		// we fill 12% of the celss
		maxCells := int(0.12 * float64(totalCells))

		var cnt int
		for cnt < maxCells {
			y := rand.Intn(gridWidth)
			x := rand.Intn(m.height)
			if grid[x][y] != true {
				grid[x][y] = true
				cnt += 1
			}
		}
		m.grid = grid
		m.liveCellsCount = maxCells

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return nil, tea.Quit
		}

	case updateGridTick:
		m.gol()
		return m, gridUpdateCmd()

	case randomKillTick:
		m.killCellsFunc()
		return m, randomKillCmd()

	case randomAliveTick:
		m.resurrectCellsFunc()
		return m, randomAliveCmd()
	}
	return m, nil
}

func (m *model) View() string {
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

	p := tea.NewProgram(&model{}, tea.WithAltScreen(), tea.WithMouseAllMotion())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
