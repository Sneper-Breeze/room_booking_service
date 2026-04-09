# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# Run stage for production
FROM alpine:3.19 AS production

WORKDIR /app

RUN apk add --no-cache ca-certificates curl

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]

# Run stage for testing
FROM golang:1.21-alpine AS test

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

# CMD intentionally omitted - use `make test` or `docker-compose --profile test run test`
