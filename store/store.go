package store

import (
	"crud-api/models"
	"sync"
)

// ItemStore manages in-memory storage of items
type ItemStore struct {
	mu     sync.RWMutex
	items  map[int64]models.Item
	nextID int64
}

// NewItemStore creates and initializes a new ItemStore
func NewItemStore() *ItemStore {
	return &ItemStore{
		items:  make(map[int64]models.Item),
		nextID: 1,
	}
}

// GetAll returns all items as a slice
func (s *ItemStore) GetAll() []models.Item {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Item, 0, len(s.items))
	for _, item := range s.items {
		result = append(result, item)
	}
	return result
}

// GetByID retrieves an item by its ID
func (s *ItemStore) GetByID(id int64) (models.Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.items[id]
	return item, exists
}

// Create adds a new item and returns it with generated ID
func (s *ItemStore) Create(name, description string) models.Item {
	s.mu.Lock()
	defer s.mu.Unlock()

	item := models.Item{
		ID:          s.nextID,
		Name:        name,
		Description: description,
	}
	s.items[s.nextID] = item
	s.nextID++
	return item
}

// Update modifies an existing item
func (s *ItemStore) Update(id int64, name, description string) (models.Item, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, exists := s.items[id]
	if !exists {
		return models.Item{}, false
	}

	item.Name = name
	item.Description = description
	s.items[id] = item
	return item, true
}

// Delete removes an item by ID
func (s *ItemStore) Delete(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.items[id]
	if exists {
		delete(s.items, id)
	}
	return exists
}
