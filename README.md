# Cloud Speed Platform

A comprehensive cloud infrastructure management platform for CDN, DNS, billing, user management, and notification services.

## Project Structure

This monorepo contains multiple microservices and shared components:

### Core Services
- **csm-gateway-console**: Web console gateway service
- **csm-gateway-admin**: Admin gateway service
- **csm-service-user**: User management service
- **csm-service-billing**: Billing and finance service
- **csm-service-notify**: Notification service (SMS, email)
- **csm-service-resource**: Resource management service (CDN, DNS, cloud providers)

### Shared Components
- **csm-common**: Shared utilities, configurations, logging, database connections
- **csm-protocol**: Protocol definitions (gRPC/protobuf)

### Infrastructure
- **k3s**: Kubernetes cluster configuration files

## Technology Stack
- Go (Golang) backend services
- gRPC for inter-service communication
- Kubernetes (k3s) for container orchestration
- Redis for caching and session management
- MySQL/PostgreSQL for relational data
- MinIO/S3-compatible object storage

## Getting Started

### Prerequisites
- Go 1.21+
- Docker
- k3s or Kubernetes cluster
- Redis server
- Database server

### Building
```bash
# Build all services
make build-all

# Or build individual services
cd csm-service-user && go build -o csm-service-user .
```

### Running Locally
```bash
# Start dependencies
docker-compose up -d redis db minio

# Run services
cd csm-service-user && go run main.go
```

## Configuration
Configuration is managed through environment variables and config files in `csm-common/csm_cfg`.

## Contributing
Please read our contribution guidelines before submitting pull requests.

## License
MIT License