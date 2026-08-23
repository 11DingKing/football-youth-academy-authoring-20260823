FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /out/server ./cmd/server
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/server /usr/local/bin/football-youth-server
ENV ADDRESS=:8080 DATABASE_DSN=file:/data/academy.db?_busy_timeout=5000&_foreign_keys=on
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/football-youth-server"]

