# Subscription Service

REST-сервис для агрегации данных об онлайн-подписках пользователей.

## Возможности

- CRUDL операции над подписками
- Подсчет суммарной стоимости подписок за период
- Фильтрация по пользователю и названию сервиса
- PostgreSQL для хранения данных
- Swagger документация
- Docker Compose для запуска

## API Endpoints

### Subscriptions

- `POST /subscriptions` - Создать подписку
- `GET /subscriptions/:id` - Получить подписку по ID
- `PUT /subscriptions/:id` - Обновить подписку
- `DELETE /subscriptions/:id` - Удалить подписку
- `GET /subscriptions` - Список подписок (с фильтрацией)
- `GET /subscriptions/total-cost` - Подсчет суммарной стоимости за период


## Запуск с Docker Compose

```bash
docker-compose up -d
```

Сервис будет доступен на `http://localhost:8080`

## Конфигурация

Создайте файл `.env` на основе `.env.example`:

```bash
cp .env.example .env
```

Основные параметры:
- `DB_HOST` - хост PostgreSQL
- `DB_PORT` - порт PostgreSQL
- `DB_USER` - пользователь БД
- `DB_PASSWORD` - пароль БД
- `DB_NAME` - имя БД
- `LISTEN_PORT` - порт HTTP сервера
- `LOG_LEVEL` - уровень логирования
- `DEVELOPMENT` - режим разработки

## Примеры запросов

### Создание подписки

```bash
curl -X POST http://localhost:8080/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Получение списка подписок

```bash
curl "http://localhost:8080/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&limit=10"
```

### Подсчет стоимости

```bash
curl "http://localhost:8080/subscriptions/total-cost?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&start_date=01-2025&end_date=12-2025"
```

## Swagger документация

OpenAPI спецификация доступна в файле `docs/swagger.yaml`

## Структура проекта

```
.
├── internal/
│   ├── application/      # Бизнес-логика
│   ├── config/           # Конфигурация
│   ├── entities/         # Доменные модели
│   ├── storage/          # Репозитории и работа с БД
│   └── transport/        # HTTP транспорт и handlers
├── pkg/                  # Вспомогательные пакеты
├── docs/                 # Swagger документация
├── docker-compose.yml     # Docker Compose конфигурация
├── Dockerfile            # Docker образ
└── main.go               # Точка входа
```

