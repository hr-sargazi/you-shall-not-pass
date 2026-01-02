# Use official Go image for building (multi-stage for smaller final image).
FROM golang:1.24.0-alpine AS builder

# Set work dir.
WORKDIR /app

# Copy go.mod/sum and download deps (caching).
COPY go.mod go.sum ./
RUN go mod download

# Copy source.
COPY . .

# Build binary (cmd/main.go entrypoint).
RUN go build -o main cmd/main.go

# Final stage: Minimal alpine image.
FROM alpine:latest

# Install ca-certificates for HTTPS if needed.
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder.
COPY --from=builder /app/main .

# Expose port (internal).
EXPOSE 8080

# Run binary.
CMD ["./main"]