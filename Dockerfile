FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /hookrelay ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /hookrelay /app/hookrelay
COPY migrations /app/migrations
USER app
EXPOSE 8080
ENTRYPOINT ["/app/hookrelay"]
