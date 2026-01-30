package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"pomogo/internal/config"
	"pomogo/internal/model"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Create the Bubble Tea model
	m := model.NewModel(cfg)

	// Run the program
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
