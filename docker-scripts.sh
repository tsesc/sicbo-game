#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}=== $1 ===${NC}"
}

# Development environment
dev_start() {
    print_header "Starting Development Environment"
    print_status "Starting PostgreSQL database..."
    docker-compose -f docker-compose.dev.yml up -d
    
    print_status "Waiting for database to be ready..."
    sleep 5
    
    print_status "Database is ready!"
    print_status "You can now run the backend with: cd backend && go run cmd/server/main.go"
    print_status "You can now run the frontend with: cd frontend && npm run dev"
    print_status "Database URL: postgres://sicbo_user:sicbo_password@localhost:5432/sicbo?sslmode=disable"
}

dev_stop() {
    print_header "Stopping Development Environment"
    docker-compose -f docker-compose.dev.yml down
    print_status "Development environment stopped"
}

# Production environment
prod_build() {
    print_header "Building Production Images"
    docker-compose build
    print_status "Production images built successfully"
}

prod_start() {
    print_header "Starting Production Environment"
    docker-compose up -d
    
    print_status "Waiting for services to be ready..."
    sleep 10
    
    print_status "Production environment started!"
    print_status "Frontend: http://localhost"
    print_status "Backend API: http://localhost:8080/api/v1"
    print_status "Database: localhost:5432"
}

prod_stop() {
    print_header "Stopping Production Environment"
    docker-compose down
    print_status "Production environment stopped"
}

prod_logs() {
    print_header "Production Logs"
    docker-compose logs -f
}

# Health check
health_check() {
    print_header "Health Check"
    
    echo "Checking PostgreSQL..."
    if curl -f http://localhost:5432 > /dev/null 2>&1; then
        print_status "✓ PostgreSQL is running"
    else
        print_warning "✗ PostgreSQL may not be accessible"
    fi
    
    echo "Checking Backend API..."
    if curl -f http://localhost:8080/api/v1/health > /dev/null 2>&1; then
        print_status "✓ Backend API is healthy"
    else
        print_warning "✗ Backend API is not responding"
    fi
    
    echo "Checking Frontend..."
    if curl -f http://localhost:80 > /dev/null 2>&1; then
        print_status "✓ Frontend is accessible"
    else
        print_warning "✗ Frontend is not accessible"
    fi
}

# Cleanup
cleanup() {
    print_header "Cleanup"
    print_warning "This will remove all containers, volumes, and networks"
    read -p "Are you sure? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        docker-compose -f docker-compose.dev.yml down -v
        docker-compose down -v
        docker system prune -f
        print_status "Cleanup completed"
    else
        print_status "Cleanup cancelled"
    fi
}

# Usage information
usage() {
    echo "Docker Management Script for Sic Bo Game"
    echo
    echo "Usage: $0 [command]"
    echo
    echo "Development Commands:"
    echo "  dev-start    Start development environment (PostgreSQL only)"
    echo "  dev-stop     Stop development environment"
    echo
    echo "Production Commands:"
    echo "  prod-build   Build production Docker images"
    echo "  prod-start   Start production environment (all services)"
    echo "  prod-stop    Stop production environment"
    echo "  prod-logs    View production logs"
    echo
    echo "Utility Commands:"
    echo "  health       Check service health"
    echo "  cleanup      Remove all containers and volumes"
    echo "  help         Show this help message"
}

# Main script logic
case "$1" in
    "dev-start")
        dev_start
        ;;
    "dev-stop")
        dev_stop
        ;;
    "prod-build")
        prod_build
        ;;
    "prod-start")
        prod_start
        ;;
    "prod-stop")
        prod_stop
        ;;
    "prod-logs")
        prod_logs
        ;;
    "health")
        health_check
        ;;
    "cleanup")
        cleanup
        ;;
    "help"|*)
        usage
        ;;
esac