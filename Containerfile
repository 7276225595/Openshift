FROM golang:1.21-alpine

WORKDIR /app

# Install git if needed
RUN apk add --no-cache git

# Copy go mod files first (for better caching)
COPY go.mod go.sum ./

# Download dependencies (with retry)
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o app .

# Use alpine for smaller image (instead of scratch)
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=0 /app/app .

EXPOSE 8080

ENTRYPOINT ["./app"]