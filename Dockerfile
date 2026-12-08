# Build stage
FROM golang:1.26-alpine AS builder

# Set the working directory
WORKDIR /app

# Install git for downloading dependencies
RUN apk add --no-cache git

# Copy go.mod and go.sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main main.go

# Run stage
FROM alpine:latest

# Install ca-certificates for SSL (required for Neon Postgres)
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/main .

# Expose the application port
EXPOSE 3000

# Start the application
CMD ["./main"]
