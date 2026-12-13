FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/hub-agent ./cmd/hub-agent

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/hub-agent /usr/local/bin/hub-agent
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/hub-agent"]
