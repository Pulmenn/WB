# Order Service

## Проверка работы:

1. **Запустить NATS:** 'nats-streaming-server.exe'
2. **Запустить сервис:** 'go run cmd/server/main.go'
3. **Опубликовать тест-заказ:** 'go run publish.go'
4. **Открыть:** http://localhost:8080

Тестовый ID: 'b563feb7b2b84b6test'

## Настройка БД (если нужно):

- Создать БД 'order_service'
- Пользователь: 'order_service', пароль: '123456'
- Выполнить SQL из database_setup.sql