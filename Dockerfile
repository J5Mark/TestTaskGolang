FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY src/ ./src/

WORKDIR /app/src
RUN go build -o /app/server .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 4321

CMD ["./server"]
