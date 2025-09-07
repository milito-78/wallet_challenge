# --------- Build Stage ---------
FROM golang:1.24.5-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /app

# Copy go.mod, go.sum, and vendor
COPY go.mod go.sum ./
COPY vendor/ ./vendor

# Copy source code
COPY . .

# Build using vendor
RUN go build -mod=vendor -o wallet ./cmd

# --------- Final Stage ---------
FROM alpine:latest

RUN apk --no-cache add ca-certificates procps curl net-tools

WORKDIR /usr/local/bin

COPY --from=builder /app/wallet .

EXPOSE 8080

ENTRYPOINT ["./wallet"]
