FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .
RUN go build -o task-api ./cmd/api

FROM alpine:3.21

WORKDIR /app
RUN apk add --no-cache wget
COPY --from=builder /app/task-api /app/task-api
COPY --from=builder /app/docs /app/docs
EXPOSE 8080

CMD ["/app/task-api"]
