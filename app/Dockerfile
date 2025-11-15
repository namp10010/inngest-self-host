# Build stage
FROM golang:1.25.4-alpine AS builder

WORKDIR /build

# Copy go mod files from parent directory
COPY . ./

# Download dependencies
RUN go mod download

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/worker app/main.go

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Copy the binary from builder
COPY --from=builder /build/worker .

# Expose port 8080
EXPOSE 8080

# Run the application
CMD ["./worker"]
