# syntax=docker/dockerfile:1.7

FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go test ./... && \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags="-s -w" -o /out/otk-site ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S otk && adduser -S -G otk otk && \
    mkdir -p /app/var/uploads && chown -R otk:otk /app

WORKDIR /app
COPY --from=build /out/otk-site /usr/local/bin/otk-site

USER otk
EXPOSE 8080
VOLUME ["/app/var/uploads"]
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/health/ready || exit 1

ENTRYPOINT ["/usr/local/bin/otk-site"]
