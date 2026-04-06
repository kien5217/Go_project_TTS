// main.go
package main

import (
	"log"
	"net/http"

	handlers "Go_project_TTS/handler" // Replace with your module name if different
)

func main() {
	// Define routes
	http.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		// Router logic to handle different methods for /items
		switch r.Method {
		case http.MethodGet:
			handlers.GetAllItemsHandler(w, r)
		case http.MethodPost:
			handlers.CreateItemHandler(w, r)
		default:
			// Allow OPTIONS for CORS preflight
			if r.Method == http.MethodOptions {
				handlers.GetAllItemsHandler(w, r) // Or a dedicated OPTIONS handler
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		}
	})

	http.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		// Router logic to handle different methods for /items/{id}
		switch r.Method {
		case http.MethodGet:
			handlers.GetItemByIDHandler(w, r)
		case http.MethodDelete:
			handlers.DeleteItemHandler(w, r)
		default:
			// Allow OPTIONS for CORS preflight
			if r.Method == http.MethodOptions {
				// You might want a specific handler for OPTIONS on item IDs
				// For simplicity, we'll let the above CORS headers handle it if the main handler processes it.
				// Or, you could call one of the handlers that already sets the CORS headers.
				handlers.GetItemByIDHandler(w, r) // Re-use one that sets CORS
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		}
	})

	// Start the server
	port := "8081"
	log.Printf("Server starting on port %s...\n", port)
	err := http.ListenAndServe(":"+port, nil) // nil uses the DefaultServeMux
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
