FROM golang:1.24-alpine AS build

ENV GOTOOLCHAIN=auto

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /monitor .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata curl wget netcat-openbsd
ENV TZ=Europe/Istanbul

WORKDIR /app
COPY --from=build /monitor .
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh /app/monitor

HEALTHCHECK --interval=30s --timeout=10s --retries=3 --start-period=120s \
  CMD pgrep monitor >/dev/null || exit 1

ENTRYPOINT ["/app/docker-entrypoint.sh"]
