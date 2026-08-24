FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Alpine needs gcc for CGO (required by go-sqlite3)
RUN apk add --no-cache gcc musl-dev
RUN CGO_ENABLED=1 GOOS=linux go build -a -o /core ./cmd/core/main.go

FROM alpine:latest
# Install runtime dependencies: Docker CLI, Docker Compose plugin
RUN apk add --no-cache tzdata ca-certificates docker-cli docker-cli-compose curl bash

# Install Nixpacks CLI
RUN curl -sSL https://nixpacks.com/install.sh | bash

WORKDIR /
COPY --from=builder /core /core

EXPOSE 8080
ENTRYPOINT ["/core"]
