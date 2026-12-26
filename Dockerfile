FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod main.go ./

RUN  CGO_ENABLED=0 go build -o stress-test

FROM alpine:latest

COPY --from=builder /app/stress-test /stress-test

ENTRYPOINT ["./stress-test"]
