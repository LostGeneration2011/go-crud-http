package handlers

import (
	"crud-api/store"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// Handler struct holds the store dependency
type Handler struct {
	Store *store.ItemStore
}

// NewHandler creates a new Handler with the given store
func NewHandler(s *store.ItemStore) *Handler {
	return &Handler{Store: s}
}

// HealthHandler checks if the server is running
func (h *Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// GetAllItemsHandler returns all items
func (h *Handler) GetAllItemsHandler(w http.ResponseWriter, r *http.Request) {
	items := h.Store.GetAll()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// GetItemByIDHandler retrieves a single item by ID
func (h *Handler) GetItemByIDHandler(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	id, err := extractID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error": "Invalid ID"}`, http.StatusBadRequest)
		return
	}

	item, exists := h.Store.GetByID(id)
	if !exists {
		http.Error(w, `{"error": "Item not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}

// CreateItemHandler creates a new item
func (h *Handler) CreateItemHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	item := h.Store.Create(input.Name, input.Description)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

// UpdateItemHandler updates an existing item
func (h *Handler) UpdateItemHandler(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	id, err := extractID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error": "Invalid ID"}`, http.StatusBadRequest)
		return
	}

	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error": "Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	item, exists := h.Store.Update(id, input.Name, input.Description)
	if !exists {
		http.Error(w, `{"error": "Item not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}

// DeleteItemHandler deletes an item by ID
func (h *Handler) DeleteItemHandler(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	id, err := extractID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error": "Invalid ID"}`, http.StatusBadRequest)
		return
	}

	exists := h.Store.Delete(id)
	if !exists {
		http.Error(w, `{"error": "Item not found"}`, http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// extractID extracts the ID from URL path like "/items/123"
func extractID(path string) (int64, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		return 0, http.ErrNotSupported
	}
	return strconv.ParseInt(parts[len(parts)-1], 10, 64)
}
