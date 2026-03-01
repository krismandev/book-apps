# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies for CGO (required for SQLite)
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -ldflags '-linkmode external -extldflags "-static"' -o main cmd/app/main.go

# Runtime stage
FROM alpine:3.19

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Create directory for SQLite database
RUN mkdir -p /app/data

# Set environment variables
ENV PORT=8080
ENV DB_PATH=/app/data/bookdb.sqlite
ENV LOG_LEVEL=info

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]
