# RTMP Server Deployment Guide

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Local Deployment](#local-deployment)
3. [Docker Deployment](#docker-deployment)
4. [Kubernetes Deployment](#kubernetes-deployment)
5. [Production Considerations](#production-considerations)
6. [Monitoring Setup](#monitoring-setup)
7. [Troubleshooting](#troubleshooting)

## Prerequisites

### Required

- Go 1.25+ (for local development)
- Docker (for containerized deployment)
- kubectl (for Kubernetes deployment)
- Kubernetes cluster access (for K8s deployment)

### Optional

- Prometheus (for metrics collection)
- Grafana (for metrics visualization)

## Local Deployment

### Building from Source

```bash
# Clone or navigate to the project
cd rtmp-server

# Install dependencies
make deps

# Build the binary
make build

# Run the server
make run
```

The server will start on:
- RTMP: `localhost:1935`
- Metrics: `http://localhost:9090`

### Custom Configuration

```bash
# Set custom ports
export RTMP_PORT=1935
export METRICS_PORT=9090

# Run
./rtmp-server
```

## Docker Deployment

### Building the Docker Image

```bash
# From project root
make docker-build

# Or manually
docker build -f deploy/docker/Dockerfile.rtmp-server -t rtmp-server:latest rtmp-server/
```

### Running with Docker

```bash
# Run container
docker run -d \
  --name rtmp-server \
  -p 1935:1935 \
  -p 9090:9090 \
  rtmp-server:latest

# View logs
docker logs -f rtmp-server

# Stop container
docker stop rtmp-server
docker rm rtmp-server
```

### Docker Compose

Create a `docker-compose.yml`:

```yaml
version: '3.8'

services:
  rtmp-server:
    build:
      context: .
      dockerfile: deploy/docker/Dockerfile.rtmp-server
    ports:
      - "1935:1935"
      - "9090:9090"
    environment:
      - RTMP_PORT=1935
      - METRICS_PORT=9090
    restart: unless-stopped
```

Run with:
```bash
docker-compose up -d
```

## Kubernetes Deployment

### Quick Deploy

```bash
# Build and push image
make docker-push

# Deploy to Kubernetes
make deploy

# Check status
make status

# View logs
make logs
```

### Manual Deployment

#### 1. Build and Push Image

```bash
# Build
docker build -f deploy/docker/Dockerfile.rtmp-server -t registry.kuupo.com/rtmp-server:latest rtmp-server/

# Push
docker push registry.kuupo.com/rtmp-server:latest
```

#### 2. Deploy to Kubernetes

```bash
# Set kubeconfig
export KUBECONFIG=/path/to/emberchat.kubeconfig.yaml

# Apply deployment
kubectl apply -f deploy/k8s/rtmp-server-deployment.yaml

# Apply service
kubectl apply -f deploy/k8s/rtmp-server-service.yaml
```

#### 3. Verify Deployment

```bash
# Check pods
kubectl get pods -l app=rtmp-server

# Check service
kubectl get svc rtmp-server

# Check logs
kubectl logs -l app=rtmp-server -f
```

### Port Forwarding

Access the server locally:

```bash
# RTMP port
kubectl port-forward svc/rtmp-server 1935:1935

# Metrics port
kubectl port-forward svc/rtmp-server 9090:9090
# Then access: http://localhost:9090/stats
```

Or use Makefile:
```bash
make port-forward      # RTMP on 1935
make metrics-forward   # Metrics on 9090
```

## Production Considerations

### Resource Limits

The default Kubernetes deployment includes resource limits:

```yaml
resources:
  requests:
    memory: "64Mi"
    cpu: "100m"
  limits:
    memory: "256Mi"
    cpu: "500m"
```

Adjust based on your workload:
- **Low traffic**: 64Mi memory, 100m CPU
- **Medium traffic**: 128Mi memory, 200m CPU
- **High traffic**: 256Mi+ memory, 500m+ CPU

### Scaling

#### Horizontal Scaling

```bash
# Scale deployment
kubectl scale deployment rtmp-server --replicas=3

# Or edit deployment
kubectl edit deployment rtmp-server
# Set replicas: 3
```

#### Vertical Scaling

Edit the deployment to increase resource limits:

```yaml
resources:
  requests:
    memory: "256Mi"
    cpu: "500m"
  limits:
    memory: "512Mi"
    cpu: "1000m"
```

### High Availability

For high availability:

1. **Multiple Replicas**: Deploy 3+ replicas
2. **Pod Disruption Budget**: Create PDB to ensure minimum availability
3. **Health Checks**: Ensure liveness/readiness probes are configured
4. **Load Balancer**: Use LoadBalancer or Ingress for external access

### Security

1. **Network Policies**: Restrict network access
2. **TLS**: Add TLS termination (via Ingress or sidecar)
3. **Authentication**: Implement connection-level authentication
4. **Resource Limits**: Prevent resource exhaustion attacks

## Monitoring Setup

### Prometheus Scraping

Add to Prometheus configuration:

```yaml
scrape_configs:
  - job_name: 'rtmp-server'
    kubernetes_sd_configs:
      - role: pod
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_label_app]
        action: keep
        regex: rtmp-server
    metrics_path: '/metrics'
    scrape_interval: 15s
```

### Grafana Dashboard

Create dashboards using the metrics:
- Connection metrics
- Throughput metrics
- Go runtime metrics
- Error rates

### Alerting Rules

Example Prometheus alerting rules:

```yaml
groups:
  - name: rtmp_server
    rules:
      - alert: RTMPServerDown
        expr: up{job="rtmp-server"} == 0
        for: 1m
        annotations:
          summary: "RTMP server is down"
      
      - alert: HighErrorRate
        expr: rate(rtmp_errors_total[5m]) > 10
        for: 5m
        annotations:
          summary: "High error rate on RTMP server"
      
      - alert: HighMemoryUsage
        expr: go_memstats_heap_inuse_bytes / go_memstats_heap_sys_bytes > 0.9
        for: 5m
        annotations:
          summary: "High memory usage on RTMP server"
```

## Troubleshooting

### Connection Issues

**Problem:** Clients cannot connect

**Solutions:**
1. Check if port 1935 is open and accessible
2. Verify firewall rules
3. Check Kubernetes service configuration
4. Review pod logs: `kubectl logs -l app=rtmp-server`

### High Memory Usage

**Problem:** Server using too much memory

**Solutions:**
1. Check active connection count: `rtmp_connections_active`
2. Review Go runtime metrics: `go_memstats_*`
3. Increase memory limits if needed
4. Check for memory leaks in logs

### Handshake Failures

**Problem:** High handshake failure rate

**Solutions:**
1. Check `rtmp_handshakes_failed_total` metric
2. Review error logs
3. Verify client RTMP version compatibility
4. Check network connectivity

### Metrics Not Available

**Problem:** Cannot access `/metrics` or `/stats`

**Solutions:**
1. Verify metrics port is exposed (9090)
2. Check service configuration
3. Verify port forwarding if accessing locally
4. Check pod logs for HTTP server errors

### Performance Issues

**Problem:** Slow performance or high latency

**Solutions:**
1. Check throughput metrics: `rtmp_throughput_*`
2. Review Go runtime metrics: `go_goroutines`, `go_memstats_gc_*`
3. Increase CPU limits if CPU-bound
4. Check network bandwidth
5. Review connection count vs. resources

### Pod Not Starting

**Problem:** Pod in CrashLoopBackOff or Error state

**Solutions:**
1. Check pod logs: `kubectl logs <pod-name>`
2. Check pod events: `kubectl describe pod <pod-name>`
3. Verify image exists: `kubectl describe pod <pod-name> | grep Image`
4. Check resource limits
5. Verify health check configuration

## Backup and Recovery

### Configuration Backup

Backup Kubernetes manifests:
```bash
kubectl get deployment rtmp-server -o yaml > rtmp-server-deployment-backup.yaml
kubectl get svc rtmp-server -o yaml > rtmp-server-service-backup.yaml
```

### Disaster Recovery

1. Restore from backup manifests
2. Rebuild and push Docker image
3. Apply manifests: `kubectl apply -f *.yaml`
4. Verify deployment: `kubectl get pods -l app=rtmp-server`

## Maintenance

### Updating the Server

```bash
# Build new image
make docker-build

# Push to registry
make docker-push

# Restart deployment
make restart

# Or rolling update
kubectl set image deployment/rtmp-server rtmp-server=registry.kuupo.com/rtmp-server:latest
kubectl rollout status deployment/rtmp-server
```

### Log Rotation

Configure log rotation in Kubernetes or use a logging solution like:
- Fluentd
- Fluent Bit
- Loki

### Health Monitoring

Regular health checks:
```bash
# Check health endpoint
curl http://localhost:9090/healthz

# Check metrics
curl http://localhost:9090/metrics | head -20

# Check dashboard
open http://localhost:9090/stats
```





