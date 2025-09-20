# Git Repository Backup Service API Documentation

## Overview

This service provides a REST API for backing up public Git repositories. It automatically clones repositories, keeps them updated every 8 hours, and allows downloading archives in ZIP or TAR format.

**Base URL:** `http://localhost:8080/api/v1`

## Authentication

No authentication required - service only works with public repositories.

## Endpoints

### Health Check

**GET** `/health`

Check if the service is running.

**Response:**
```json
{
  "status": "healthy",
  "service": "repo-cloner"
}
```

### List Repositories

**GET** `/api/v1/repos`

Get a list of all tracked repositories.

**Response:**
```json
{
  "repositories": [
    {
      "id": "abc123",
      "url": "https://github.com/user/repo.git",
      "name": "repo",
      "description": "Sample repository",
      "last_backup": "2023-10-15T10:30:00Z",
      "status": "ready"
    }
  ]
}
```

**Status Values:**
- `pending`: Repository added but not yet cloned
- `cloning`: Initial clone in progress
- `updating`: Repository being updated
- `ready`: Repository ready for download
- `error`: Error occurred during backup

### Add Repository

**POST** `/api/v1/repos`

Add a new repository to backup.

**Request Body:**
```json
{
  "url": "https://github.com/user/repo.git",
  "name": "custom-name",
  "description": "Optional description"
}
```

**Required Fields:**
- `url`: Git repository URL (must be public)

**Optional Fields:**
- `name`: Custom name (defaults to repository name from URL)
- `description`: Repository description

**Response:**
```json
{
  "id": "abc123",
  "url": "https://github.com/user/repo.git",
  "name": "custom-name",
  "description": "Optional description",
  "last_backup": "0001-01-01T00:00:00Z",
  "status": "pending"
}
```

**Status Codes:**
- `201`: Repository added successfully
- `400`: Invalid request body
- `500`: Repository already exists or server error

### Get Repository

**GET** `/api/v1/repos/{id}`

Get details of a specific repository.

**Parameters:**
- `id`: Repository ID

**Response:**
```json
{
  "id": "abc123",
  "url": "https://github.com/user/repo.git",
  "name": "repo",
  "description": "Sample repository",
  "last_backup": "2023-10-15T10:30:00Z",
  "status": "ready"
}
```

**Status Codes:**
- `200`: Repository found
- `404`: Repository not found

### Remove Repository

**DELETE** `/api/v1/repos/{id}`

Remove a repository and delete all its backup data.

**Parameters:**
- `id`: Repository ID

**Response:**
```json
{
  "message": "repository removed successfully"
}
```

**Status Codes:**
- `200`: Repository removed successfully
- `500`: Error removing repository

### Download Repository Archive

**GET** `/api/v1/repos/{id}/download/{format}`

Download a repository archive.

**Parameters:**
- `id`: Repository ID
- `format`: Archive format (`zip` or `tar`)

**Response:**
- Binary archive file with appropriate headers
- Content-Disposition header with filename

**Status Codes:**
- `200`: Archive downloaded successfully
- `400`: Invalid format or repository not ready
- `404`: Repository not found
- `500`: Error creating archive

**Supported Formats:**
- `zip`: ZIP archive
- `tar`: TAR.GZ (gzipped tar) archive

### Trigger Manual Backup

**POST** `/api/v1/repos/{id}/backup`

Manually trigger a backup for a specific repository.

**Parameters:**
- `id`: Repository ID

**Response:**
```json
{
  "message": "backup triggered",
  "repository": {
    "id": "abc123",
    "url": "https://github.com/user/repo.git",
    "name": "repo",
    "description": "Sample repository",
    "last_backup": "2023-10-15T10:30:00Z",
    "status": "ready"
  }
}
```

**Status Codes:**
- `202`: Backup triggered successfully
- `404`: Repository not found

## Error Responses

All error responses follow this format:

```json
{
  "error": "Error message description"
}
```

## Environment Variables

- `PORT`: Server port (default: 8080)
- `BACKUP_DIR`: Directory for storing backups (default: ./backups)

## Background Jobs

The service automatically refreshes all repositories every 8 hours using a cron job (`0 */8 * * *`).

## File Structure

```
backups/
├── metadata.json          # Repository metadata
├── repos/                 # Git repositories
│   ├── abc123/           # Repository clone
│   └── def456/
└── archives/             # Generated archives
    ├── repo.zip
    └── repo.tar.gz
```

## Usage Examples

### Adding a repository
```bash
curl -X POST http://localhost:8080/api/v1/repos \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://github.com/gin-gonic/gin.git",
    "name": "gin-framework",
    "description": "HTTP web framework written in Go"
  }'
```

### Listing repositories
```bash
curl http://localhost:8080/api/v1/repos
```

### Downloading a ZIP archive
```bash
curl -O -J http://localhost:8080/api/v1/repos/abc123/download/zip
```

### Triggering manual backup
```bash
curl -X POST http://localhost:8080/api/v1/repos/abc123/backup
```