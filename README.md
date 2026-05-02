# UsFlow (MVP)

UsFlow — Telegram-first приложение для совместного выбора активностей: пользователь создает комнаты, группы активностей и сами активности, открывает их для нужных комнат, а участники голосуют (like/dislike). Матч создается по правилу большинства.

## Архитектура (сервисы)

- `services/api` — Go REST API: вся бизнес-логика, PostgreSQL, авторизация, права доступа, расчёт матчей.
- `services/webapp` — React + Vite Telegram Mini App: UI без бизнес-логики, общение только с API.
- `services/bot` — Go Telegram Bot: быстрый ввод активностей через чат, общение только с API (без прямого доступа к PostgreSQL).
- `postgres` — основная БД.

## Почему бизнес-логика только в API

- Один источник истины: голосование/majority/матчи/права считаются одинаково для WebApp и Bot.
- Масштабируемость: можно добавлять новые клиенты (iOS/Android/CLI) без дублирования правил.
- Безопасность: доступ к данным и правам централизован в API.

## Запуск локально (Docker)

1) Создай `.env`:
- `cp .env.example .env`
- заполни `JWT_SECRET` и `TELEGRAM_BOT_TOKEN` (для бота обязательно)

2) Подними сервисы:
- `make up`

3) Прогони миграции:
- `make migrate-up`

Проверка API:
- `curl http://localhost:8080/health`

UI:
- открыть `http://localhost:5173`

## Telegram bot

1) Создай бота через `@BotFather`, возьми токен.
2) В `.env` установи `TELEGRAM_BOT_TOKEN=...`
3) Запусти:
- `make bot` (или `make up`, если уже поднято)

Сценарий:
- `/start`
- отправь любое текстовое сообщение (например: `Посмотреть Интерстеллар`)
- выбери категорию (inline)
- выбери комнаты (inline, множественный выбор)
- нажми `Готово` — бот создаст активность через API.

## Telegram Mini App

MVP поддерживает:
- авторизацию через `POST /auth/telegram-webapp` (валидирует `init_data`, если задан `TELEGRAM_BOT_TOKEN`)
- dev режим: `init_data=dev` (если `DEV_AUTH_ENABLED=true`)

## Основные endpoints (MVP)

Public:
- `GET /health`
- `POST /auth/telegram`
- `POST /auth/telegram-webapp`

Auth-required:
- Rooms: `POST /rooms`, `GET /rooms`, `GET /rooms/{room_id}`, `GET /rooms/{room_id}/members`
- Test members: `POST /rooms/{room_id}/test-members`, `GET /rooms/{room_id}/test-members`, `DELETE /test-members/{test_member_id}`
- Activity groups: `POST /activity-groups`, `GET /activity-groups`, `PATCH /activity-groups/{id}`, `DELETE /activity-groups/{id}`
- Activities: `POST /activities`, `GET /activities`, `PATCH /activities/{id}`, `DELETE /activities/{id}`, `PATCH /activities/{id}/visibility`
- Room activities: `GET /rooms/{room_id}/activities`
- Swipes: `POST /rooms/{room_id}/activities/{activity_id}/swipes`
- Matches: `GET /rooms/{room_id}/matches`, `GET /matches/{match_id}`

## Основной пользовательский сценарий

1) Авторизация (WebApp или Bot).
2) Создать комнату (pair/group).
3) Создать группу активностей (например “Кино”).
4) Создать активность и открыть её для комнаты.
5) Добавить `test members` (для проверки логики).
6) Голосовать like/dislike (за себя и за test member).
7) Когда likes > members/2 — API создаст `match` и сохранит в историю.

## Тестовый режим

- В комнате можно создавать `test members` — они участвуют в `members_count`.
- В WebApp можно голосовать от имени test member (actor selection).
- Bot не использует test members (но WebApp может).

## Что дальше расширять

- Реальные инвайты (`/rooms/{room_id}/invite` + `/rooms/join`) вместо MVP-заглушки.
- Нормальные “сессии выбора” и порядок показа карточек.
- Роли/приглашения/статусы участников.
- Глобальные каталоги активностей/шаблоны/рекомендации.
- Нотификации о матчах (bot, push).
- Аудит/аналитика, rate limiting, observability.
