# Backend Dockerfile
# Multi-stage build for smaller final image

# Stage 1: Build the Go binary
FROM golang:1.21-alpine AS builder

# Install git (needed for go mod download)
RUN apk add --no-cache git

WORKDIR /app

# Copy go.mod first for better layer caching
COPY go.mod ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
# CGO_ENABLED=0 creates a static binary (no C dependencies)
# -ldflags="-s -w" strips debug info for smaller binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /todo-backend .

# Stage 2: Create minimal runtime image
FROM scratch

WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /todo-backend .

# Expose the port the app runs on
EXPOSE 8080

# Run the binary
CMD ["./todo-backend"]

# Run the binary
CMD ["./todo-backend"]
