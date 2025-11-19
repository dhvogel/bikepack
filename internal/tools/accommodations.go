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

// AccommodationSearchTool searches for places to stay
type AccommodationSearchTool struct {
	httpClient *http.Client
}

func NewAccommodationSearchTool() *AccommodationSearchTool {
	return &AccommodationSearchTool{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (t *AccommodationSearchTool) Name() string {
	return "search_accommodations"
}

func (t *AccommodationSearchTool) Description() string {
	return `Search for places to stay during bikepacking trips.
Searches for hotels, hostels, campgrounds, and bike-friendly accommodations near a location.
Input should be JSON: {"location": "city name or lat,lon", "radius": 20, "types": ["hotel", "campground"]}`
}

func (t *AccommodationSearchTool) Call(ctx context.Context, input string) (string, error) {
	var params map[string]interface{}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("invalid input: %w", err)
	}

	location, _ := params["location"].(string)
	if location == "" {
		return "", fmt.Errorf("location required")
	}

	radius := 20.0
	if r, ok := params["radius"].(float64); ok {
		radius = r
	}

	types := []string{"all"}
	if t, ok := params["types"].([]interface{}); ok {
		types = make([]string, len(t))
		for i, v := range t {
			types[i] = v.(string)
		}
	}

	coords, err := t.geocode(location)
	if err != nil {
		return "", err
	}

	var allResults []AccommodationResult
	for _, accType := range types {
		results, err := t.searchOverpass(ctx, coords.Lat, coords.Lon, radius, accType)
		if err != nil {
			continue
		}
		allResults = append(allResults, results...)
	}

	response := map[string]interface{}{
		"location":  location,
		"latitude":  coords.Lat,
		"longitude": coords.Lon,
		"radius_km": radius,
		"results":   allResults,
		"count":     len(allResults),
	}

	resultJSON, _ := json.MarshalIndent(response, "", "  ")
	return string(resultJSON), nil
}

type NominatimResult struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

type OverpassElement struct {
	Type   string                 `json:"type"`
	ID     int64                  `json:"id"`
	Lat    *float64               `json:"lat,omitempty"`
	Lon    *float64               `json:"lon,omitempty"`
	Center *struct {
		Lat float64 `json:"lat"`
		Lon float64 `json:"lon"`
	} `json:"center,omitempty"`
	Tags map[string]string `json:"tags"`
}

type OverpassResponse struct {
	Elements []OverpassElement `json:"elements"`
}

type AccommodationResult struct {
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Address      string  `json:"address,omitempty"`
	Phone        string  `json:"phone,omitempty"`
	Website      string  `json:"website,omitempty"`
	BikeFriendly bool    `json:"bike_friendly"`
	Description  string  `json:"description,omitempty"`
	Price        float64 `json:"price,omitempty"` // Price in USD
	Cost         string  `json:"cost,omitempty"`  // Formatted cost string
}

func (t *AccommodationSearchTool) geocode(location string) (*Coordinates, error) {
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

	var results []NominatimResult
	json.NewDecoder(resp.Body).Decode(&results)
	if len(results) == 0 {
		return nil, fmt.Errorf("location not found")
	}

	lat, _ := strconv.ParseFloat(results[0].Lat, 64)
	lon, _ := strconv.ParseFloat(results[0].Lon, 64)
	return &Coordinates{Lat: lat, Lon: lon}, nil
}

func (t *AccommodationSearchTool) searchOverpass(ctx context.Context, lat, lon, radius float64, accType string) ([]AccommodationResult, error) {
	radiusMeters := int(radius * 1000)
	var query string

	switch accType {
	case "campground":
		query = fmt.Sprintf(`[out:json][timeout:25];(node["tourism"="camp_site"](around:%d,%f,%f);way["tourism"="camp_site"](around:%d,%f,%f););out center meta;`,
			radiusMeters, lat, lon, radiusMeters, lat, lon)
	case "hotel":
		query = fmt.Sprintf(`[out:json][timeout:25];(node["tourism"~"^(hotel|motel)$"](around:%d,%f,%f);way["tourism"~"^(hotel|motel)$"](around:%d,%f,%f););out center meta;`,
			radiusMeters, lat, lon, radiusMeters, lat, lon)
	case "hostel":
		query = fmt.Sprintf(`[out:json][timeout:25];(node["tourism"="hostel"](around:%d,%f,%f);way["tourism"="hostel"](around:%d,%f,%f););out center meta;`,
			radiusMeters, lat, lon, radiusMeters, lat, lon)
	default:
		query = fmt.Sprintf(`[out:json][timeout:25];(node["tourism"~"^(hotel|hostel|camp_site|caravan_site|guest_house|motel)$"](around:%d,%f,%f);way["tourism"~"^(hotel|hostel|camp_site|caravan_site|guest_house|motel)$"](around:%d,%f,%f););out center meta;`,
			radiusMeters, lat, lon, radiusMeters, lat, lon)
	}

	reqURL := "https://overpass-api.de/api/interpreter"
	req, _ := http.NewRequestWithContext(ctx, "POST", reqURL, strings.NewReader(query))
	req.Header.Set("Content-Type", "text/plain")

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result OverpassResponse
	json.NewDecoder(resp.Body).Decode(&result)

	var results []AccommodationResult
	for _, element := range result.Elements {
		tags := element.Tags
		name := tags["name"]
		if name == "" {
			name = "Unnamed"
		}

		var elat, elon float64
		if element.Type == "node" && element.Lat != nil && element.Lon != nil {
			elat = *element.Lat
			elon = *element.Lon
		} else if element.Center != nil {
			elat = element.Center.Lat
			elon = element.Center.Lon
		} else {
			continue
		}

		// Try to extract price information
		price := extractPrice(tags)
		cost := formatCost(tags, price)

		results = append(results, AccommodationResult{
			Name:         name,
			Type:         tags["tourism"],
			Latitude:     elat,
			Longitude:    elon,
			Address:      tags["addr:full"],
			Phone:        tags["phone"],
			Website:      tags["website"],
			BikeFriendly: tags["bicycle"] == "yes",
			Description:  tags["description"],
			Price:        price,
			Cost:         cost,
		})
	}

	return results, nil
}

// extractPrice tries to extract price from OSM tags
func extractPrice(tags map[string]string) float64 {
	// Try various price tags in OSM (comprehensive list)
	priceTags := []string{
		// Common fee tags
		"fee", "fee:yes", "charge", "price",
		// Camping-specific
		"camping:fee", "camping:fee:overnight", "camping:fee:per_person",
		"camping:fee:per_site", "camping:fee:per_vehicle",
		// Tourism-specific
		"tourism:fee", "tourism:fee:overnight",
		// Accommodation-specific
		"fee:overnight", "fee:per_night", "fee:per_person",
		"fee:per_site", "fee:per_vehicle",
		// Alternative formats
		"cost", "rate", "rates", "pricing",
		// Currency-specific (we'll convert these)
		"fee:USD", "fee:EUR", "fee:GBP",
	}

	for _, tag := range priceTags {
		if val, ok := tags[tag]; ok && val != "" {
			// Try to parse as number
			// OSM prices might be like "15", "15 USD", "$15", "15.00", "15.00 USD"
			price := parsePriceString(val)
			if price > 0 {
				// Check if it's in a different currency and convert (rough estimate)
				// For now, assume USD if no currency specified
				// TODO: Add proper currency conversion
				return price
			}
		}
	}

	// If no explicit price found, try to estimate based on accommodation type
	return estimatePriceFromType(tags)
}

// estimatePriceFromType provides rough price estimates when OSM doesn't have prices
func estimatePriceFromType(tags map[string]string) float64 {
	accType := tags["tourism"]
	
	// Rough estimates in USD (these are fallbacks, not exact prices)
	switch accType {
	case "camp_site", "caravan_site":
		// Campgrounds: typically $10-30/night
		return 20.0
	case "hostel":
		// Hostels: typically $20-40/night
		return 30.0
	case "hotel", "motel":
		// Hotels: typically $50-150/night, use $80 as average
		return 80.0
	case "guest_house", "bed_and_breakfast":
		// B&Bs: typically $60-120/night
		return 90.0
	case "apartment", "apartments":
		// Apartments: typically $70-150/night
		return 100.0
	case "alpine_hut", "wilderness_hut":
		// Huts: typically $15-40/night
		return 25.0
	default:
		// Unknown type, return 0 (no estimate)
		return 0
	}
}

// parsePriceString extracts numeric price from various formats
func parsePriceString(s string) float64 {
	// Remove common currency symbols and text
	s = strings.ToUpper(s)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, "USD", "")
	s = strings.ReplaceAll(s, "EUR", "")
	s = strings.ReplaceAll(s, "GBP", "")
	s = strings.TrimSpace(s)

	// Try to parse as float
	var price float64
	fmt.Sscanf(s, "%f", &price)
	return price
}

