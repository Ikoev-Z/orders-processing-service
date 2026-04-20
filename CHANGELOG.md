# Changelog

Все заметные изменения в сервисе будут фиксироваться в этом файле.

Формат соответствует [Keep a Changelog](https://keepachangelog.com/ru/1.1.0/),
версии следуют [SemVer](https://semver.org/lang/ru/).

## Unreleased

## [0.1.0] - 2026-04-14

### Добавлено
- HTTP API: `POST /orders` для создания заказа с JSON `{ "payload": ... }`.
- Хранение заказов в PostgreSQL (`status`, `created_at`, `updated_at`, `payload`).
- Интеграция с очередью RabbitMQ для асинхронной обработки заказов.
- Пул воркеров, который читает ID заказов из очереди и обновляет их статус.
- Миграции БД для таблицы `orders` и индекса по `status`.
