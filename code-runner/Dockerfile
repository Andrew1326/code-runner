# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o code-runner .

# Production stage
FROM docker:27-dind

# Install required packages
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/code-runner .

# Copy .env file (optional, can use environment variables instead)
COPY .env .env

# Expose port
EXPOSE 8080

# Set environment variables (can be overridden)
ENV PORT=8080
ENV MAX_WORKERS=3
ENV QUEUE_SIZE=100

# Run the application
CMD ["./code-runner"]
