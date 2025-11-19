# Bikepacking Route Planner Agent

An AI-powered route planning system for bikepacking adventures that generates optimized routes with daily itineraries, accommodation suggestions, and route details.

## Features

- 🗺️ **Route Planning**: Generate optimized bikepacking routes between locations
- 🏕️ **Accommodation Search**: Find hotels, Warmshowers hosts, and campgrounds along the route
- 📅 **Daily Itinerary**: Get day-by-day breakdowns with distances and stops
- 🚴 **Terrain Awareness**: Consider elevation, road types, and difficulty
- 🤖 **AI Agent**: Uses LangChain for intelligent route planning
- 🌐 **Web UI**: Beautiful interface for planning your trips
- 📊 **Monitoring**: Track route quality and user satisfaction

## Quick Start

### Prerequisites

- Go 1.21+
- **Free Option**: Ollama (local LLM) - Recommended!
- **Paid Option**: OpenAI API key (optional)

### Setup

#### Option 1: Free - Using Ollama (Recommended)

```bash
# 1. Install Ollama (if not installed)
brew install ollama  # macOS
# Or download from https://ollama.ai

# 2. Start Ollama
ollama serve

# 3. Download a model (in another terminal)
ollama pull llama3  # or: mistral, llama3.2

# 4. Build and run
make build
export LLM_PROVIDER=ollama
export LLM_MODEL=llama3
./bin/server
```

#### Option 2: Using OpenAI (Paid)

```bash
make build
export LLM_PROVIDER=openai
export OPENAI_API_KEY=your-api-key-here
./bin/server
```

See `FREE_LLM_SETUP.md` for detailed instructions.

# Run the API server (terminal 1)
./bin/server
# Or: make run-server

# Run the web UI (terminal 2)
./bin/web
# Or: make run-web
```

Then open `http://localhost:3000` in your browser.

### Example Request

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

## Architecture

- **Agent**: LangChain-powered route planning agent
- **Tools**: Accommodation search, route optimization, elevation data
- **API**: RESTful API for route planning
- **Web UI**: React-like interface for trip planning
- **Monitoring**: Prometheus metrics and evaluation endpoints

## API Endpoints

- `POST /api/plan` - Generate a route plan
- `GET /api/routes/:id` - Get route details
- `GET /api/metrics` - Monitoring metrics

## Project Structure

```
.
├── cmd/
│   ├── server/     # Main API server
│   └── web/        # Web UI server
├── internal/
│   ├── agent/      # LangChain agent
│   ├── tools/      # Agent tools
│   ├── planner/    # Route planning logic
│   └── monitor/    # Monitoring & evaluation
├── pkg/
│   └── models/     # Data models
└── web/           # Frontend files

```

## License

MIT
