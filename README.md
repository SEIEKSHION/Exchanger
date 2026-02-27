# Exchanger - Веб-приложение для конвертации валют
## Структура проекта
```
exchanger/
├── README.md
├── API.md
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── Makefile
├── configs/
│   └── config.yaml
├── cmd/
│   └── app/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── models/
│   │   ├── currency.go
│   │   ├── rate.go
│   │   └── conversion.go
│   ├── handlers/
│   │   ├── currency_handler.go
│   │   ├── conversion_handler.go
│   │   └── middleware.go
│   ├── services/
│   │   ├── currency_service.go
│   │   ├── conversion_service.go
│   │   └── rate_provider.go
│   ├── repositories/
│   │   ├── currency_repository.go
│   │   ├── rate_repository.go
│   │   └── postgres.go
│   └── utils/
│       ├── logger.go
│       └── validator.go
├── migrations/
│   └── 001_initial_schema.sql
├── docs/
│   └── swagger.json
└── tests/
├── integration/
└── unit/
```

## Описание

Exchanger - это веб-приложение для конвертации валют с кэшированием курсов и REST API.

## Функциональность

- Конвертация суммы из одной валюты в другую
- Получение списка поддерживаемых валют
- Исторические графики курсов

## Технологии

- Go 1.21+
- Gin Framework
- PostgreSQL 15
- Redis
- Docker & Docker Compose

## Установка и запуск

1. Клонируйте репозиторий:
```bash
git clone https://github.com/SEIEKSHION/Exchanger.git
cd exchanger
```

2. Скопируйте файл .env.example и настройте переменные:
```bash
cp .env.example .env
```

3. Запустите приложение с помощью docker-compose:
```bash
docker-compose up --build
```

## Тестирование
Запуск юнит-тестов:
```bash
go test ./... -v
```
## Миграции
Применение миграций:
```bash
make migrate-up
```

Запуск юнит-тестов:

Приложение будет доступно по адресу http://localhost:8080
API 

См. файл API.md для полной документации API.