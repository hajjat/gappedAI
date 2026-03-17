# Stage 1: Build the Go binary
FROM golang:alpine AS builder
WORKDIR /app

# Download dependencies
COPY go.* ./
RUN go mod download

# Copy source code and build
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o main

# Stage 2: Create minimal runtime image
FROM alpine:latest
WORKDIR /app

# Copy binary and landing page
COPY --from=builder /app/main .
COPY index.html .

EXPOSE 8080
CMD ["./main"]
