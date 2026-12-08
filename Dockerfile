FROM golang:1.26-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/main main.go \
    && CGO_ENABLED=0 GOOS=linux go build -o /out/seed ./cmd/seed \
    && CGO_ENABLED=0 GOOS=linux go build -o /out/mcp-server ./cmd/mcp-server \
    && CGO_ENABLED=0 GOOS=linux go build -o /out/mcp-ping ./cmd/mcp-ping

FROM alpine:3.23
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /out/main /out/seed /out/mcp-server /out/mcp-ping ./
EXPOSE 3000
CMD ["./main"]
