FROM trackhub-api-web AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main main.go

FROM debian:trixie-slim

RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/* && \
    useradd -u 1000 -m app

RUN mkdir /app && chown app:app /app
USER app
WORKDIR /app

COPY --from=builder /app/main /app/main

ENV GIN_MODE=release
EXPOSE 80

CMD ["/app/main"]
