# Free LLM Setup Guide

This project supports multiple free LLM options. Choose one:

## Option 1: Ollama (Recommended - 100% Free, Local)

**Pros**: Completely free, runs locally, no API limits, private, works on CPU
**Cons**: Slower on CPU (but still usable), requires installation, uses your computer's resources

**CPU vs GPU**: Ollama works great on CPU! It will be slower than GPU but perfectly usable for route planning. GPU is optional but speeds things up if available.

### Setup:

1. **Install Ollama**:
   ```bash
   # macOS
   brew install ollama
   
   # Or download from https://ollama.ai
   ```

2. **Start Ollama**:
   ```bash
   ollama serve
   ```

3. **Download a model** (in another terminal):
   ```bash
   # Recommended models (pick one):
   ollama pull llama3          # Good balance (4.7GB)
   ollama pull mistral         # Fast and efficient (4.1GB)
   ollama pull llama3.2        # Latest Llama (smaller, 2GB)
   ```

4. **Run the server**:
   ```bash
   export LLM_PROVIDER=ollama
   export LLM_MODEL=llama3  # or mistral, llama3.2, etc.
   ./bin/server
   ```

## Option 2: OpenAI (Paid - Only if you have credits)

Only use if you have credits:
```bash
export LLM_PROVIDER=openai
export OPENAI_API_KEY=your-key
./bin/server
```

## Quick Start (Ollama on CPU)

```bash
# 1. Install Ollama (if not installed)
brew install ollama

# 2. Start Ollama
ollama serve

# 3. Download CPU-friendly model (in another terminal)
ollama pull llama3.2  # Best for CPU - small and fast

# 4. Run server
export LLM_PROVIDER=ollama
export LLM_MODEL=llama3.2
./bin/server
```

**Note**: Ollama works great on CPU! See `CPU_SETUP.md` for CPU-specific tips.

## Model Recommendations

### Ollama Models (CPU-friendly):
- **llama3.2** (2GB) - **Best for CPU** - Small, fast, good quality
- **mistral** (4.1GB) - Fast and efficient on CPU
- **llama3** (4.7GB) - Good balance, works on CPU but slower
- **llama3.1:8b** (4.7GB) - Latest, best quality (slower on CPU)

**For CPU-only systems**, I recommend starting with **llama3.2** - it's the smallest and fastest while still being very capable.


## Troubleshooting

### Ollama "connection refused"
- Make sure `ollama serve` is running
- Check it's on port 11434: `curl http://localhost:11434/api/tags`

### Model not found
- Download it: `ollama pull <model-name>`
- List available: `ollama list`

### Groq rate limits
- Free tier has limits, wait a bit or use Ollama instead

## Environment Variables

```bash
# Required
LLM_PROVIDER=ollama|groq|openai

# Ollama
LLM_MODEL=llama3
OLLAMA_URL=http://localhost:11434  # Optional, defaults to this


# OpenAI
OPENAI_API_KEY=your-key
LLM_MODEL=gpt-4o-mini
```

