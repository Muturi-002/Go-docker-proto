# Multi-stage build for Go application
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Copy Go module files for dependency caching
COPY Web/go.* ./
RUN go mod download || true

# Copy source code
COPY Web/ .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Final stage: minimal runtime
FROM scratch

# Copy binary and HTML file
COPY --from=builder /app/main /main
COPY --from=builder /app/app.html /app.html

# Expose port
EXPOSE 2000

# Run application
CMD ["/main"]