// formatCost creates a display string for the cost
func formatCost(tags map[string]string, price float64) string {
	if price == 0 {
		// Check for free tags
		if tags["fee"] == "no" || tags["fee"] == "free" {
			return "Free"
		}
		return "" // Unknown price
	}

	// Determine price per unit
	perUnit := "night"
	if tags["fee:per_person"] != "" || tags["camping:fee:per_person"] != "" {
		perUnit = "person"
	} else if tags["fee:per_site"] != "" || tags["camping:fee:per_site"] != "" {
		perUnit = "site"
	} else if tags["fee:per_vehicle"] != "" || tags["camping:fee:per_vehicle"] != "" {
		perUnit = "vehicle"
	}

	// Check if this is an estimate (no explicit price tag found)
	isEstimate := true
	priceTags := []string{"fee", "camping:fee", "tourism:fee", "fee:overnight", "fee:per_night"}
	for _, tag := range priceTags {
		if tags[tag] != "" {
			isEstimate = false
			break
		}
	}

	if isEstimate && price > 0 {
		// Mark as estimate
		return fmt.Sprintf("~$%.0f/%s (est.)", price, perUnit)
	}

	return fmt.Sprintf("$%.0f/%s", price, perUnit)
}

var _ tools.Tool = (*AccommodationSearchTool)(nil)

