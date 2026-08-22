FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /out/lldoo ./cmd/server
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates libsqlite3-0 && rm -rf /var/lib/apt/lists/*
RUN mkdir -p /var/lib/lldoo
COPY --from=build /out/lldoo /usr/local/bin/lldoo
ENV LLDOO_DB=/var/lib/lldoo/lldoo.db
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/lldoo"]

