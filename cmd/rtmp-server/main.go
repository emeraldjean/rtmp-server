package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rtmp-server/internal/stream"
)

func main() {
	// Get configuration from environment variables
	rtmpPort := getEnv("RTMP_PORT", "1935")
	httpPort := getEnv("HTTP_PORT", "8081")

	// Create stream manager
	streamManager := stream.NewManager()

	// Start cleanup goroutine
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			streamManager.CleanupOldStreams(30 * time.Minute)
		}
	}()

	// HTTP API endpoints
	http.HandleFunc("/api/streams", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			streams := streamManager.ListStreams()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"streams": streams,
			})
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/streams/", func(w http.ResponseWriter, r *http.Request) {
		streamName := r.URL.Path[len("/api/streams/"):]

		switch r.Method {
		case "GET":
			active, lastActive := streamManager.GetStreamInfo(streamName)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"stream":      streamName,
				"active":      active,
				"last_active": lastActive,
			})
		case "POST":
			// Start RTMP server for this stream
			err := streamManager.StartStream(streamName)
			if err != nil {
				http.Error(w, fmt.Sprintf("Failed to start stream: %v", err), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, "Stream %s started", streamName)
		case "DELETE":
			streamManager.StopStreamServer(streamName)
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "Stream %s stopped", streamName)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

// Metrics endpoint (placeholder)
http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "metrics not implemented"})
})

	// Start HTTP server
	go func() {
		log.Printf("Starting HTTP API server on port %s", httpPort)
		log.Printf("  - API endpoints: http://localhost:%s/api/", httpPort)
		log.Printf("  - Stream management: http://localhost:%s/api/streams", httpPort)

		if err := http.ListenAndServe(":"+httpPort, nil); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// Add a stats endpoint
	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		streams := streamManager.ListStreams()
		stats := map[string]interface{}{
			"total_streams": len(streams),
			"active_streams": streams,
			"server": "FFmpeg-based RTMP server",
		}

		json.NewEncoder(w).Encode(stats)
	})

	// Wait for shutdown signal
	log.Printf("RTMP server ready. RTMP streams will be handled by FFmpeg processes on port %s", rtmpPort)
	log.Printf("Use the HTTP API to manage streams:")
	log.Printf("  POST /api/streams/{name} - Start RTMP server for a stream")
	log.Printf("  GET /api/streams - List active streams")
	log.Printf("  DELETE /api/streams/{name} - Stop RTMP server for a stream")

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	log.Println("Shutting down server...")
	// Cleanup will happen automatically when processes exit
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}