# Build React app
FROM node:18-alpine AS web-builder

WORKDIR /app/web

# Copy package files
COPY web/package*.json ./

# Install dependencies
RUN npm install --only=production

# Copy web source
COPY web/ ./

# Build React app
RUN npm run build

# Build Go app
FROM golang:1.21-alpine AS go-builder

# Install git (required for go-git)
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code (excluding web directory)
COPY . .
RUN rm -rf web

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install git and ca-certificates
RUN apk --no-cache add ca-certificates git

WORKDIR /root/

# Copy the binary from go-builder stage
COPY --from=go-builder /app/main .

# Copy React build from web-builder stage
COPY --from=web-builder /app/web/build ./web/build

# Create backup directory
RUN mkdir -p /data/backups

# Expose port
EXPOSE 8080

# Set environment variables
ENV PORT=8080
ENV BACKUP_DIR=/data/backups

# Run the application
CMD ["./main"]