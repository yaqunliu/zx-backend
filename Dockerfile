# Multi-stage build for zx-backend
FROM golang:1.25.3-alpine AS go-builder

WORKDIR /build

# Set Go environment variables for module proxy and checksum database
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.google.cn

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Install swag tool and generate swagger docs
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN /go/bin/swag init -g cmd/api/main.go -o docs

# Build the applications
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o zx-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o zx-worker ./cmd/worker

# Final stage: Create runtime image with Python3
FROM ubuntu:22.04

ENV DEBIAN_FRONTEND=noninteractive
ENV TZ=Asia/Shanghai

# Install system dependencies and Python3
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    tzdata \
    python3 \
    python3-pip \
    && ln -sf /usr/share/zoneinfo/$TZ /etc/localtime \
    && echo $TZ > /etc/timezone \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy compiled binaries from builder
COPY --from=go-builder /build/zx-api .
COPY --from=go-builder /build/zx-worker .

# Copy scripts directory
COPY scripts ./scripts

# Install Python dependencies
RUN pip3 install --no-cache-dir -r scripts/requirements.txt

# Create necessary directories
RUN mkdir -p logs
