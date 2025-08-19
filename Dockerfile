# Start from the official Go image for building
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app
RUN go build -o server ./cmd/main.go

# Use a minimal image for running
FROM alpine:latest
WORKDIR /app

# Copy the built binary from the builder
COPY --from=builder /app/server .

# Copy .env if present
COPY .env .

# Expose the default port (change if needed)
EXPOSE 8080

# Run the server
CMD ["./server"]
