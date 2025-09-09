package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AryanRogye/CalendarSync/internal/db"
)

// DatabaseStatus represents database connection status
type DatabaseStatus struct {
	Connected    bool   `json:"connected"`
	ResponseTime string `json:"response_time,omitempty"`
	Error        string `json:"error,omitempty"`
}

// StatusResponse represents the detailed API status response
type StatusResponse struct {
	Status       string         `json:"status"`
	Timestamp    time.Time      `json:"timestamp"`
	Version      string         `json:"version"`
	Service      string         `json:"service"`
	Database     DatabaseStatus `json:"database"`
	Uptime       string         `json:"uptime"`
}

var startTime = time.Now()

// StatusHandler handles GET /api/status requests
// This provides detailed system status information
func StatusHandler(w http.ResponseWriter, r *http.Request) {
	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	
	// Check database status
	dbStatus := checkDatabaseStatus()
	
	// Determine overall status
	overallStatus := "ok"
	if !dbStatus.Connected {
		overallStatus = "degraded"
	}
	
	// Create detailed status response
	response := StatusResponse{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Service:   "CalendarSync",
		Database:  dbStatus,
		Uptime:    time.Since(startTime).Round(time.Second).String(),
	}
	
	// Set appropriate status code
	statusCode := http.StatusOK
	if overallStatus != "ok" {
		statusCode = http.StatusServiceUnavailable
	}
	w.WriteHeader(statusCode)
	
	// Encode and send response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// checkDatabaseStatus checks if the database is accessible
func checkDatabaseStatus() DatabaseStatus {
	start := time.Now()
	
	// Check if database is initialized
	if !db.IsDBReady() {
		return DatabaseStatus{
			Connected: false,
			Error:     "Database not initialized",
		}
	}
	
	// Try to ping the database
	database := db.GetDB()
	if database == nil {
		return DatabaseStatus{
			Connected: false,
			Error:     "Database connection is nil",
		}
	}
	
	if err := database.Ping(); err != nil {
		return DatabaseStatus{
			Connected: false,
			Error:     err.Error(),
		}
	}
	
	responseTime := time.Since(start)
	return DatabaseStatus{
		Connected:    true,
		ResponseTime: responseTime.Round(time.Millisecond).String(),
	}
}
