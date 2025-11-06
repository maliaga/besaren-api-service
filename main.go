package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// Sample data structures
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
}

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func main() {
	// Define routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/users", usersHandler)
	http.HandleFunc("/api/products", productsHandler)
	http.HandleFunc("/api/sample", sampleHandler)

	// Start server
	port := ":8080"
	log.Printf("Server starting on port %s", port)
	log.Printf("Available endpoints:")
	log.Printf("  GET http://localhost%s/", port)
	log.Printf("  GET http://localhost%s/api/users", port)
	log.Printf("  GET http://localhost%s/api/products", port)
	log.Printf("  GET http://localhost%s/api/sample", port)
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := Response{
		Success: true,
		Message: "Welcome to Besaren API Service",
		Data: map[string]interface{}{
			"version": "1.0.0",
			"endpoints": []string{
				"/api/users",
				"/api/products",
				"/api/sample",
			},
		},
	}

	writeJSON(w, http.StatusOK, response)
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	users := []User{
		{
			ID:        1,
			Name:      "John Doe",
			Email:     "john.doe@example.com",
			CreatedAt: time.Now().AddDate(0, -2, 0),
		},
		{
			ID:        2,
			Name:      "Jane Smith",
			Email:     "jane.smith@example.com",
			CreatedAt: time.Now().AddDate(0, -1, -5),
		},
		{
			ID:        3,
			Name:      "Bob Johnson",
			Email:     "bob.johnson@example.com",
			CreatedAt: time.Now().AddDate(0, 0, -10),
		},
	}

	response := Response{
		Success: true,
		Message: "Users retrieved successfully",
		Data:    users,
	}

	writeJSON(w, http.StatusOK, response)
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	products := []Product{
		{
			ID:          1,
			Name:        "Laptop",
			Description: "High-performance laptop for professionals",
			Price:       1299.99,
			Category:    "Electronics",
		},
		{
			ID:          2,
			Name:        "Wireless Mouse",
			Description: "Ergonomic wireless mouse with long battery life",
			Price:       29.99,
			Category:    "Accessories",
		},
		{
			ID:          3,
			Name:        "Mechanical Keyboard",
			Description: "RGB backlit mechanical keyboard",
			Price:       89.99,
			Category:    "Accessories",
		},
	}

	response := Response{
		Success: true,
		Message: "Products retrieved successfully",
		Data:    products,
	}

	writeJSON(w, http.StatusOK, response)
}

func sampleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sampleData := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
		"status":    "active",
		"info": map[string]interface{}{
			"server":    "besaren-api",
			"version":   "1.0.0",
			"uptime":    "running",
			"endpoints": 4,
		},
		"sample_items": []map[string]interface{}{
			{
				"id":   1,
				"name": "Sample Item 1",
				"type": "type_a",
			},
			{
				"id":   2,
				"name": "Sample Item 2",
				"type": "type_b",
			},
		},
	}

	response := Response{
		Success: true,
		Message: "Sample data retrieved successfully",
		Data:    sampleData,
	}

	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

