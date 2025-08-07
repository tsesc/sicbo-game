# Deployment Guide

## Local Development

### Using Docker Compose (Recommended)

1. Start PostgreSQL database:
```bash
docker-compose up -d postgres
```

2. Copy and configure environment variables:
```bash
cp backend/.env.example backend/.env
```

3. Run the backend service:
```bash
cd backend
make run
```

### Manual Setup

1. Install PostgreSQL locally
2. Create database:
```sql
CREATE DATABASE sicbo;
```

3. Configure `.env` file with database credentials
4. Run the service:
```bash
cd backend
go run cmd/server/main.go
```

## Production Deployment

### Using Docker

1. Build the backend image:
```bash
docker build -f devops/docker/backend.Dockerfile -t sicbo-backend:latest ./backend
```

2. Run with Docker Compose:
```bash
docker-compose -f devops/docker-compose.production.yml up -d
```

### Environment Variables

Production environment variables:

```env
# Server Configuration
SERVER_PORT=8080
ENVIRONMENT=production

# Database Configuration
DATABASE_URL=postgres://user:password@hostname:5432/sicbo?sslmode=require

# Optional: Connection Pool Settings
DB_MAX_CONNECTIONS=100
DB_MAX_IDLE_CONNECTIONS=10
DB_CONNECTION_MAX_LIFETIME=1h
```

### Database Migration

Migrations are handled automatically by Ent on startup. For manual migration:

```go
// Run migrations manually
client, err := ent.Open("postgres", databaseURL)
if err != nil {
    log.Fatal(err)
}
defer client.Close()

// Run migration
if err := client.Schema.Create(context.Background()); err != nil {
    log.Fatal(err)
}
```

### Health Checks

The service provides a health endpoint at `/api/v1/health` for monitoring:

```bash
curl http://localhost:8080/api/v1/health
```

### Monitoring

Recommended monitoring setup:

1. **Application Metrics**
   - Request rate
   - Response time
   - Error rate
   - Active connections

2. **Database Metrics**
   - Connection pool usage
   - Query performance
   - Transaction rate
   - Lock waits

3. **System Metrics**
   - CPU usage
   - Memory usage
   - Disk I/O
   - Network traffic

### Logging

Configure logging level via environment:

```env
LOG_LEVEL=info  # debug, info, warn, error
LOG_FORMAT=json # json, text
```

### Backup Strategy

1. **Database Backup**
```bash
# Full backup
pg_dump -h localhost -U postgres -d sicbo > backup_$(date +%Y%m%d_%H%M%S).sql

# Compressed backup
pg_dump -h localhost -U postgres -d sicbo | gzip > backup_$(date +%Y%m%d_%H%M%S).sql.gz
```

2. **Restore from Backup**
```bash
# From SQL file
psql -h localhost -U postgres -d sicbo < backup.sql

# From compressed file
gunzip -c backup.sql.gz | psql -h localhost -U postgres -d sicbo
```

3. **Automated Backup**
Set up a cron job for regular backups:
```cron
0 2 * * * /usr/bin/pg_dump -h localhost -U postgres -d sicbo | gzip > /backups/sicbo_$(date +\%Y\%m\%d).sql.gz
```

### Security Considerations

1. **Database Security**
   - Use SSL/TLS for database connections
   - Rotate database passwords regularly
   - Limit database user permissions
   - Use connection pooling

2. **API Security**
   - Implement rate limiting
   - Add request validation
   - Use HTTPS in production
   - Configure CORS properly

3. **Environment Variables**
   - Never commit `.env` files
   - Use secrets management service
   - Rotate secrets regularly

### Scaling

#### Horizontal Scaling

1. **Stateless Design**
   - The backend is stateless and can be scaled horizontally
   - Use a load balancer to distribute traffic

2. **Database Connection Pooling**
   - Configure connection pool size based on instance count
   - Consider using PgBouncer for connection pooling

#### Vertical Scaling

1. **Database Optimization**
   - Add appropriate indexes
   - Optimize queries
   - Consider read replicas for heavy read loads

2. **Caching**
   - Implement Redis for caching frequently accessed data
   - Cache bet types and game statistics

### Performance Tuning

1. **Go Runtime**
```env
GOMAXPROCS=4  # Set based on CPU cores
GOGC=100      # Garbage collection target percentage
```

2. **Database Tuning**
```sql
-- PostgreSQL configuration
max_connections = 200
shared_buffers = 256MB
effective_cache_size = 1GB
maintenance_work_mem = 128MB
```

3. **Network Optimization**
   - Enable HTTP/2
   - Use compression
   - Implement CDN for static assets

### Troubleshooting

#### Common Issues

1. **Database Connection Failed**
   - Check PostgreSQL is running
   - Verify connection string
   - Check firewall rules
   - Verify SSL certificates

2. **High Memory Usage**
   - Check for memory leaks
   - Adjust GOGC settings
   - Monitor goroutine count

3. **Slow Response Times**
   - Check database query performance
   - Monitor connection pool
   - Check for N+1 queries
   - Review indexes

#### Debug Mode

Enable debug mode for detailed logging:
```env
DEBUG=true
LOG_LEVEL=debug
GIN_MODE=debug
```

### Rollback Strategy

1. **Database Rollback**
   - Keep migration down scripts
   - Test rollback procedures
   - Maintain backup before deployment

2. **Application Rollback**
   - Use versioned Docker images
   - Implement blue-green deployment
   - Keep previous version ready

### CI/CD Pipeline

Example GitHub Actions workflow:

```yaml
name: Deploy

on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      
      - name: Setup Go
        uses: actions/setup-go@v2
        with:
          go-version: 1.21
      
      - name: Test
        run: |
          cd backend
          go test ./...
      
      - name: Build
        run: |
          cd backend
          go build -o bin/server cmd/server/main.go
      
      - name: Deploy
        run: |
          # Deploy to your server
          # Example: scp, docker push, etc.
```

### Maintenance Mode

Implement maintenance mode for updates:

```go
// Middleware for maintenance mode
func MaintenanceMode() gin.HandlerFunc {
    return func(c *gin.Context) {
        if os.Getenv("MAINTENANCE_MODE") == "true" {
            c.JSON(503, gin.H{
                "error": "Service under maintenance",
            })
            c.Abort()
            return
        }
        c.Next()
    }
}
```