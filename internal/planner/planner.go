package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bikepack/route-planner/internal/agent"
	"github.com/bikepack/route-planner/internal/tools"
	"github.com/bikepack/route-planner/pkg/models"
)

// Planner generates route plans from user requests
type Planner struct {
	agent             *agent.Agent
	routeTool         *tools.RoutePlanningTool
	accommodationTool *tools.AccommodationSearchTool
}

// NewPlanner creates a new route planner
func NewPlanner(a *agent.Agent) *Planner {
	return &Planner{
		agent:             a,
		routeTool:         tools.NewRoutePlanningTool(),
		accommodationTool: tools.NewAccommodationSearchTool(),
	}
}

// Plan generates a complete route plan by directly using tools
func (p *Planner) Plan(ctx context.Context, req models.RoutePlanRequest) (*models.RoutePlan, error) {
	// Directly use tools instead of relying on agent
	plan, err := p.generateRoutePlan(ctx, req)
	if err != nil {
		// Fallback to basic plan if tool calls fail
		return p.createPlanFromRequest(req, fmt.Sprintf("Error: %v", err)), nil
	}
	return plan, nil
}

// generateRoutePlan creates a route plan by directly calling tools
func (p *Planner) generateRoutePlan(ctx context.Context, req models.RoutePlanRequest) (*models.RoutePlan, error) {
	// Step 1: Calculate the route
	routeParams := map[string]interface{}{
		"start": req.StartLocation,
		"end":   req.EndLocation,
		"preferences": map[string]interface{}{
			"avoid_highways": req.Preferences.AvoidHighways,
		},
	}
	routeParamsJSON, _ := json.Marshal(routeParams)
	routeResult, err := p.routeTool.Call(ctx, string(routeParamsJSON))
	if err != nil {
		return nil, fmt.Errorf("route calculation failed: %w", err)
	}

	// Parse route result
	var routeData struct {
		Distance      float64 `json:"distance"`
		Duration      float64 `json:"duration"`
		ElevationGain int     `json:"elevation_gain"`
		Waypoints     []struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"waypoints"`
	}
	if err := json.Unmarshal([]byte(routeResult), &routeData); err != nil {
		return nil, fmt.Errorf("failed to parse route: %w", err)
	}

	// Convert distance from meters to miles
	totalMiles := routeData.Distance / 1609.34

	// Step 2: Create day-by-day plan
	plan := &models.RoutePlan{
		ID:         generateID(),
		Request:    req,
		TotalMiles: totalMiles,
		TotalDays:  req.Duration,
		Days:       make([]models.DayPlan, req.Duration),
		CreatedAt:  time.Now().Format(time.RFC3339),
	}

	// Calculate daily segments
	milesPerDay := totalMiles / float64(req.Duration)
	if milesPerDay == 0 {
		milesPerDay = req.DailyMiles // Fallback to requested daily miles
	}
	
	startDate, _ := time.Parse("2006-01-02", req.StartDate)

	// Distribute waypoints across days
	waypointsPerDay := len(routeData.Waypoints) / req.Duration
	if waypointsPerDay == 0 {
		waypointsPerDay = 1
	}

	for i := 0; i < req.Duration; i++ {
		dayDate := startDate.AddDate(0, 0, i)
		
		// Calculate segment waypoints
		startIdx := i * waypointsPerDay
		endIdx := startIdx + waypointsPerDay
		if endIdx > len(routeData.Waypoints) {
			endIdx = len(routeData.Waypoints)
		}
		if i == req.Duration-1 {
			endIdx = len(routeData.Waypoints) // Last day gets remaining waypoints
		}

		var startLoc, endLoc models.Location
		if startIdx < len(routeData.Waypoints) {
			wp := routeData.Waypoints[startIdx]
			startLoc = models.Location{
				Latitude:  wp.Latitude,
				Longitude: wp.Longitude,
			}
			if i == 0 {
				startLoc.Name = req.StartLocation
			}
		}
		if endIdx > 0 && endIdx <= len(routeData.Waypoints) {
			wp := routeData.Waypoints[endIdx-1]
			endLoc = models.Location{
				Latitude:  wp.Latitude,
				Longitude: wp.Longitude,
			}
			if i == req.Duration-1 {
				endLoc.Name = req.EndLocation
			}
		}

		// Search for accommodations near end location
		var accommodation models.Accommodation
		if endLoc.Latitude != 0 && endLoc.Longitude != 0 {
			accParams := map[string]interface{}{
				"location": fmt.Sprintf("%f,%f", endLoc.Latitude, endLoc.Longitude),
				"radius":   10.0, // 10km radius
				"types":    req.AccommodationTypes,
			}
			accParamsJSON, _ := json.Marshal(accParams)
			accResult, err := p.accommodationTool.Call(ctx, string(accParamsJSON))
			if err == nil {
				var accData struct {
					Results []struct {
						Name         string  `json:"name"`
						Type         string  `json:"type"`
						Latitude     float64 `json:"latitude"`
						Longitude    float64 `json:"longitude"`
						Address      string  `json:"address"`
						Phone        string  `json:"phone"`
						Website      string  `json:"website"`
						BikeFriendly bool    `json:"bike_friendly"`
						Price        float64 `json:"price"`
						Cost         string  `json:"cost"`
					} `json:"results"`
				}
				if json.Unmarshal([]byte(accResult), &accData) == nil && len(accData.Results) > 0 {
					// Filter by budget if specified
					var bestMatch *struct {
						Name         string  `json:"name"`
						Type         string  `json:"type"`
						Latitude     float64 `json:"latitude"`
						Longitude    float64 `json:"longitude"`
						Address      string  `json:"address"`
						Phone        string  `json:"phone"`
						Website      string  `json:"website"`
						BikeFriendly bool    `json:"bike_friendly"`
						Price        float64 `json:"price"`
						Cost         string  `json:"cost"`
					}
					
					dailyBudget := req.Budget / float64(req.Duration)
					
					for i := range accData.Results {
						result := accData.Results[i]
						// If budget specified, prefer accommodations within budget
						if req.Budget > 0 {
							if result.Price > 0 && result.Price <= dailyBudget {
								if bestMatch == nil || result.Price < bestMatch.Price {
									bestMatch = &result
								}
							}
						} else {
							// No budget constraint, use first result
							bestMatch = &result
							break
						}
					}
					
					// If no budget match found, use first available
					if bestMatch == nil && len(accData.Results) > 0 {
						bestMatch = &accData.Results[0]
					}
					
					if bestMatch != nil {
						accommodation = models.Accommodation{
							Name: bestMatch.Name,
							Type: bestMatch.Type,
							Location: models.Location{
								Name:      bestMatch.Name,
								Latitude:  bestMatch.Latitude,
								Longitude: bestMatch.Longitude,
								Address:   bestMatch.Address,
							},
							Phone:        bestMatch.Phone,
							Website:      bestMatch.Website,
							BikeFriendly: bestMatch.BikeFriendly,
							Price:        bestMatch.Price,
							Cost:         bestMatch.Cost,
						}
						if bestMatch.Price > 0 {
							accommodation.PricePer = "night"
						}
					}
				}
			}
		}

		plan.Days[i] = models.DayPlan{
			Day:           i + 1,
			Date:          dayDate.Format("2006-01-02"),
			StartLocation: startLoc,
			EndLocation:   endLoc,
			Distance:      milesPerDay,
			ElevationGain: routeData.ElevationGain / req.Duration, // Distribute elevation
			Terrain:       req.Terrain,
			Accommodation: accommodation,
			Notes:         fmt.Sprintf("Day %d: %.1f miles. Route calculated from %s to %s", i+1, milesPerDay, req.StartLocation, req.EndLocation),
		}
	}

	plan.Summary = p.calculateSummary(plan)
	return plan, nil
}

func (p *Planner) createPlanFromRequest(req models.RoutePlanRequest, agentResponse string) *models.RoutePlan {
	plan := &models.RoutePlan{
		ID:        generateID(),
		Request:   req,
		TotalDays: req.Duration,
		Days:      make([]models.DayPlan, req.Duration),
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	// Estimate total miles
	plan.TotalMiles = req.DailyMiles * float64(req.Duration)

	// Create day plans
	startDate, _ := time.Parse("2006-01-02", req.StartDate)
	for i := 0; i < req.Duration; i++ {
		dayDate := startDate.AddDate(0, 0, i)
		plan.Days[i] = models.DayPlan{
			Day:      i + 1,
			Date:     dayDate.Format("2006-01-02"),
			Distance: req.DailyMiles,
			Terrain:  req.Terrain,
			Notes:    fmt.Sprintf("Day %d: %.1f miles on %s terrain. %s", i+1, req.DailyMiles, req.Terrain, agentResponse),
		}
	}

	plan.Summary = p.calculateSummary(plan)
	return plan
}

func (p *Planner) calculateSummary(plan *models.RoutePlan) models.RouteSummary {
	summary := models.RouteSummary{
		TotalDays:          len(plan.Days),
		TotalMiles:         plan.TotalMiles,
		TerrainBreakdown:   make(map[string]float64),
		AccommodationCount: make(map[string]int),
	}

	var totalElevation int
	for _, day := range plan.Days {
		totalElevation += day.ElevationGain
		summary.TerrainBreakdown[day.Terrain] += day.Distance
		if day.Accommodation.Type != "" {
			summary.AccommodationCount[day.Accommodation.Type]++
		}
	}

	summary.TotalElevationGain = totalElevation
	if summary.TotalDays > 0 {
		summary.AverageDailyMiles = summary.TotalMiles / float64(summary.TotalDays)
	}

	return summary
}

func generateID() string {
	return fmt.Sprintf("route-%d", time.Now().Unix())
}
