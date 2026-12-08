package inventory

import (
	"fmt"
)

type InvManager struct {
	data map[string]*Item
}

func NewInvManager() *InvManager {
	return &InvManager{
		data: make(map[string]*Item, 10),
	}
}

func (im *InvManager) AddItem(item Item) error {
	if _, exists := im.data[item.ID]; exists {
		return fmt.Errorf("item with %s already exists", item.ID)
	}

	im.data[item.ID] = &item

	return nil
}

func (im *InvManager) GeItem(id string) (Item, error) {
	item, exists := im.data[id]
	if !exists {
		return Item{}, fmt.Errorf("item with %s does not exist", id)
	}

	return *item, nil
}
