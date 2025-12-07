# Build stage
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/backend ./cmd

# Runtime
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/backend /usr/local/bin/backend
WORKDIR /usr/local/bin
EXPOSE 8080
ENV PORT=8080
CMD ["./backend"]