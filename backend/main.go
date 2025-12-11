package main

import (
	"log"
	"net/http"
	"os"

	"github.com/AndooBomber/cloudflare-realtime-poc/backend/handler"
	"github.com/AndooBomber/cloudflare-realtime-poc/backend/realtimekit"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get configuration from environment
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	apiToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	appID := os.Getenv("CLOUDFLARE_APP_ID")
	port := os.Getenv("PORT")

	if accountID == "" || apiToken == "" || appID == "" {
		log.Fatal("CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_API_TOKEN, and CLOUDFLARE_APP_ID are required")
	}

	if port == "" {
		port = "8080"
	}

	// Initialize RealtimeKit client
	client := realtimekit.NewClient(accountID, appID, apiToken)

	// Initialize handlers
	meetingHandler := handler.NewMeetingHandler(client)

	// Setup routes
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("POST /api/meetings", meetingHandler.CreateMeeting)
	mux.HandleFunc("GET /api/meetings", meetingHandler.ListMeetings)
	mux.HandleFunc("GET /api/meetings/{id}", meetingHandler.GetMeeting)
	mux.HandleFunc("POST /api/meetings/{id}/join", meetingHandler.JoinMeeting)
	mux.HandleFunc("GET /api/presets", meetingHandler.ListPresets)

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// CORS middleware
	handler := corsMiddleware(mux)

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
