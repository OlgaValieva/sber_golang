FROM golang:1.27 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY src ./src
RUN CGO_ENABLED=0 go build -mod=mod -trimpath -o /reporting-api ./src/cmd

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=builder /reporting-api /usr/local/bin/reporting-api
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/reporting-api"]
