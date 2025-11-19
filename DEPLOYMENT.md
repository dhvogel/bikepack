# Deployment Guide

## Cloud Deployment Options

### Option 1: Railway

1. Install Railway CLI: `npm i -g @railway/cli`
2. Login: `railway login`
3. Initialize: `railway init`
4. Set environment variables:
   ```bash
   railway variables set OPENAI_API_KEY=your-key
   railway variables set PORT=8080
   ```
5. Deploy: `railway up`

### Option 2: Fly.io

1. Install flyctl: `brew install flyctl`
2. Login: `fly auth login`
3. Launch: `fly launch`
4. Set secrets:
   ```bash
   fly secrets set OPENAI_API_KEY=your-key
   ```
5. Deploy: `fly deploy`

### Option 3: Docker

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o server ./cmd/server
RUN go build -o web ./cmd/web

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/server .
COPY --from=builder /app/web .
EXPOSE 8080 3000
CMD ["./server"]
```

Build and run:
```bash
docker build -t bikepack-planner .
docker run -p 8080:8080 -p 3000:3000 -e OPENAI_API_KEY=your-key bikepack-planner
```

### Option 4: Google Cloud Run

1. Build container: `gcloud builds submit --tag gcr.io/PROJECT/bikepack-planner`
2. Deploy: `gcloud run deploy --image gcr.io/PROJECT/bikepack-planner`
3. Set environment: `gcloud run services update --set-env-vars OPENAI_API_KEY=your-key`

## Environment Variables

- `OPENAI_API_KEY` - Required for LangChain agent
- `PORT` - Server port (default: 8080)
- `WEB_PORT` - Web UI port (default: 3000)

## Monitoring

Access metrics at `/api/metrics`:
- Total requests
- Error rates
- Average response times
- Per-endpoint statistics

## Health Checks

Use `/health` endpoint for health checks.

