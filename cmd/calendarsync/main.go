package main

import (
	"fmt"

	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/AryanRogye/CalendarSync/internal/api/routes"
	"github.com/AryanRogye/CalendarSync/internal/cli"
	"github.com/AryanRogye/CalendarSync/internal/db"
	"github.com/AryanRogye/CalendarSync/internal/encrypt"
	"github.com/AryanRogye/CalendarSync/internal/session"
)

func main() {
	/// Initialize the database
	db.InitDB()

	/// Close the DB when done with the app
	defer db.CloseDB()

	/// Check if we have a valid encryption key
	encryption, err := encrypt.CheckEncryptionKey()

	/// If None Found Generate One
	if err != nil {

		create := cli.AskUserToGenerateNewEncryptionKey()
		if create {
			encryption, err = encrypt.GenerateAndStoreEncryptionKey()

			if err != nil {
				fmt.Println("Error generating encryption key:", err)
				return
			}
			fmt.Println("New encryption key generated:", encryption)

		} else {
			fmt.Println("User opted not to create an encryption key. Exiting.")
			return
		}

	} else {
		fmt.Println("Encryption key found:", encryption)
	}

	/// Prompt the user for action
	session := cli.RunUserInteraction(encryption)

	if session.Authenticated {
		fmt.Println("User is authenticated, proceed with application logic.")
		start(session)
	}

}

func start(session session.Session) {
	mux := http.NewServeMux()

	// Setup API routes
	routes.SetupAPIRoutes(mux, session)

	// Serve web/dist with SPA fallback to index.html
	dist := "web/dist"
	fs := http.FileServer(http.Dir(dist))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// try exact file (assets, css, js, images)
		p := filepath.Join(dist, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(p); err == nil && !info.IsDir() && strings.Contains(filepath.Base(p), ".") {
			fs.ServeHTTP(w, r)
			return
		}
		// otherwise serve index.html (client-side routing)
		http.ServeFile(w, r, filepath.Join(dist, "index.html"))
	}))

	log.Println("Server running at http://localhost:8080")
	log.Println("API endpoints available:")
	log.Println("  GET /api/health  - Health check")
	log.Println("  GET /api/status  - Detailed status")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
