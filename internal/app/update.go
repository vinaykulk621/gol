package app

import (
	"math/rand"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width

		gridWidth := m.width / 2 // because we are using double spaces as blocks

		if m.height <= 0 || gridWidth <= 0 {
			m.grid = nil
			return m, nil
		}

		grid := make([][]bool, m.height)
		for i := range grid {
			grid[i] = make([]bool, gridWidth)
		}

		m.totalCellsCount = m.height * gridWidth

		// we fill 25% of the cells
		maxCells := int(0.25 * float64(m.totalCellsCount))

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
			return m, tea.Quit
		}

	case UpdateGridTick:
		m.gol()
		return m, gridUpdateCmd()

	case RandomKillTick:
		m.killCellsFunc()
		return m, randomKillCmd()

	case RandomAliveTick:
		m.resurrectCellsFunc()
		return m, randomAliveCmd()

	}

	return m, nil
}

// Game of Life main logical loop
func (m *Model) gol() {
	// create a new grid.. from old grid calculate the updated state
	newGrid := make([][]bool, m.height)

	for x := range newGrid {
		newGrid[x] = make([]bool, m.width/2)
	}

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
				newGrid[x][y] = false
				m.liveCellsCount -= 1
			}

			// 2. If a live cell has 2 or 3 neighbours then it lives
			if m.grid[x][y] == true && (neighbours == 2 || neighbours == 3) {
				// we don't need to do anyway,
				// but to show the rules we mark it again to true
				newGrid[x][y] = true
			}

			// 3. If a live cell has more than 3 neighbours then it dies
			if m.grid[x][y] == true && neighbours > 3 {
				newGrid[x][y] = false
				m.liveCellsCount -= 1
			}

			// 4. If a dead cell has exactly 3 neighbours then it lives
			if m.grid[x][y] == false && neighbours == 3 {
				newGrid[x][y] = true
				m.liveCellsCount += 1
			}
		}
	}
	m.grid = newGrid
}

// we randomly resurrect 30% of dead cells
// as to keep the loop running
func (m *Model) resurrectCellsFunc() {
	toResurrectCellsCount := int(0.3 * float64(m.totalCellsCount-m.liveCellsCount))
	curResurrectedCellCount := 0

	// if we don't have any cells to be resurrected... we just move on
	if toResurrectCellsCount <= 0 {
		return
	}

	for curResurrectedCellCount < toResurrectCellsCount {
		x := rand.Intn(m.height)
		y := rand.Intn(m.width / 2) // each cell takes up 2 blocks

		if m.grid[x][y] == false {
			m.grid[x][y] = true
			curResurrectedCellCount += 1
		}
	}

	//adding the cells count
	m.liveCellsCount += curResurrectedCellCount
}

// we randomly kill 20% of live cells.... because why not??
func (m *Model) killCellsFunc() {
	toKillCellsCount := int(0.2 * float64(m.liveCellsCount))
	curKillCount := 0

	if toKillCellsCount <= 0 {
		return
	}

	for curKillCount < toKillCellsCount {
		x := rand.Intn(m.height)
		y := rand.Intn(m.width / 2)

		if m.grid[x][y] == true {
			m.grid[x][y] = false
			curKillCount += 1
		}
	}

	// removing the cells count
	m.liveCellsCount -= toKillCellsCount
}

// tick to kill 50% of active cells every 7 seconds...
// this is to make sure we don;t have the whole terminal/grid
// being populated with live cells
func randomKillCmd() tea.Cmd {
	return tea.Tick(7*time.Second, func(t time.Time) tea.Msg {
		return RandomKillTick(t)
	})
}

// tick to resurrect 30% of dead cells every 10 seconds...
// this is to make sure we don;t just simply kill of everything
// and we have empty terminal/grid
func randomAliveCmd() tea.Cmd {
	return tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
		return RandomAliveTick(t)
	})
}

// tick to paint the terminal/grid every 70 milliseconds
func gridUpdateCmd() tea.Cmd {
	return tea.Tick(70*time.Millisecond, func(t time.Time) tea.Msg {
		return UpdateGridTick(t)
	})
}

// we start off all the ticks at once
func tickCmd() tea.Cmd {
	return tea.Batch(
		gridUpdateCmd(),
		randomKillCmd(),
		randomAliveCmd(),
	)
}
