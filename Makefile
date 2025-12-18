.PHONY: help build run test clean docker-build docker-run install

# Variables
APP_NAME=quokka
MAIN_PATH=./cmd/server/main.go
DOCKER_IMAGE=$(APP_NAME):latest

help: ## Mostra esta ajuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Instala as dependências
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

build: ## Compila a aplicação
	@echo "Building application..."
	@go build -o $(APP_NAME) $(MAIN_PATH)

run: ## Roda a aplicação
	@echo "Running application..."
	@go run $(MAIN_PATH)

test: ## Roda os testes
	@echo "Running tests..."
	@go test -v ./...

test-coverage: ## Roda os testes com cobertura
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out

clean: ## Limpa os arquivos compilados
	@echo "Cleaning..."
	@rm -f $(APP_NAME)
	@rm -f coverage.out

docker-build: ## Cria a imagem Docker
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .

docker-run: ## Roda a aplicação no Docker
	@echo "Running Docker container..."
	@docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

docker-compose-up: ## Sobe a aplicação com Docker Compose
	@echo "Starting Docker Compose..."
	@docker-compose up -d

docker-compose-down: ## Derruba a aplicação com Docker Compose
	@echo "Stopping Docker Compose..."
	@docker-compose down

lint: ## Roda o linter
	@echo "Running linter..."
	@golangci-lint run

fmt: ## Formata o código
	@echo "Formatting code..."
	@go fmt ./...

dev: ## Roda a aplicação em modo desenvolvimento
	@echo "Running in development mode..."
	@air

.DEFAULT_GOAL := help
