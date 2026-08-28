package main

import (
	"log"
	"time"
	tea "charm.land/bubbletea/v2"

	"tui/client"
)

func main() {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		log.Fatalf("error opening log file: %v", err)
	}
	defer f.Close()

	// Initialize API Connection
	conn := client.NewConnection(5 * time.Second)
	model := NewMainModel(conn)
	// Launch Bubble Tea program with root model
	p := tea.NewProgram(&model)

	if _, err := p.Run(); err != nil {
		log.Fatalf("program error: %v", err)
	}
}