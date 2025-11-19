package models

// RoutePlanRequest represents user constraints for route planning
type RoutePlanRequest struct {
	StartLocation string  `json:"start_location"` // e.g., "Portland, Oregon"
	EndLocation   string  `json:"end_location"`     // e.g., "San Francisco, California"
	DailyMiles    float64 `json:"daily_miles"`     // Target miles per day
	Terrain       string  `json:"terrain"`         // "paved", "gravel", "mixed", "mountain"
	Budget        float64 `json:"budget"`          // Total budget for accommodations (USD)
	Preferences   struct {
		AvoidHighways bool `json:"avoid_highways"`
		PreferScenic  bool `json:"prefer_scenic"`
		MaxElevation  int  `json:"max_elevation"` // feet
	} `json:"preferences"`
	AccommodationTypes []string `json:"accommodation_types"` // ["hotel", "campground", "warmshowers"]
	StartDate          string   `json:"start_date"`          // ISO format
	Duration           int      `json:"duration"`             // days
}

// RoutePlan represents a complete route plan
type RoutePlan struct {
	ID          string       `json:"id"`
	Request     RoutePlanRequest `json:"request"`
	TotalMiles  float64      `json:"total_miles"`
	TotalDays   int          `json:"total_days"`
	Days        []DayPlan    `json:"days"`
	Summary     RouteSummary `json:"summary"`
	CreatedAt   string       `json:"created_at"`
}

// DayPlan represents a single day of the route
type DayPlan struct {
	Day           int          `json:"day"`
	Date          string       `json:"date"`
	StartLocation Location     `json:"start_location"`
	EndLocation   Location     `json:"end_location"`
	Distance      float64      `json:"distance"` // miles
	ElevationGain int          `json:"elevation_gain"` // feet
	Terrain       string       `json:"terrain"`
	Stops         []Stop       `json:"stops"`
	Accommodation Accommodation `json:"accommodation"`
	Notes         string       `json:"notes"`
}

// Location represents a geographic point
type Location struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address,omitempty"`
}

// Stop represents a point of interest along the route
type Stop struct {
	Name        string    `json:"name"`
	Location    Location  `json:"location"`
	Type        string    `json:"type"` // "viewpoint", "town", "campground", etc.
	Description string    `json:"description,omitempty"`
}

// Accommodation represents a place to stay
type Accommodation struct {
	Name         string    `json:"name"`
	Type         string    `json:"type"` // "hotel", "campground", "warmshowers"
	Location     Location  `json:"location"`
	Phone        string    `json:"phone,omitempty"`
	Website      string    `json:"website,omitempty"`
	BikeFriendly bool      `json:"bike_friendly"`
	Cost         string    `json:"cost,omitempty"`         // Display cost (e.g., "$50/night")
	Price        float64   `json:"price,omitempty"`        // Numeric price in USD
	PricePer     string    `json:"price_per,omitempty"`    // "night", "person", "site"
	Description  string    `json:"description,omitempty"`
}

// RouteSummary provides overview statistics
type RouteSummary struct {
	TotalMiles      float64 `json:"total_miles"`
	TotalDays       int     `json:"total_days"`
	AverageDailyMiles float64 `json:"average_daily_miles"`
	TotalElevationGain int   `json:"total_elevation_gain"`
	TerrainBreakdown map[string]float64 `json:"terrain_breakdown"` // miles per terrain type
	AccommodationCount map[string]int   `json:"accommodation_count"`
}

