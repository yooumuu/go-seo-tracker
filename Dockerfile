# Build Stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Copy go mod and sum files
COPY go.mod ./
# COPY go.sum ./ # We don't have go.sum yet because we couldn't run go mod tidy

# Copy source code
COPY . .

# Download dependencies
RUN go mod tidy

# Build the application
# CGO_ENABLED=1 is required for sqlite3
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main .

# Run Stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies (sqlite libs)
RUN apk add --no-cache sqlite-libs ca-certificates

# Copy binary from builder
COPY --from=builder /app/main .

# Copy templates and static files
COPY --from=builder /app/web ./web

# Create directory for DB
RUN mkdir -p /app/data

# Environment variables
ENV PORT=8080
ENV DB_PATH=/app/data/seo.db
ENV CONCURRENCY=5

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./main"]
