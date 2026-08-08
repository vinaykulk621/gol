package app

import "time"

type UpdateGridTick time.Time
type RandomKillTick time.Time
type RandomAliveTick time.Time

type Model struct {
	grid            [][]bool
	height          int
	width           int
	totalCellsCount int
	liveCellsCount  int
}
