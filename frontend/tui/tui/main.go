package main

import (
	"log"
	"time"

	tea "charm.land/bubbletea/v2"

	"tui/client"
)

func main() {
	// debug.log is where Bubble Tea's internal logging goes, since we
	// can't print to stdout while the alt-screen TUI is running. Tail it
	// in another terminal (tail -f debug.log) while developing.
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		log.Fatalf("error opening log file: %v", err)
	}
	defer f.Close()

	// Single shared HTTP connection, reused by every screen (login,
	// sign-up, chat) so the session token set after login is visible
	// everywhere without threading it through each sub-model manually.
	conn := client.NewConnection(5 * time.Second)
	model := NewMainModel(conn)

	p := tea.NewProgram(model)
	if _, err := p.Run(); err != nil {
		log.Fatalf("program error: %v", err)
	}
}