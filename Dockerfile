# syntax=docker/dockerfile:1.7

FROM golang:1.26-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/embed.go
COPY web/dist ./web/dist

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/gowatch ./cmd/gowatch

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
	&& addgroup -S gowatch \
	&& adduser -S -G gowatch gowatch

WORKDIR /app

COPY --from=builder /out/gowatch /app/gowatch
COPY deploy/config.docker.json /etc/gowatch/config.json

USER gowatch

EXPOSE 8080

CMD ["/app/gowatch", "-config", "/etc/gowatch/config.json"]
