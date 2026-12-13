# Build: docker build -t belio-api ./backend
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
# goose dipasang dengan versi tetap agar deploy dapat diulang.
RUN CGO_ENABLED=0 go install -trimpath -ldflags="-s -w" github.com/pressly/goose/v3/cmd/goose@v3.26.0
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

FROM alpine:3.21
RUN apk add --no-cache wget && adduser -D -u 65532 nonroot
COPY --from=build /go/bin/goose /goose
COPY --from=build /out/api /api
COPY --from=build /out/seed /seed
COPY migrations /migrations
COPY docker-entrypoint.sh /docker-entrypoint.sh
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=30s --retries=5 CMD wget -qO- http://127.0.0.1:${PORT:-8080}/healthz || exit 1
ENTRYPOINT ["/docker-entrypoint.sh"]
