package main

import (
	"github.com/AryanRogye/CalendarSync/internal/cli"
	"github.com/AryanRogye/CalendarSync/internal/db"
	// "fmt"
	// "log"
	// "net/http"
	// "os"
	// "path/filepath"
	// "strings"
)

func main() {
	/// Initialize the database
	db.InitDB()

	/// Prompt the user for action
	cli.AskUserAction()

	// mux := http.NewServeMux()

	// // API stubs
	// mux.HandleFunc("GET /api/health",func(w http.ResponseWriter, r *http.Request) {
	// 	w.Header().Set("Content-Type", "application/json")
	// 	w.Write([]byte(`{"ok":true}`))
	// })

	// // Serve web/dist with SPA fallback to index.html
	// dist := "web/dist"
	// fs := http.FileServer(http.Dir(dist))
	// mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	// try exact file (assets, css, js, images)
	// 	p := filepath.Join(dist, filepath.Clean(r.URL.Path))
	// 	if info, err := os.Stat(p); err == nil && !info.IsDir() && strings.Contains(filepath.Base(p), ".") {
	// 		fs.ServeHTTP(w, r)
	// 		return
	// 	}
	// 	// otherwise serve index.html (client-side routing)
	// 	http.ServeFile(w, r, filepath.Join(dist, "index.html"))
	// }))

	// log.Println("Server running at http://localhost:8080")
	// log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
