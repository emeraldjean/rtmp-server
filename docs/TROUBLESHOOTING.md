# RTMP Server Troubleshooting Guide

## Common Issues and Solutions

### Connection Issues

#### Problem: Clients Cannot Connect

**Symptoms:**
- Connection timeout
- "Connection refused" errors
- No response from server

**Diagnosis:**
```bash
# Check if server is running
curl http://localhost:9090/healthz

# Check if port is listening
netstat -tuln | grep 1935
# Or
ss -tuln | grep 1935

# Check Kubernetes service
kubectl get svc rtmp-server
```

**Solutions:**
1. Verify server is running: `make status` or `kubectl get pods`
2. Check firewall rules
3. Verify port configuration: `echo $RTMP_PORT`
4. Check service configuration in Kubernetes
5. Review pod logs: `kubectl logs -l app=rtmp-server`

#### Problem: Connection Drops Immediately

**Symptoms:**
- Connection established but closes immediately
- Handshake fails

**Diagnosis:**
```bash
# Check handshake metrics
curl http://localhost:9090/metrics | grep handshake

# Check error metrics
curl http://localhost:9090/metrics | grep errors
```

**Solutions:**
1. Check handshake failure rate in metrics
2. Verify client RTMP version compatibility
3. Review error logs for specific error messages
4. Check network connectivity and latency

### Performance Issues

#### Problem: High Memory Usage

**Symptoms:**
- Memory usage continuously increasing
- Pods being OOMKilled
- Slow performance

**Diagnosis:**
```bash
# Check memory metrics
curl http://localhost:9090/metrics | grep memstats

# Check active connections
curl http://localhost:9090/metrics | grep connections_active

# Check Go runtime
curl http://localhost:9090/stats
```

**Solutions:**
1. Check for connection leaks (active connections not closing)
2. Review Go runtime metrics for memory leaks
3. Increase memory limits if legitimate usage
4. Check for goroutine leaks
5. Review buffer sizes and allocations

#### Problem: High CPU Usage

**Symptoms:**
- CPU usage at 100%
- Slow response times
- High latency

**Diagnosis:**
```bash
# Check CPU usage
kubectl top pod -l app=rtmp-server

# Check goroutine count
curl http://localhost:9090/metrics | grep goroutines

# Profile CPU
go tool pprof http://localhost:6060/debug/pprof/profile
```

**Solutions:**
1. Check number of active connections
2. Review throughput metrics
3. Optimize hot paths in code
4. Increase CPU limits if needed
5. Consider horizontal scaling

#### Problem: Low Throughput

**Symptoms:**
- Slow data transfer
- Low bytes/second metrics
- Buffering issues

**Diagnosis:**
```bash
# Check throughput metrics
curl http://localhost:9090/metrics | grep throughput

# Check packet counts
curl http://localhost:9090/metrics | grep packets
```

**Solutions:**
1. Check network bandwidth
2. Review connection count vs. resources
3. Check for bottlenecks in processing
4. Verify buffer sizes are appropriate
5. Check for rate limiting

### Metrics and Monitoring Issues

#### Problem: Metrics Not Available

**Symptoms:**
- Cannot access `/metrics` endpoint
- Dashboard not loading
- Prometheus scraping fails

**Diagnosis:**
```bash
# Check if metrics port is accessible
curl http://localhost:9090/metrics

# Check service configuration
kubectl get svc rtmp-server -o yaml

# Check pod logs
kubectl logs -l app=rtmp-server | grep metrics
```

**Solutions:**
1. Verify metrics port is exposed (9090)
2. Check service port mapping
3. Verify port forwarding if accessing locally
4. Check firewall rules
5. Review pod logs for HTTP server errors

#### Problem: Metrics Show Zero Values

**Symptoms:**
- All metrics showing 0
- No activity recorded

**Diagnosis:**
```bash
# Check if server is receiving connections
curl http://localhost:9090/metrics | grep connections_total

# Check logs for activity
kubectl logs -l app=rtmp-server -f
```

**Solutions:**
1. Verify server is receiving connections
2. Check if metrics are being updated in code
3. Verify Prometheus client is initialized
4. Check for metric registration errors

### Kubernetes Issues

#### Problem: Pod Not Starting

**Symptoms:**
- Pod in `CrashLoopBackOff` state
- Pod in `Error` state
- Pod not becoming `Ready`

**Diagnosis:**
```bash
# Check pod status
kubectl get pods -l app=rtmp-server

# Check pod events
kubectl describe pod <pod-name>

# Check pod logs
kubectl logs <pod-name>
```

**Solutions:**
1. Review pod logs for errors
2. Check image pull errors
3. Verify resource limits are sufficient
4. Check health probe configuration
5. Verify environment variables

