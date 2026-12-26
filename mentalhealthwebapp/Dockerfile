FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o main .

FROM alpine:3.22
RUN adduser -D app
USER app
COPY --from=builder /app/main /usr/local/bin/unwindmind-api
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -q --spider http://127.0.0.1:${PORT:-8080}/health || exit 1
CMD ["unwindmind-api"]
