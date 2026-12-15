FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /prom-mcp ./cmd/prom-mcp

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 prom
COPY --from=build /prom-mcp /usr/local/bin/prom-mcp
USER prom
ENTRYPOINT ["prom-mcp"]
