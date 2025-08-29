package main

import (
	"fmt"

	"github.com/pmccorison/quest-agent-experimment/menu"
	"github.com/pmccorison/quest-agent-experimment/player"
)

type MainMenu struct {
	CurrentStep int
}

func NewMainMenu() *MainMenu {
	return &MainMenu{
		CurrentStep: 0,
	}
}

func (m *MainMenu) Display() {
	// Logic to display the main menu based on CurrentStep

	switch m.CurrentStep {
	case 0:
		// Display initial options
		fmt.Println("Welcome to the Quest Agent!")
		fmt.Println("1. Start New Quest")
		fmt.Println("2. Load Quest")
		fmt.Println("3. Manage Inventory Items")
		fmt.Println("-1. Exit")
		fmt.Print("Please enter your choice: ")
	case 1:
		// Display new quest options
		fmt.Println("Starting a new quest...")
	case 2:
		// Display load quest options
		fmt.Println("Loading a quest...")
	case 3:
		// Display inventory management options
		fmt.Println("Managing inventory items...")
	default:
		fmt.Println("Invalid step")
	}
}

func (m *MainMenu) HandleInput(input string) menu.InputResult {
	// Logic to handle user input and navigate through the menu steps

	if m.CurrentStep == 0 && input == "3" {
		return menu.InputResult{
			NextInterface: player.NewInventoryMenu(m),
		}
	}

	if input == "-1" {
		return menu.InputResult{ExitApplication: true}
	}

	return menu.InputResult{NextInterface: nil}
}
