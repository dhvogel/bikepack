package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const apiURL = "http://localhost:8080"

func main() {
	// Find web files - try multiple locations
	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	
	// Try multiple possible locations
	possibleDirs := []string{
		filepath.Join(exeDir, "web-assets"),       // bin/web-assets/ (after make build)
		filepath.Join(filepath.Dir(exeDir), "web-assets"), // If running from bin/
		exeDir,                                    // Same dir as executable
		filepath.Join(exeDir, "cmd", "web"),      // If running from bin/
		filepath.Join(filepath.Dir(exeDir), "cmd", "web"), // If running from bin/
		"./cmd/web",                               // Current directory (dev mode)
		"cmd/web",                                 // Relative
	}
	
	var webDir string
	for _, dir := range possibleDirs {
		if _, err := os.Stat(filepath.Join(dir, "index.html")); err == nil {
			webDir = dir
			break
		}
	}
	
	if webDir == "" {
		log.Fatalf("Could not find web files (index.html). Tried: %v\nMake sure you run 'make build' or run from project root.", possibleDirs)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	})

	http.HandleFunc("/api/proxy/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Forward request to backend
		resp, err := http.Post(apiURL+"/api/plan", "application/json", r.Body)
		if err != nil {
			http.Error(w, fmt.Sprintf("Backend error: %v", err), http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})

	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(webDir, "style.css"))
	})
	http.HandleFunc("/app.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(webDir, "app.js"))
	})
	
	fmt.Printf("Serving files from: %s\n", webDir)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	fmt.Printf("🚴 Bikepack Route Planner Web UI\n")
	fmt.Printf("Server running on http://localhost:%s\n", port)
	fmt.Printf("Backend API: %s\n", apiURL)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

