package player

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/google/uuid"
	"github.com/pmccorison/quest-agent-experimment/menu"
)

type InventoryMenu struct {
	lastMenu     menu.MenuInterface
	itemProvider InventoryItemProvider
}

func NewInventoryMenu(lastMenu menu.MenuInterface) *InventoryMenu {
	DiskInventoryItemProvider := DiskInventoryItemProvider{}
	DiskInventoryItemProvider.LoadInventoryItems()

	return &InventoryMenu{
		lastMenu:     lastMenu,
		itemProvider: &DiskInventoryItemProvider,
	}
}

func (m *InventoryMenu) Display() {
	fmt.Println("Inventory Menu:")
	fmt.Println("1. List Items")
	fmt.Println("2. Add Item")
	fmt.Println("3. Remove Item")
	fmt.Println("4. View Items")
	fmt.Println("-1. Save and return to previous menu")
	fmt.Print("Enter your choice: ")
}

func (m *InventoryMenu) HandleInput(input string) menu.InputResult {
	switch input {
	case "1":
		// List items
		items := m.itemProvider.GetItems()
		if len(items) == 0 {
			fmt.Println("No items in inventory.")
			return menu.InputResult{NextInterface: nil}
		}

		tabwriter := tabwriter.NewWriter(
			os.Stdout,
			0,
			0,
			1,
			' ',
			0,
		)
		fmt.Fprintln(tabwriter, "ID\tName\tDescription\tQuantity")
		fmt.Fprint(tabwriter, "----\t----\t-----------\t--------\n")
		for _, item := range items {
			fmt.Fprintf(tabwriter, "%s\t%s\t%s\t%d\n", item.ID, item.Name, item.Description, item.Quantity)
		}
		tabwriter.Flush()
	case "2":
		// Load add menu
		return menu.InputResult{NextInterface: NewAddItemMenu(m.itemProvider, m)}
	case "-1":
		// Save and return to last menu
		err := m.itemProvider.SaveInventoryItems()
		if err != nil {
			fmt.Printf("Error saving inventory: %v\n", err)
			return menu.InputResult{NextInterface: nil}
		}
		return menu.InputResult{NextInterface: m.lastMenu}
	default:
		fmt.Println("Invalid choice, please try again.")

	}

	return menu.InputResult{NextInterface: nil}
}

type AddMenu struct {
	currentStep  int
	itemToCreate InventoryItem
	lastMenu     menu.MenuInterface
	itemProvider InventoryItemProvider
}

func NewAddItemMenu(itemProvider InventoryItemProvider, lastMenu menu.MenuInterface) *AddMenu {
	return &AddMenu{
		currentStep: 0,
		itemToCreate: InventoryItem{
			ID: uuid.New().String(),
		},
		lastMenu:     lastMenu,
		itemProvider: itemProvider,
	}
}

func (m *AddMenu) Display() {
	switch m.currentStep {
	case 0:
		fmt.Print("Enter item name: ")
	case 1:
		fmt.Print("Enter item description: ")
	}
}

func (m *AddMenu) HandleInput(input string) menu.InputResult {
	// Logic to handle user input and navigate through the menu steps
	switch m.currentStep {
	case 0:
		m.itemToCreate.Name = input
		m.currentStep++
	case 1:
		m.itemToCreate.Description = input
		m.itemToCreate.Quantity = 1
		m.itemProvider.AddItem(m.itemToCreate)
		fmt.Println("Item added successfully.")
		return menu.InputResult{NextInterface: m.lastMenu}
	}

	return menu.InputResult{NextInterface: nil}
}
