# Repo Cloner Web UI

A React frontend for the Git Repository Backup Service.

## Features

- Add new repositories for backup
- View all tracked repositories with status
- Download repositories as ZIP or TAR archives
- Trigger manual backups
- Remove repositories
- Real-time status updates
- Responsive design

## Getting Started

1. Install dependencies:
```bash
npm install
```

2. Start the development server:
```bash
npm start
```

The app will be available at http://localhost:3000

## Configuration

The React app is configured to proxy API requests to the Go backend running on port 8080. Make sure the Go service is running before starting the React app.

## Build for Production

```bash
npm run build
```

This creates a `build` folder with optimized production files that can be served by any static file server.

## Docker Integration

To serve the React app alongside the Go backend, you can build the React app and serve the static files through the Go server, or use a reverse proxy like nginx.