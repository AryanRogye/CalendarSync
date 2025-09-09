package handlers

import (
	"encoding/json"
	"net/http"
)

// HealthResponse represents the health check response
type HealthResponse struct {
	OK bool `json:"ok"`
}

// HealthHandler handles GET /api/health requests
// This is a simple "is the server alive?" check used by load balancers
// and monitoring tools. It should be fast and lightweight.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	
	// Create health response
	response := HealthResponse{
		OK: true,
	}
	
	// Set status code
	w.WriteHeader(http.StatusOK)
	
	// Encode and send response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}
