FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY . .

RUN go build -o marketflow ./cmd

FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/marketflow .
COPY --from=builder /app/config.json .

EXPOSE 8080

CMD ["./marketflow", "--port", "8080"]