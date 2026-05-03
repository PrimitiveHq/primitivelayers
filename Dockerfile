# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the CLI
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/pl ./cmd/pl/

# Build the example dashboard
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/dashboard ./examples/dashboard/

# Runtime stage
FROM alpine:3.19@sha256:13b7e62e8df80264dbb747995705a986aa530415763a6c58f84a3ca8af9a5bcd

RUN apk --no-cache add ca-certificates

COPY --from=builder /bin/pl /usr/local/bin/pl
COPY --from=builder /bin/dashboard /usr/local/bin/dashboard

RUN adduser -D -u 1000 pl
USER pl

EXPOSE 8080

CMD ["dashboard"]
