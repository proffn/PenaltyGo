FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY frontend/server.go ./
RUN CGO_ENABLED=0 go build -o /service server.go

FROM alpine:3.22
WORKDIR /app
COPY --from=builder /service ./service
COPY frontend/public ./public
USER 10001:10001
CMD ["./service"]
