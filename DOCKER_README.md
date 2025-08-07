# Docker Deployment Guide

This guide explains how to deploy the Sic Bo game using Docker containers.

## Architecture

The application consists of three main services:

- **Frontend**: Vue.js application served by Nginx
- **Backend**: Go API server with Gin framework
- **Database**: PostgreSQL database

## Prerequisites

- Docker Engine 20.10+
- Docker Compose 2.0+
- At least 2GB of available RAM
- Ports 80, 8080, and 5432 available

## Quick Start

### Development Environment

For development, you only need the database running in Docker:

```bash
# Start PostgreSQL for development
./docker-scripts.sh dev-start

# Run backend locally
cd backend
go run cmd/server/main.go

# Run frontend locally (in another terminal)
cd frontend
npm run dev
```

### Production Environment

For production deployment with all services in Docker:

```bash
# Build all images
./docker-scripts.sh prod-build

# Start all services
./docker-scripts.sh prod-start

# Check service health
./docker-scripts.sh health

# View logs
./docker-scripts.sh prod-logs

# Stop services
./docker-scripts.sh prod-stop
```

## Manual Docker Commands

### Development

```bash
# Start only PostgreSQL
docker-compose -f docker-compose.dev.yml up -d

# Stop development services
docker-compose -f docker-compose.dev.yml down
```

### Production

```bash
# Build images
docker-compose build

# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Rebuild and restart
docker-compose up -d --build
```

## Service Configuration

### Database (PostgreSQL)

- **Image**: postgres:15-alpine
- **Port**: 5432
- **Database**: sicbo
- **Username**: sicbo_user
- **Password**: sicbo_password
- **Volume**: postgres_data (persistent storage)

### Backend (Go API)

- **Port**: 8080
- **Health Check**: `/api/v1/health`
- **Environment Variables**:
  - `DB_HOST=postgres`
  - `DB_PORT=5432`
  - `DB_USER=sicbo_user`
  - `DB_PASSWORD=sicbo_password`
  - `DB_NAME=sicbo`
  - `DB_SSL_MODE=disable`
  - `GIN_MODE=release`

### Frontend (Vue.js + Nginx)

- **Port**: 80
- **Features**:
  - Static file serving
  - Client-side routing support
  - API proxy to backend
  - Gzip compression
  - Security headers
  - Static asset caching

## Networking

All services communicate through the `sicbo-network` Docker network:

- Frontend → Backend: `http://backend:8080`
- Backend → Database: `postgres://sicbo_user:sicbo_password@postgres:5432/sicbo`
- External access:
  - Frontend: http://localhost
  - Backend API: http://localhost:8080
  - Database: localhost:5432

## Volume Management

### Development
- `postgres_dev_data`: PostgreSQL data for development

### Production
- `postgres_data`: PostgreSQL data for production

### Backup Database

```bash
# Create backup
docker exec sicbo-postgres pg_dump -U sicbo_user sicbo > backup.sql

# Restore backup
docker exec -i sicbo-postgres psql -U sicbo_user sicbo < backup.sql
```

## Environment Variables

### Backend Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | 8080 |
| `DB_HOST` | Database host | localhost |
| `DB_PORT` | Database port | 5432 |
| `DB_USER` | Database user | postgres |
| `DB_PASSWORD` | Database password | postgres |
| `DB_NAME` | Database name | sicbo |
| `DB_SSL_MODE` | SSL mode | disable |
| `GIN_MODE` | Gin mode | release |

### Custom Environment File

Create `.env` file in the backend directory:

```bash
# Backend .env
PORT=8080
DB_HOST=localhost
DB_USER=sicbo_user
DB_PASSWORD=sicbo_password
DB_NAME=sicbo
DB_SSL_MODE=disable
GIN_MODE=release
```

## Health Checks

All services include health checks:

- **PostgreSQL**: `pg_isready` command
- **Backend**: HTTP GET `/api/v1/health`
- **Frontend**: HTTP GET `/`

Check health manually:

```bash
# Backend health
curl http://localhost:8080/api/v1/health

# Frontend health
curl http://localhost:80
```

## Troubleshooting

### Common Issues

1. **Port conflicts**
   ```bash
   # Check what's using the ports
   lsof -i :80
   lsof -i :8080
   lsof -i :5432
   ```

2. **Database connection issues**
   ```bash
   # Check PostgreSQL logs
   docker logs sicbo-postgres
   
   # Test database connection
   docker exec -it sicbo-postgres psql -U sicbo_user -d sicbo
   ```

3. **Backend startup issues**
   ```bash
   # Check backend logs
   docker logs sicbo-backend
   
   # Check if database is ready
   docker exec sicbo-postgres pg_isready -U sicbo_user
   ```

4. **Frontend not loading**
   ```bash
   # Check frontend logs
   docker logs sicbo-frontend
   
   # Check Nginx configuration
   docker exec sicbo-frontend nginx -t
   ```

### Reset Everything

```bash
# Complete cleanup
./docker-scripts.sh cleanup

# Or manually
docker-compose down -v
docker-compose -f docker-compose.dev.yml down -v
docker system prune -f
```

## Performance Optimization

### Production Optimization

1. **Database**
   - Increase `shared_buffers` and `effective_cache_size`
   - Enable connection pooling

2. **Backend**
   - Set `GIN_MODE=release`
   - Use multi-stage Docker build
   - Enable Go binary optimization

3. **Frontend**
   - Nginx gzip compression enabled
   - Static asset caching (1 year)
   - Security headers configured

### Scaling

For production scaling:

```bash
# Scale backend instances
docker-compose up -d --scale backend=3

# Use external load balancer
# Configure nginx upstream for backend instances
```

## Security Considerations

1. **Database**
   - Change default passwords
   - Restrict network access
   - Enable SSL in production

2. **Backend**
   - Use environment variables for secrets
   - Enable CORS properly
   - Add rate limiting

3. **Frontend**
   - Security headers enabled
   - Content Security Policy
   - HTTPS in production

## Monitoring

Add monitoring services:

```yaml
# Add to docker-compose.yml
  prometheus:
    image: prom/prometheus
    ports:
      - "9090:9090"
  
  grafana:
    image: grafana/grafana
    ports:
      - "3000:3000"
```

## Deployment Checklist

- [ ] Docker and Docker Compose installed
- [ ] Ports 80, 8080, 5432 available
- [ ] Environment variables configured
- [ ] Database passwords changed
- [ ] SSL certificates configured (production)
- [ ] Backup strategy implemented
- [ ] Monitoring setup
- [ ] Health checks working
- [ ] Load testing completed