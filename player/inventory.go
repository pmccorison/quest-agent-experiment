package player

import (
	"encoding/json"
	"os"

	"github.com/pkg/errors"
)

type InventoryItem struct {
	ID          string
	Name        string
	Description string
	Quantity    int
}

type InventoryItemProvider interface {
	LoadInventoryItems() error
	SaveInventoryItems() error
	AddItem(item InventoryItem)
	UpdateItem(item InventoryItem)
	RemoveItem(itemID string)
	GetItems() []InventoryItem
}

type DiskInventoryItemProvider struct {
	items []InventoryItem
}

func (p *DiskInventoryItemProvider) LoadInventoryItems() error {
	filename := "items.json"

	file, err := os.Open(filename)
	if err != nil {
		return errors.Wrap(err, "failed to open inventory file")
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	err = decoder.Decode(&p.items)
	if err != nil {
		return errors.Wrap(err, "failed to decode inventory JSON")
	}

	return nil
}

func (p *DiskInventoryItemProvider) SaveInventoryItems() error {
	filename := "items.json"

	file, err := os.Create(filename)
	if err != nil {
		return errors.Wrap(err, "failed to create inventory file")
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(p.items)
	if err != nil {
		return errors.Wrap(err, "failed to encode inventory JSON")
	}

	return nil
}

func (p *DiskInventoryItemProvider) AddItem(item InventoryItem) {
	p.items = append(p.items, item)
}

func (p *DiskInventoryItemProvider) UpdateItem(item InventoryItem) {
	for i, existingItem := range p.items {
		if existingItem.ID == item.ID {
			p.items[i] = item
			return
		}
	}
	p.items = append(p.items, item)
}

func (p *DiskInventoryItemProvider) RemoveItem(itemID string) {
	for i, item := range p.items {
		if item.ID == itemID {
			p.items = append(p.items[:i], p.items[i+1:]...)
			return
		}
	}
}

func (p *DiskInventoryItemProvider) GetItems() []InventoryItem {
	return p.items
}
