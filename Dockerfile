# Stage 1: Build
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN GOOS=linux GOARCH=amd64 go build -o /out/aviary-amd64 .
RUN GOOS=linux GOARCH=arm64 go build -o /out/aviary-arm64 .

# Stage 2: Runtime
FROM alpine:3.19

ARG TARGETARCH

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY config.json .
COPY --from=builder /out/aviary-${TARGETARCH} /app/aviary

ENTRYPOINT ["/app/aviary"]
