# RTMP Server

A simple RTMP server implementation in Go for accepting RTMP streams.

## Features

- Accepts RTMP connections on port 1935 (configurable via `RTMP_PORT` environment variable)
- Performs RTMP handshake
- Logs connection and stream information
- Ready for extension to process/forward/store streams

## Building

### Local Build

```bash
cd rtmp-server
go build -o rtmp-server ./cmd/rtmp-server
```

### Docker Build

```bash
# From project root
docker build -f deploy/docker/Dockerfile.rtmp-server -t registry.kuupo.com/rtmp-server:latest rtmp-server/
```

## Deployment to Kubernetes

### 1. Build and Push Docker Image

```bash
# Make sure you're logged into the registry
docker login registry.kuupo.com

# Build and push
./rtmp-server/build-and-push.sh
```

Or manually:
```bash
cd /home/tuomas/Projects/emberchat-service
docker build -f deploy/docker/Dockerfile.rtmp-server -t registry.kuupo.com/rtmp-server:latest rtmp-server/
docker push registry.kuupo.com/rtmp-server:latest
```

### 2. Deploy to Kubernetes

```bash
export KUBECONFIG=/home/tuomas/Projects/emberchat-service/emberchat.kubeconfig.yaml

# Apply deployment and service
kubectl apply -f deploy/k8s/rtmp-server-deployment.yaml
kubectl apply -f deploy/k8s/rtmp-server-service.yaml
```

### 3. Check Status

```bash
# Check pods
kubectl get pods -l app=rtmp-server

# Check service
kubectl get svc rtmp-server

# View logs
kubectl logs -l app=rtmp-server -f
```

## Testing

Once deployed, you can test the RTMP server using `ffmpeg`:

```bash
# Publish a stream (replace with your service IP/domain)
ffmpeg -re -i input.mp4 -c copy -f flv rtmp://<rtmp-server-service-ip>:1935/live/stream
```

## Configuration

- `RTMP_PORT`: RTMP server port (default: 1935)

## Architecture

The server implements a basic RTMP handshake and accepts connections. In a production environment, you would extend this to:
- Parse RTMP chunks and commands
- Handle stream publishing and playback
- Forward streams to other services
- Store streams to disk or object storage
- Integrate with transcoding services

