package main

import (
	"crud-api/handlers"
	"crud-api/store"
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Initialize data store
	itemStore := store.NewItemStore()

	// Create handler with store dependency
	handler := handlers.NewHandler(itemStore)

	// Register routes
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", handler.HealthHandler)

	// Items endpoints
	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetAllItemsHandler(w, r)
		case http.MethodPost:
			handler.CreateItemHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		// Check if path has ID (e.g., /items/1)
		if r.URL.Path == "/items/" {
			http.Error(w, "Invalid path", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			handler.GetItemByIDHandler(w, r)
		case http.MethodPut:
			handler.UpdateItemHandler(w, r)
		case http.MethodDelete:
			handler.DeleteItemHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Start server
	port := ":9999"
	fmt.Printf("Server is running on http://localhost%s\n", port)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET    /health       - Health check")
	fmt.Println("  GET    /items        - Get all items")
	fmt.Println("  POST   /items        - Create new item")
	fmt.Println("  GET    /items/{id}   - Get item by ID")
	fmt.Println("  PUT    /items/{id}   - Update item")
	fmt.Println("  DELETE /items/{id}   - Delete item")

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
