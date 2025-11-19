# Running Ollama on CPU

Yes! Ollama works perfectly on CPU. Here's everything you need to know:

## CPU Performance

- ✅ **Works great** - Ollama is optimized for CPU
- ⚡ **Speed**: Slower than GPU, but still usable (typically 5-20 seconds per response)
- 💾 **Memory**: Uses RAM instead of VRAM
- 🔋 **Power**: More CPU usage, but fine for occasional use

## Best Models for CPU

### Recommended (Fastest on CPU):
```bash
ollama pull llama3.2      # 2GB - Best for CPU, fast and capable
ollama pull mistral       # 4.1GB - Very efficient on CPU
```

### Also Work (but slower):
```bash
ollama pull llama3        # 4.7GB - Good quality, slower
ollama pull llama3.1:8b   # 4.7GB - Best quality, slowest
```

## Setup for CPU

1. **Install Ollama** (no GPU needed):
   ```bash
   brew install ollama  # macOS
   # Or download from https://ollama.ai
   ```

2. **Start Ollama**:
   ```bash
   ollama serve
   ```

3. **Pull a CPU-friendly model**:
   ```bash
   ollama pull llama3.2  # Best for CPU
   ```

4. **Run your server**:
   ```bash
   export LLM_PROVIDER=ollama
   export LLM_MODEL=llama3.2
   ./bin/server
   ```

## Performance Tips

1. **Use smaller models** - llama3.2 (2GB) is much faster than llama3 (4.7GB)
2. **Close other apps** - Free up RAM for better performance
3. **Be patient** - CPU inference takes 5-20 seconds, which is fine for route planning
4. **Monitor CPU** - Check Activity Monitor (macOS) or Task Manager (Windows)

## Expected Performance

- **llama3.2**: ~5-10 seconds per route plan
- **mistral**: ~8-15 seconds per route plan  
- **llama3**: ~15-30 seconds per route plan

These times are perfectly acceptable for route planning - you're not waiting for real-time chat!

## Troubleshooting

### "Out of memory" errors:
- Use smaller model: `llama3.2` instead of `llama3`
- Close other applications
- Reduce system memory usage

### Slow responses:
- This is normal on CPU - be patient
- Try `llama3.2` for faster responses
- Make sure no other heavy processes are running

### CPU usage high:
- Normal! Ollama uses CPU intensively
- Route planning is occasional, not constant
- Consider using GPU if available (but not required)

## GPU Optional

If you have a GPU (NVIDIA, Apple Silicon, etc.), Ollama will automatically use it for faster inference. But CPU works great too!

## Summary

✅ **Yes, CPU works perfectly!**
✅ **Start with `llama3.2` for best CPU performance**
✅ **5-20 second response times are fine for route planning**
✅ **No GPU required**

