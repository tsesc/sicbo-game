#!/bin/bash

# Sic Bo Game Startup Script

echo "Starting Sic Bo Game Services..."

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# Start PostgreSQL
echo "Starting PostgreSQL database..."
docker-compose up -d postgres

# Wait for PostgreSQL to be ready
echo "Waiting for PostgreSQL to be ready..."
sleep 5

# Check if .env file exists in backend
if [ ! -f backend/.env ]; then
    echo "Creating .env file from example..."
    cp backend/.env.example backend/.env
fi

# Start backend service
echo "Starting backend service..."
cd backend
go run cmd/server/main.go &
BACKEND_PID=$!
cd ..

echo "============================================"
echo "Sic Bo Game Services Started!"
echo "============================================"
echo "Backend API: http://localhost:8080"
echo "Health Check: http://localhost:8080/api/v1/health"
echo "PostgreSQL: localhost:5432"
echo ""
echo "Press Ctrl+C to stop all services"
echo "============================================"

# Wait for interrupt
trap "echo 'Stopping services...'; kill $BACKEND_PID; docker-compose down; exit" INT
wait $BACKEND_PID