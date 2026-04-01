FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o test-forge ./cmd/server

# Runtime stage
FROM alpine:3.19

RUN apk add --no-cache \
    ca-certificates \
    # Java (for Java runner)
    openjdk17 \
    maven \
    # Python (for Python runner)
    python3 \
    py3-pip \
    py3-pytest \
    # Go (for Go runner)
    go

WORKDIR /app
COPY --from=builder /app/test-forge .

RUN mkdir -p /app/data/uploads /app/data/builds /app/data/teachers

EXPOSE 8080

CMD ["./test-forge"]
