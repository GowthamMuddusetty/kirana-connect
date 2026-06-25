# Build the Go application
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install build dependencies needed by packages that use CGO.
RUN apk add --no-cache gcc musl-dev

# Copy Go modules manifests and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code and build the server binary.
COPY . .
RUN go build -o /app/grocery-shop ./cmd/server

# Run the compiled binary in a minimal image
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/grocery-shop ./grocery-shop

COPY --from=builder /app/internal/migrations ./internal/migrations

EXPOSE 8080

CMD ["./grocery-shop"]
