package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"xiayun.xyz/yutyrannus/internal/config"
	"xiayun.xyz/yutyrannus/internal/logger"
	"xiayun.xyz/yutyrannus/internal/tui"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger.Init(cfg.LogLevel)

	logger.Log.Info("Starting Yutyrannus",
		"name", cfg.AppName,
		"version", cfg.AppVersion,
	)

	// Create and run the TUI
	model := tui.NewModel()
	program := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := program.Run(); err != nil {
		logger.Log.Error("Application error", "error", err)
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}

	logger.Log.Info("Yutyrannus shutdown complete")
}
