# Test Project

Backend API на Go

## Структура проекта

```
.
├── cmd/
│   └── api/          # Точка входа приложения
├── internal/
│   ├── config/       # Конфигурация
│   ├── handlers/     # HTTP handlers
│   ├── middleware/   # Middleware
│   ├── models/       # Модели данных
│   ├── repository/   # Слой доступа к данным
│   ├── service/      # Бизнес-логика
│   └── utils/        # Утилиты
├── pkg/              # Публичные пакеты
├── migrations/        # Миграции БД (если используется)
├── docs/             # Документация API
├── .env.example      # Пример переменных окружения
├── go.mod
└── README.md
```

## Установка

1. Установите зависимости:
```bash
go mod download
```

2. Скопируйте `.env.example` в `.env` и заполните переменные окружения:
```bash
cp .env.example .env
```

3. Запустите приложение:
```bash
go run cmd/api/main.go
```

## Разработка

### Запуск
```bash
make run
# или
go run cmd/api/main.go
```

### Тестирование
```bash
make test
# или
go test ./...
```

### Сборка
```bash
make build
# или
go build -o bin/api cmd/api/main.go
```

## API

API документация будет доступна по адресу `/api/docs` (после настройки)
