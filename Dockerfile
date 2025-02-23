# Use the official Go 1.23.5 image as base
FROM golang:1.23.5 as builder

# Set the working directory inside the container
WORKDIR /app

# Copy Go modules manifests and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire source code
COPY ./main.go .

# Build the application
RUN go build -o main .

# Use a minimal base image for production
FROM alpine:latest

# Set working directory
WORKDIR /root/

# Install necessary dependencies
RUN apk --no-cache add ca-certificates

# Copy built binary from the builder stage
COPY --from=builder /app/main .


# Start the application
CMD ["./main"]
