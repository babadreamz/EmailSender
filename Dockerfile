FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 go build -o /EmailSender ./cmd/main.go

FROM alpine:latest
RUN adduser -D appuser
USER appuser

WORKDIR /home/appuser

COPY --from=builder /EmailSender .
EXPOSE 9090

CMD ["./EmailSender"]