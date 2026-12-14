FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
ARG SERVICE
RUN CGO_ENABLED=0 go build -o /service ./cmd/${SERVICE}

FROM alpine:3.22
WORKDIR /app
COPY --from=builder /service ./service
COPY internal/pb/swagger/penaltygo.swagger.json ./penaltygo.swagger.json
ENV configPath=/app/config.yaml
ENV swaggerPath=/app/penaltygo.swagger.json
ENV XDG_CACHE_HOME=/tmp/.cache
USER 10001:10001
CMD ["./service"]