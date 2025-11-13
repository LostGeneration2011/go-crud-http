package models

// Item represents a single data item with ID, Name, and Description
type Item struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
