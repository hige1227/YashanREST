# YashanRest Dockerfile - Multi-stage build for Linux deployment
# Stage 1: Extract YashanDB client libraries
FROM alpine:3.19 AS yasclient
COPY docs/soft/yashandb-client-*-linux-x86_64.tar.gz /tmp/yasclient.tar.gz
RUN mkdir -p /opt/yasclient && \
    tar xzf /tmp/yasclient.tar.gz -C /opt/yasclient --strip-components=1 2>/dev/null || \
    tar xzf /tmp/yasclient.tar.gz -C /opt/yasclient 2>/dev/null || true

# Stage 2: Build Go binary
FROM golang:1.26-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/yashanrest ./cmd/yashanrest/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/initdb ./cmd/initdb/

# Stage 3: Runtime image
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl && \
    rm -rf /var/lib/apt/lists/*

COPY --from=yasclient /opt/yasclient/lib/*.so* /usr/lib/ 2>/dev/null || true
COPY --from=yasclient /opt/yasclient/lib/*.a /usr/lib/ 2>/dev/null || true
RUN ldconfig 2>/dev/null || true

COPY --from=builder /bin/yashanrest /usr/local/bin/yashanrest
COPY --from=builder /bin/initdb /usr/local/bin/initdb
COPY sql/ /opt/yashanrest/sql/
COPY .env.example /opt/yashanrest/.env

WORKDIR /opt/yashanrest

HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

EXPOSE 8080

CMD ["sh", "-c", "initdb && yashanrest"]
