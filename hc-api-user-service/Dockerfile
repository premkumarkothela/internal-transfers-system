# syntax=docker/dockerfile:1
FROM golang:1.24.4-alpine AS builder
WORKDIR /app
COPY . .
WORKDIR /app/hc-api-user-service
RUN go mod download
RUN go build -o /app/app

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/app .
EXPOSE 8000
CMD ["./app"] 