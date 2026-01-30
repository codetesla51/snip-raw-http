package main

import (
"log"

"example.com/mod/config"
"example.com/mod/database"
"example.com/mod/handlers"
"github.com/codetesla51/raw-http/server"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize handlers with config
	handlers.Init(cfg)

	// Connect to database
	if err := database.Connect(cfg.DatabaseURL()); err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// Create server
	srv := server.NewServer(cfg.ServerPort)

	// Page routes
	srv.Register("GET", "/", handlers.ServeIndex)

	// API routes
	srv.Register("POST", "/api/shorten", handlers.CreateShortURL)
	srv.Register("GET", "/api/info/:code", handlers.GetURLInfo)
	srv.Register("GET", "/api/stats", handlers.GetStats)
	srv.Register("GET", "/api/recent", handlers.GetRecentURLs)

	// Redirect route (must be last - catches all /:code patterns)
	srv.Register("GET", "/:code", handlers.RedirectToURL)

	// Health check
	srv.Register("GET", "/ping", func(req *server.Request) ([]byte, string) {
return server.CreateResponseBytes("200", "text/plain", "OK", []byte("pong"))
})

	log.Println("🚀 Snip URL Shortener running on http://localhost" + cfg.ServerPort)

	// Start server
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
