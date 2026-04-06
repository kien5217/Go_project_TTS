// data/store.go
package data

import (
	"errors"
	"sync"
	"time"

	models "Go_project_TTS/model" // Replace with your module name if different
)

var (
	// items is our in-memory "database"
	items = make(map[string]models.Item)
	// mutex protects access to the items map
	mutex sync.RWMutex
)

// SaveItem stores or updates an item.
func SaveItem(item *models.Item) error {
	mutex.Lock()
	defer mutex.Unlock()

	now := time.Now()
	if item.ID == "" {
		// Generate a simple unique ID (in a real app, use UUIDs or DB generated IDs)
		item.ID = generateUniqueID()
		item.CreatedAt = now
	}
	item.UpdatedAt = now
	items[item.ID] = *item // Dereference to store a copy

	return nil
}

// GetItemByID retrieves an item by its ID.
func GetItemByID(id string) (*models.Item, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	item, ok := items[id]
	if !ok {
		return nil, errors.New("item not found")
	}
	return &item, nil
}

// GetAllItems retrieves all items.
func GetAllItems() []models.Item {
	mutex.RLock()
	defer mutex.RUnlock()

	// Create a slice from the map values
	itemList := make([]models.Item, 0, len(items))
	for _, item := range items {
		itemList = append(itemList, item)
	}
	return itemList
}

// DeleteItemByID removes an item by its ID.
func DeleteItemByID(id string) error {
	mutex.Lock()
	defer mutex.Unlock()

	if _, ok := items[id]; !ok {
		return errors.New("item not found")
	}
	delete(items, id)
	return nil
}

// Helper function to generate a simple ID (for demonstration)
func generateUniqueID() string {
	// In a real application, use a proper UUID library like github.com/google/uuid
	return time.Now().Format("20060102150405.000")
}

// Initialize some dummy data (optional)
func init() {
	SaveItem(&models.Item{Name: "Example Item 1", Description: "This is the first example item."})
	SaveItem(&models.Item{Name: "Example Item 2", Description: "This is the second example item."})
}
