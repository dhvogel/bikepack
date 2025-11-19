package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/bikepack/route-planner/internal/agent"
	"github.com/bikepack/route-planner/internal/monitor"
	"github.com/bikepack/route-planner/internal/planner"
	"github.com/bikepack/route-planner/pkg/models"
)

type Server struct {
	planner  *planner.Planner
	monitor  *monitor.Monitor
	plans    map[string]*models.RoutePlan
	mu       sync.RWMutex
}

func NewServer() (*Server, error) {
	// Initialize agent
	a, err := agent.NewAgent()
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	// Initialize planner
	p := planner.NewPlanner(a)

	// Initialize monitor
	m := monitor.NewMonitor()

	return &Server{
		planner: p,
		monitor: m,
		plans:   make(map[string]*models.RoutePlan),
	}, nil
}

func (s *Server) handlePlanRoute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.RoutePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	// Validate request
	if req.StartLocation == "" || req.EndLocation == "" {
		http.Error(w, "start_location and end_location are required", http.StatusBadRequest)
		return
	}

	if req.DailyMiles <= 0 {
		req.DailyMiles = 50 // Default
	}

	if req.Duration <= 0 {
		req.Duration = 7 // Default
	}

	if req.StartDate == "" {
		req.StartDate = time.Now().Format("2006-01-02")
	}

	if len(req.AccommodationTypes) == 0 {
		req.AccommodationTypes = []string{"campground", "hotel"}
	}

	// Budget defaults to 0 (no budget constraint)
	if req.Budget < 0 {
		req.Budget = 0
	}

	// Record start time for monitoring
	startTime := time.Now()

	// Generate route plan
	ctx := context.Background()
	plan, err := s.planner.Plan(ctx, req)
	if err != nil {
		s.monitor.RecordError("plan_route", err)
		http.Error(w, fmt.Sprintf("Failed to generate route: %v", err), http.StatusInternalServerError)
		return
	}

	// Record success
	duration := time.Since(startTime)
	s.monitor.RecordRequest("plan_route", duration, true)

	// Store plan
	s.mu.Lock()
	s.plans[plan.ID] = plan
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plan)
}

func (s *Server) handleGetRoute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id parameter required", http.StatusBadRequest)
		return
	}

	s.mu.RLock()
	plan, exists := s.plans[id]
	s.mu.RUnlock()

	if !exists {
		http.Error(w, "Route not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plan)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	metrics := s.monitor.GetMetrics()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func main() {
	server, err := NewServer()
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Setup routes
	http.HandleFunc("/api/plan", server.handlePlanRoute)
	http.HandleFunc("/api/route", server.handleGetRoute)
	http.HandleFunc("/api/metrics", server.handleMetrics)
	http.HandleFunc("/health", server.handleHealth)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚴 Bikepacking Route Planner Agent")
	log.Printf("Server running on http://localhost:%s", port)
	log.Printf("API endpoints:")
	log.Printf("  POST /api/plan - Generate route plan")
	log.Printf("  GET  /api/route?id=<id> - Get route details")
	log.Printf("  GET  /api/metrics - Monitoring metrics")
	log.Printf("  GET  /health - Health check")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

