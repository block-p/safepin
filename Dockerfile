FROM golang:1.26.2-alpine AS builder

WORKDIR /app

RUN go env -w GOPROXY=https://package-mirror.liara.ir/repository/go/
RUN go env -w GOSUMDB=off

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main ./cmd

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/frontend ./frontend

EXPOSE 8080

CMD ["./main"]
