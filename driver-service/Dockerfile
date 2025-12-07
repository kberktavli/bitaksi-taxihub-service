FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy shared module first
COPY shared/ /shared/

# Copy go mod files
COPY driver-service/go.mod driver-service/go.sum ./
RUN go mod download

# Copy source code
COPY driver-service/ .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o driver-service ./cmd/main.go

# Final stage
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/driver-service .

# Expose port
EXPOSE 8081

# Run the application
CMD ["./driver-service"]
