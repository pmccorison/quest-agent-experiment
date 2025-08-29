package player

type Player struct {
	GridPosition     [2]int
	Health           int
	MaxInventorySize int
	Inventory        []InventoryItem
}
