# Build stage
FROM golang:1.22-alpine AS builder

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
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

COPY --from=builder /bin/pl /usr/local/bin/pl
COPY --from=builder /bin/dashboard /usr/local/bin/dashboard

EXPOSE 8080

CMD ["dashboard"]
