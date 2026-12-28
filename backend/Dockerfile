# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /app/askep-api ./cmd/api

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /data/uploads \
    && chown -R app:app /data/uploads

WORKDIR /app
COPY --from=build /app/askep-api /app/askep-api

USER app
EXPOSE 8080
ENTRYPOINT ["/app/askep-api"]
