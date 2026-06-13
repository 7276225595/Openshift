FROM golang:1.21-alpine

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o app .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy both the app binary AND the static folder
COPY --from=0 /app/app .
COPY --from=0 /app/static ./static

EXPOSE 8080

ENTRYPOINT ["./app"]