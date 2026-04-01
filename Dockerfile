FROM golang:1.26 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o hsa-history ./cmd/hsa-history

FROM gcr.io/distroless/cc-debian13
COPY --from=builder /app/hsa-history /hsa-history
ENTRYPOINT ["/hsa-history"]
