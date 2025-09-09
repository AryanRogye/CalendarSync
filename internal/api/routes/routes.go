package routes

import (
	"net/http"

	"github.com/AryanRogye/CalendarSync/internal/api/handlers"
	"github.com/AryanRogye/CalendarSync/internal/session"
)

// SetupAPIRoutes configures all API routes for the application
func SetupAPIRoutes(mux *http.ServeMux, session session.Session) {
	// Health check endpoint - simple "is server alive?" check
	// Used by: Load balancers, Docker health checks, monitoring tools
	// Response: Just {"ok": true} - fast and lightweight
	mux.HandleFunc("GET /api/health", handlers.HealthHandler)

	// Status endpoint - detailed system status information
	// Used by: Developers, administrators, debugging
	// Response: Detailed info about database, uptime, dependencies, etc.
	mux.HandleFunc("GET /api/status", handlers.StatusHandler)

	// TODO: Add more API endpoints as needed
	// Example:
	// mux.HandleFunc("GET /api/calendars", handlers.GetCalendarsHandler)
	// mux.HandleFunc("POST /api/calendars", handlers.CreateCalendarHandler)
	// mux.HandleFunc("GET /api/events", handlers.GetEventsHandler)
}
