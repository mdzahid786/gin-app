# ========= 1. Build Stage =========
FROM golang:1.25.4-alpine AS builder

# Install build tools (optional but common)
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Cache modules
COPY go.mod go.sum ./
RUN go mod download

COPY ./local.yaml .

# Copy entire source
COPY . .


# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./main.go 
# (Replace ./cmd/main.go with your actual main package)

# ========= 2. Final Image =========
FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy binary from builder image
COPY --from=builder /app/server .

# Copy config (IMPORTANT)
COPY --from=builder /app/local.yaml ./local.yaml

# Expose application port
#EXPOSE 8080

# Run binary
#ENV CONFIG_PATH=./local.yaml
CMD ["./server", "--config=./local.yaml"]