# syntax=docker/dockerfile:1

FROM golang:1.23 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/orders-api ./cmd/api

FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /app

COPY --from=builder /out/orders-api /app/orders-api

EXPOSE 8080

ENTRYPOINT ["/app/orders-api"]
