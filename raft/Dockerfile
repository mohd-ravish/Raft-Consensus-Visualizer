FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git protobuf-dev

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.1 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

WORKDIR /app
COPY go.mod .
RUN go mod download || true

COPY . .

RUN protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    internal/rpc/proto/raft.proto

RUN go build -mod=mod -o raft-node ./cmd/node

# ─── Runtime ──────────────────────────────────────────────────────────────────
FROM alpine:3.19
RUN apk add --no-cache iptables iproute2 ca-certificates

WORKDIR /app
COPY --from=builder /app/raft-node .

EXPOSE 8001 7001
CMD ["./raft-node"]
