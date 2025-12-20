# RTMP Server Makefile
# 
# This Makefile provides common commands for building, running, and deploying
# the RTMP server.

# Go command - can be overridden with GO=path/to/go make build
# Example: GO=/usr/local/go/bin/go make build
GO ?= go

.PHONY: help build run clean test deps docker-build docker-push docker-deploy deploy restart logs status port-forward metrics-forward

# Default target - show help menu
help:
	@echo "RTMP Server - Available Commands:"
	@echo ""
	@echo "Development:"
	@echo "  make build          - Build the RTMP server binary locally"
	@echo "  make run            - Run the RTMP server locally (port 1935)"
	@echo "  make test           - Run tests"
	@echo "  make deps           - Download and tidy Go dependencies"
	@echo "  make clean          - Remove build artifacts and binary"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build   - Build Docker image (registry.kuupo.com/rtmp-server:latest)"
	@echo "  make docker-push    - Push Docker image to registry"
	@echo "  make docker-deploy  - Build, push, and deploy to Kubernetes"
	@echo ""
	@echo "Kubernetes:"
	@echo "  make deploy         - Deploy to Kubernetes (using kubeconfig)"
	@echo "  make restart        - Restart the RTMP server deployment"
	@echo "  make logs           - Show RTMP server logs (follow mode)"
	@echo "  make status         - Show deployment status"
	@echo "  make port-forward   - Port forward RTMP server to localhost:1935"
	@echo "  make metrics-forward - Port forward metrics to localhost:9090"
	@echo ""
	@echo "Examples:"
	@echo "  make build && make run              - Build and run locally"
	@echo "  make docker-deploy                  - Full Docker build and deploy"
	@echo "  make deploy && make port-forward    - Deploy and access locally"
	@echo ""

# Build the RTMP server binary locally
build: deps
	@echo "Building RTMP server..."
	@$(GO) build -o rtmp-server ./cmd/rtmp-server
	@echo "✓ Build complete: ./rtmp-server"

# Run the RTMP server locally
run: build
	@echo "Starting RTMP server on port 1935..."
	@echo "Press Ctrl+C to stop"
	@./rtmp-server

# Run tests
test: deps
	@echo "Running tests..."
	@$(GO) test ./...

# Download and tidy Go dependencies
deps:
	@echo "Downloading dependencies..."
	@$(GO) mod download
	@$(GO) mod tidy
	@echo "✓ Dependencies updated"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f rtmp-server
	@echo "✓ Clean complete"

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@cd .. && docker build -f deploy/docker/Dockerfile.rtmp-server -t registry.kuupo.com/rtmp-server:latest rtmp-server/
	@echo "✓ Docker image built: registry.kuupo.com/rtmp-server:latest"

# Push Docker image to registry
docker-push: docker-build
	@echo "Pushing Docker image to registry..."
	@cd .. && docker push registry.kuupo.com/rtmp-server:latest
	@echo "✓ Docker image pushed"

# Deploy to Kubernetes (apply manifests)
deploy:
	@echo "Deploying RTMP server to Kubernetes..."
	@if [ -z "$$KUBECONFIG" ]; then \
		export KUBECONFIG=../emberchat.kubeconfig.yaml; \
	fi
	@cd .. && kubectl apply -f deploy/k8s/rtmp-server-deployment.yaml
	@cd .. && kubectl apply -f deploy/k8s/rtmp-server-service.yaml
	@echo "✓ Deployment complete"
	@echo ""
	@echo "Waiting for pod to be ready..."
	@sleep 3
	@cd .. && kubectl get pods -l app=rtmp-server

# Restart the deployment
restart:
	@echo "Restarting RTMP server deployment..."
	@if [ -z "$$KUBECONFIG" ]; then \
		export KUBECONFIG=../emberchat.kubeconfig.yaml; \
	fi
	@cd .. && kubectl rollout restart deployment/rtmp-server
	@echo "✓ Restart initiated"
	@echo "Waiting for rollout to complete..."
	@cd .. && kubectl rollout status deployment/rtmp-server --timeout=60s

# Show logs (follow mode)
logs:
	@if [ -z "$$KUBECONFIG" ]; then \
		export KUBECONFIG=../emberchat.kubeconfig.yaml; \
	fi
	@echo "Showing RTMP server logs (Ctrl+C to exit)..."
	@cd .. && kubectl logs -f -l app=rtmp-server

# Show deployment status
status:
	@if [ -z "$$KUBECONFIG" ]; then \
		export KUBECONFIG=../emberchat.kubeconfig.yaml; \
	fi
	@echo "=== RTMP Server Status ==="
	@cd .. && kubectl get pods -l app=rtmp-server
	@echo ""
	@echo "=== Service ==="
	@cd .. && kubectl get svc rtmp-server
	@echo ""
	@echo "=== Deployment ==="
	@cd .. && kubectl get deployment rtmp-server

# Port forward RTMP server to localhost
port-forward:
	@if [ -z "$$KUBECONFIG" ]; then \
		export KUBECONFIG=../emberchat.kubeconfig.yaml; \
	fi
	@echo "Port forwarding RTMP server to localhost:1935..."
	@echo "Press Ctrl+C to stop"
	@cd .. && kubectl port-forward svc/rtmp-server 1935:1935

# Port forward metrics server to localhost
metrics-forward:
	@if [ -z "$$KUBECONFIG" ]; then \
		export KUBECONFIG=../emberchat.kubeconfig.yaml; \
	fi
	@echo "Port forwarding metrics server to localhost:9090..."
	@echo "Access dashboard at: http://localhost:9090/stats"
	@echo "Access Prometheus metrics at: http://localhost:9090/metrics"
	@echo "Press Ctrl+C to stop"
	@cd .. && kubectl port-forward svc/rtmp-server 9090:9090

# Full Docker workflow: build, push, and deploy
docker-deploy: docker-push deploy
	@echo ""
	@echo "✓ Docker build, push, and deploy complete!"
	@echo ""
	@echo "RTMP server is available at:"
	@echo "  - Within cluster: rtmp-server:1935"
	@echo "  - Port forward: make port-forward (then use localhost:1935)"
	@echo ""

