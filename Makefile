.PHONY: run build test clean deps lint

# Переменные
BINARY_NAME=api
CMD_PATH=cmd/api/main.go
BUILD_DIR=bin

# Запуск приложения
run:
	go run $(CMD_PATH)

# Сборка
build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)

# Тестирование
test:
	go test -v ./...

# Очистка
clean:
	rm -rf $(BUILD_DIR)
	go clean

# Установка зависимостей
deps:
	go mod download
	go mod tidy

# Линтинг
lint:
	golangci-lint run

# Запуск с hot reload (требует air)
dev:
	air
