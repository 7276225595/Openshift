FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files first
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o app .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

# Create a non-root user (UID 1001 is allowed in OpenShift)
RUN adduser -D -u 1001 appuser

WORKDIR /home/appuser

# Copy binary
COPY --from=builder /app/app .

# Copy static files
COPY --from=builder /app/static ./static

# Set permissions
RUN chown -R appuser:appuser /home/appuser && chmod +x /home/appuser/app

# Switch to non-root user
USER appuser

EXPOSE 8080

ENTRYPOINT ["./app"]