FROM golang:1.24.2-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /project-flow-api ./cmd/api

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /project-flow-api /usr/local/bin/project-flow-api

EXPOSE 8080

CMD ["project-flow-api"]
