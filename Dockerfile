# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copia go mod e sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copia o código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copia o binário do builder
COPY --from=builder /app/main .

# Copia o arquivo de credenciais do Firebase (se necessário)
COPY --from=builder /app/config ./config

# Expõe a porta
EXPOSE 8080

# Comando para rodar a aplicação
CMD ["./main"]
