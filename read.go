package main

import (
	"fmt"
	"log"

	// These must match your module name in go.mod
	"scribe-cli/internal/db"
	"scribe-cli/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// 1. Initialize the DB
	database, err := db.InitDB("./scribe.db")
	if err != nil {
		log.Fatal("[-] Could not open DB:", err)
	}
	defer database.Close()

	// 2. Pull the first available translated chapter
	var title, content string
	
	// We removed the 'chapters' variable line here because it wasn't being used.
	// We go straight to the data we need for the TUI.
	query := "SELECT title, eng_content FROM chapters WHERE eng_content IS NOT NULL LIMIT 1"
	err = database.QueryRow(query).Scan(&title, &content)
	
	if err != nil {
		log.Fatal("[-] No translated chapters found! Run main.go first.")
	}

	// 3. Launch the Reader TUI
	p := tea.NewProgram(
		ui.NewModel(title, content),
		tea.WithAltScreen(),       
		tea.WithMouseCellMotion(), 
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("[-] Error running reader: %v", err)
	}
}