#### Problem: Service Not Accessible

**Symptoms:**
- Cannot connect via service name
- Port forwarding works but service doesn't

**Diagnosis:**
```bash
# Check service
kubectl get svc rtmp-server

# Check endpoints
kubectl get endpoints rtmp-server

# Check service selector
kubectl get svc rtmp-server -o yaml | grep selector
```

**Solutions:**
1. Verify service selector matches pod labels
2. Check endpoints are populated
3. Verify port mapping is correct
4. Check network policies
5. Verify service type (ClusterIP vs LoadBalancer)

#### Problem: Image Pull Errors

**Symptoms:**
- `ErrImagePull` or `ImagePullBackOff`
- Image not found errors

**Diagnosis:**
```bash
# Check pod events
kubectl describe pod <pod-name> | grep -A 10 Events

# Check image name
kubectl get deployment rtmp-server -o yaml | grep image
```

**Solutions:**
1. Verify image exists in registry
2. Check image pull secrets if private registry
3. Verify image name and tag
4. Check registry authentication
5. Try pulling image manually: `docker pull <image>`

### Handshake Issues

#### Problem: High Handshake Failure Rate

**Symptoms:**
- Many failed handshakes
- Low success rate

**Diagnosis:**
```bash
# Check handshake metrics
curl http://localhost:9090/metrics | grep handshake

# Calculate success rate
# handshakes_successful / handshakes_total
```

**Solutions:**
1. Check client RTMP version compatibility
2. Review network connectivity
3. Check for timeout issues
4. Verify handshake implementation
5. Review error logs for specific failures

### Error Tracking

#### Problem: High Error Rate

**Symptoms:**
- Many errors in metrics
- Error rate alerts firing

**Diagnosis:**
```bash
# Check error metrics
curl http://localhost:9090/metrics | grep errors_total

# Check logs
kubectl logs -l app=rtmp-server | grep -i error
```

**Solutions:**
1. Identify error types from metrics
2. Review logs for error details
3. Check for network issues
4. Verify client compatibility
5. Review error handling code

## Debugging Commands

### Quick Health Check

```bash
# Server health
curl http://localhost:9090/healthz

# Metrics summary
curl http://localhost:9090/metrics | head -50

# Dashboard
open http://localhost:9090/stats
```

### Kubernetes Debugging

```bash
# Pod status
kubectl get pods -l app=rtmp-server -o wide

# Pod logs
kubectl logs -l app=rtmp-server --tail=100

# Pod events
kubectl describe pod <pod-name>

# Service endpoints
kubectl get endpoints rtmp-server

# Resource usage
kubectl top pod -l app=rtmp-server
```

### Network Debugging

```bash
# Test RTMP connection
ffmpeg -re -i test.mp4 -c copy -f flv rtmp://localhost:1935/live/test

# Test with telnet
telnet localhost 1935

# Check port listening
netstat -tuln | grep 1935
```

### Metrics Analysis

```bash
# All metrics
curl -s http://localhost:9090/metrics

# Connection metrics
curl -s http://localhost:9090/metrics | grep rtmp_connections

# Throughput metrics
curl -s http://localhost:9090/metrics | grep throughput

# Go runtime
curl -s http://localhost:9090/metrics | grep go_
```

## Performance Tuning

### Memory Optimization

1. **Reduce buffer sizes** if memory constrained
2. **Limit connection count** if needed
3. **Tune GC parameters** (GOGC environment variable)
4. **Monitor memory metrics** regularly

### CPU Optimization

1. **Optimize hot paths** in code
2. **Reduce goroutine overhead**
3. **Batch operations** where possible
4. **Use connection pooling** if applicable

### Network Optimization

1. **Tune TCP parameters** if needed
2. **Optimize buffer sizes**
3. **Consider connection limits**
4. **Monitor network metrics**

## Getting Help

### Logs

Always check logs first:
```bash
# Kubernetes logs
kubectl logs -l app=rtmp-server -f

# Docker logs
docker logs rtmp-server -f
```

### Metrics

Check metrics dashboard:
```bash
# Open dashboard
open http://localhost:9090/stats

# Or port forward
kubectl port-forward svc/rtmp-server 9090:9090
```

### Documentation

Refer to:
- [Architecture Documentation](ARCHITECTURE.md)
- [API Documentation](API.md)
- [Deployment Guide](DEPLOYMENT.md)
- [Development Guide](DEVELOPMENT.md)

### Reporting Issues

When reporting issues, include:
1. Server version
2. Environment (local, Docker, Kubernetes)
3. Error messages and logs
4. Metrics at time of issue
5. Steps to reproduce
6. Expected vs. actual behavior





