# Bikepacking Route Planner Agent - Project Summary

## ✅ Completed Features

### 1. **User Constraints Input**
- Start/end locations
- Daily miles target
- Duration (days)
- Terrain preferences (paved, gravel, mixed, mountain)
- Accommodation type preferences
- Route preferences (avoid highways, prefer scenic)

### 2. **Online Resource Querying**
- **Accommodation Search Tool**: Queries OpenStreetMap for:
  - Hotels and motels
  - Hostels
  - Campgrounds
  - Bike-friendly establishments
- **Route Planning Tool**: Uses OSRM for route calculation
- Geocoding via Nominatim API

### 3. **Route Generation & Itinerary**
- AI-powered route planning using LangChain
- Day-by-day breakdown with:
  - Start/end locations
  - Daily distances
  - Elevation profiles
  - Terrain information
  - Accommodation suggestions
  - Points of interest

### 4. **REST API**
- `POST /api/plan` - Generate route plan
- `GET /api/route?id=<id>` - Get route details
- `GET /api/metrics` - Monitoring metrics
- `GET /health` - Health check

### 5. **Web UI**
- Clean, modern interface
- Form-based route planning
- Route visualization
- Day-by-day itinerary display
- Accommodation details with map links

### 6. **Monitoring & Evaluation**
- Request tracking
- Error rate monitoring
- Response time metrics
- Per-endpoint statistics
- Metrics endpoint for observability

### 7. **Deployment Ready**
- Docker support
- Cloud deployment guides (Railway, Fly.io, GCP)
- Environment variable configuration
- Health check endpoints

## Architecture

```
┌─────────────┐
│   Web UI    │ (Port 3000)
└──────┬──────┘
       │ HTTP
       ▼
┌─────────────────┐
│   API Server    │ (Port 8080)
└──────┬──────────┘
       │
       ▼
┌─────────────────┐
│  LangChain Agent│
└──────┬──────────┘
       │
       ├──► Accommodation Tool ──► OpenStreetMap
       └──► Route Tool ──────────► OSRM API
```

## Tech Stack

- **Language**: Go 1.21+
- **AI Framework**: LangChainGo
- **LLM**: OpenAI GPT-4o-mini
- **Routing**: OSRM (Open Source Routing Machine)
- **Geocoding**: Nominatim (OpenStreetMap)
- **Accommodations**: Overpass API (OpenStreetMap)

## Project Structure

```
.
├── cmd/
│   ├── server/          # API server
│   └── web/            # Web UI server + frontend
├── internal/
│   ├── agent/          # LangChain agent
│   ├── tools/          # Agent tools (accommodations, routes)
│   ├── planner/        # Route planning logic
│   └── monitor/        # Monitoring & metrics
├── pkg/
│   └── models/         # Data models
├── Makefile           # Build commands
└── DEPLOYMENT.md      # Deployment guide
```

## Getting Started

1. **Set OpenAI API Key**:
   ```bash
   export OPENAI_API_KEY=your-key-here
   ```

2. **Build**:
   ```bash
   make build
   ```

3. **Run**:
   ```bash
   # Terminal 1: API Server
   ./bin/server
   
   # Terminal 2: Web UI
   ./bin/web
   ```

4. **Access**: Open `http://localhost:3000`

## Example Usage

### API Request
```bash
curl -X POST http://localhost:8080/api/plan \
  -H "Content-Type: application/json" \
  -d '{
    "start_location": "Portland, Oregon",
    "end_location": "San Francisco, California",
    "daily_miles": 50,
    "duration": 7,
    "terrain": "mixed",
    "accommodation_types": ["campground", "hotel"]
  }'
```

### Web UI
1. Enter start/end locations
2. Set daily miles and duration
3. Choose terrain and accommodation preferences
4. Click "Generate Route Plan"
5. View day-by-day itinerary

## Next Steps / Future Enhancements

- [ ] Add Warmshowers API integration
- [ ] Real elevation data (OpenElevation API)
- [ ] Route optimization algorithms
- [ ] Weather integration
- [ ] Export routes (GPX, KML)
- [ ] Save/share routes
- [ ] Mobile app
- [ ] Offline mode
- [ ] Route comparison
- [ ] Community routes

## Monitoring

Access metrics at `http://localhost:8080/api/metrics`:
- Total requests
- Error rates
- Average response times
- Per-endpoint statistics

## License

MIT

