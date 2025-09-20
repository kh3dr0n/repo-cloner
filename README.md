# Git Repository Backup Service

A Go service that automatically backs up public Git repositories. The service provides a REST API to manage repositories and automatically refreshes them every 8 hours.

![Screenshot](screenshot.jpg)

## Features

- Add/remove public Git repositories for backup
- Automatic background refresh every 8 hours
- Download repositories as ZIP or TAR archives
- RESTful API for repository management
- Docker support with persistent storage
- No authentication required (public repos only)

## Quick Start

### Using Docker Compose (Recommended)

```bash
# Build and start the service (with web UI)
docker-compose up -d

# Check if service is running
curl http://localhost:8080/health

# Access the web UI at http://localhost:8080
```

### Development Mode

```bash
# Run backend and frontend separately for development
docker-compose -f docker-compose.dev.yml up -d

# Backend API: http://localhost:8080
# Frontend UI: http://localhost:3000
```

### Manual Build and Run

```bash
# Install dependencies
go mod tidy

# Run the service
go run main.go

# Or build and run
go build -o repo-cloner
./repo-cloner
```

## Usage

### Web UI (Recommended)

Access the web interface at http://localhost:8080 to:
- Add repositories with a simple form
- View all repositories with status indicators
- Download archives with one click
- Trigger manual backups
- Remove repositories

### API Usage

### Add a repository
```bash
curl -X POST http://localhost:8080/api/v1/repos \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://github.com/gin-gonic/gin.git",
    "name": "gin-framework"
  }'
```

### List all repositories
```bash
curl http://localhost:8080/api/v1/repos
```

### Download a repository as ZIP
```bash
curl -O -J http://localhost:8080/api/v1/repos/{id}/download/zip
```

## Configuration

Environment variables:
- `PORT`: Server port (default: 8080)
- `BACKUP_DIR`: Directory for storing backups (default: ./backups)

## API Documentation

See [API.md](API.md) for complete API documentation.

## File Structure

```
backups/
├── metadata.json          # Repository metadata
├── repos/                 # Git repositories
│   ├── {repo-id}/        # Repository clone
└── archives/             # Generated archives
    ├── repo.zip
    └── repo.tar.gz
```

## Docker Volumes

The service uses `/data/backups` inside the container. Mount a volume to persist data:

```bash
docker run -v $(pwd)/backups:/data/backups -p 8080:8080 repo-cloner
```