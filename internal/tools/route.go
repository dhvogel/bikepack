package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tmc/langchaingo/tools"
)

// RoutePlanningTool calculates routes between locations
type RoutePlanningTool struct {
	httpClient *http.Client
}

func NewRoutePlanningTool() *RoutePlanningTool {
	return &RoutePlanningTool{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (t *RoutePlanningTool) Name() string {
	return "calculate_route"
}

func (t *RoutePlanningTool) Description() string {
	return `Calculate a route between two locations for bikepacking.
Input should be JSON: {"start": "location", "end": "location", "preferences": {"avoid_highways": true}}`
}

func (t *RoutePlanningTool) Call(ctx context.Context, input string) (string, error) {
	var params map[string]interface{}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %w", err)
	}

	start, _ := params["start"].(string)
	end, _ := params["end"].(string)
	if start == "" || end == "" {
		return "", fmt.Errorf("start and end locations required")
	}

	// Geocode both locations
	startCoords, err := t.geocode(start)
	if err != nil {
		return "", fmt.Errorf("geocoding start: %w", err)
	}

	endCoords, err := t.geocode(end)
	if err != nil {
		return "", fmt.Errorf("geocoding end: %w", err)
	}

	// Calculate route using OSRM (Open Source Routing Machine)
	route, err := t.calculateRoute(ctx, startCoords, endCoords, params)
	if err != nil {
		return "", err
	}

	resultJSON, _ := json.MarshalIndent(route, "", "  ")
	return string(resultJSON), nil
}

type RouteResult struct {
	Distance      float64   `json:"distance"`      // meters
	Duration      float64   `json:"duration"`     // seconds
	Waypoints     []Waypoint `json:"waypoints"`
	ElevationGain int      `json:"elevation_gain"` // meters (estimated)
}

type Waypoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      string  `json:"name,omitempty"`
}

func (t *RoutePlanningTool) geocode(location string) (*Coordinates, error) {
	if strings.Contains(location, ",") {
		parts := strings.Split(location, ",")
		if len(parts) == 2 {
			lat, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			lon, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			if err1 == nil && err2 == nil {
				return &Coordinates{Lat: lat, Lon: lon}, nil
			}
		}
	}

	encoded := url.QueryEscape(location)
	reqURL := fmt.Sprintf("https://nominatim.openstreetmap.org/search?q=%s&format=json&limit=1", encoded)
	req, _ := http.NewRequest("GET", reqURL, nil)
	req.Header.Set("User-Agent", "BikepackRoutePlanner/1.0")

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var results []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}
	json.NewDecoder(resp.Body).Decode(&results)
	if len(results) == 0 {
		return nil, fmt.Errorf("location not found")
	}

	lat, _ := strconv.ParseFloat(results[0].Lat, 64)
	lon, _ := strconv.ParseFloat(results[0].Lon, 64)
	return &Coordinates{Lat: lat, Lon: lon}, nil
}

func (t *RoutePlanningTool) calculateRoute(ctx context.Context, start, end *Coordinates, preferences map[string]interface{}) (*RouteResult, error) {
	// Use OSRM routing service (public instance)
	// Format: /route/v1/{profile}/{coordinates}?overview=full
	profile := "cycling" // Use cycling profile
	
	// Check if we should avoid highways
	if avoid, ok := preferences["avoid_highways"].(bool); ok && avoid {
		profile = "cycling-regular" // Prefer regular roads
	}

	coords := fmt.Sprintf("%f,%f;%f,%f", start.Lon, start.Lat, end.Lon, end.Lat)
	reqURL := fmt.Sprintf("https://router.project-osrm.org/route/v1/%s/%s?overview=full&geometries=geojson", profile, coords)

	req, _ := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	resp, err := t.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var osrmResponse struct {
		Code      string `json:"code"`
		Routes    []struct {
			Distance float64 `json:"distance"`
			Duration float64 `json:"duration"`
			Geometry struct {
				Coordinates [][]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"routes"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&osrmResponse); err != nil {
		return nil, err
	}

	if len(osrmResponse.Routes) == 0 {
		return nil, fmt.Errorf("no route found")
	}

	route := osrmResponse.Routes[0]
	
	// Convert coordinates to waypoints
	waypoints := make([]Waypoint, 0, len(route.Geometry.Coordinates))
	for i, coord := range route.Geometry.Coordinates {
		if i%10 == 0 || i == len(route.Geometry.Coordinates)-1 { // Sample every 10th point
			waypoints = append(waypoints, Waypoint{
				Latitude:  coord[1],
				Longitude: coord[0],
			})
		}
	}

	// Estimate elevation gain (rough approximation)
	// In production, you'd use elevation APIs like OpenElevation
	elevationGain := int(route.Distance * 0.01) // Rough estimate: 1% of distance

	return &RouteResult{
		Distance:      route.Distance,
		Duration:      route.Duration,
		Waypoints:     waypoints,
		ElevationGain: elevationGain,
	}, nil
}

var _ tools.Tool = (*RoutePlanningTool)(nil)

