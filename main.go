package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vinaykulk621/gol/internal/app"
	"github.com/vinaykulk621/gol/internal/logger"
)

func main() {

	err := logger.Init("app.log")
	if err != nil {
		panic(err)
	}

	p := tea.NewProgram(&app.Model{}, tea.WithAltScreen(), tea.WithMouseAllMotion())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
