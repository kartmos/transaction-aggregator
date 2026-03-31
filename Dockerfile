FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /transaction-aggregator ./cmd/api

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /transaction-aggregator /usr/local/bin/transaction-aggregator
COPY migrations ./migrations

EXPOSE 8080

CMD ["transaction-aggregator"]
