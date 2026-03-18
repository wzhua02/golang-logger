# Build stage
FROM golang:1.26.1 AS builder

WORKDIR /app

# Copy go.work and all modules
COPY go.work go.work.sum ./
COPY logger/ ./logger/
COPY cmd/ ./cmd/

# Download dependencies
RUN go mod download -x

# Run tests for all modules
RUN go test -v ./logger/core/... ./logger/zap/...

# Build the demo application
RUN go build -o demo cmd/demo/main.go

# Runtime stage (optional - for smaller final image)
FROM golang:1.26.1

WORKDIR /app

# Copy only the built binary from builder
COPY --from=builder /app/demo /app/demo

# Run the demo
CMD ["./demo"]
