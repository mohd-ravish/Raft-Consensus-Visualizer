FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod .
RUN go mod download -x 2>/dev/null || true
COPY . .
RUN go build -mod=mod -o control-api .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates docker-cli
WORKDIR /app
COPY --from=builder /app/control-api .
EXPOSE 9000
CMD ["./control-api"]
