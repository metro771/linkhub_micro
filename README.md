# 🔗 LinkHub — URL Shortener + Auth Microservices (Go, gRPC, Docker)

![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=for-the-badge&logo=go)
![gRPC](https://img.shields.io/badge/gRPC-Enabled-4DB6AC?style=for-the-badge&logo=grpc)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker)
![Postgres](https://img.shields.io/badge/PostgreSQL-Database-336791?style=for-the-badge&logo=postgresql)
![Redis](https://img.shields.io/badge/Redis-Cache-DC382D?style=for-the-badge&logo=redis)

---

## 🧠 О проекте

**LinkHub** — это микросервисная система на Go, состоящая из двух сервисов:

- **Auth Service** — регистрация, логин и проверка JWT-токенов через gRPC  
- **LinkHub Service** — сокращение ссылок, их хранение и редирект с авторизацией  

Проект спроектирован по принципам **Clean Architecture** и **DDD (Domain-Driven Design)**,  
а также использует **Docker Compose** для оркестрации сервисов и баз данных.

---

## ⚙️ Технологии

| Компонент | Используется для |
|------------|------------------|
| **Golang (1.23+)** | основная логика микросервисов |
| **gRPC** | взаимодействие между `auth` и `linkhub` |
| **Fiber** | REST API слой для LinkHub |
| **PostgreSQL** | хранение пользователей и ссылок |
| **Redis** | кэширование ссылок |
| **Goose** | миграции базы данных |
| **JWT** | аутентификация пользователей |
| **Docker Compose** | контейнеризация и запуск всего проекта |

---

## 🚀 Быстрый старт

1️⃣ Клонируй репозиторий:
```bash
git clone https://github.com/metro771/linkhub-auth-microservices.git
cd linkhub-auth-microservices/deploy


2️⃣ Запусти проект
docker compose up -d --build


3️⃣ После запуска будут доступны:
| Сервис                  | Назначение                | Адрес                   |
| ----------------------- | ------------------------- | ----------------------- |
| **Auth Service (gRPC)** | регистрация / авторизация | `:50051`                |
| **LinkHub API**         | REST API                  | `http://localhost:8088` |
| **PostgreSQL**          | БД для ссылок             | `localhost:5432`        |
| **Redis**               | Кэш                       | `localhost:6379`        |


🧩 Основные эндпоинты (LinkHub)
🔐 Аутентификация
| Метод  | Endpoint           | Описание                        |
| ------ | ------------------ | ------------------------------- |
| `POST` | `/api/v1/register` | регистрация нового пользователя |
| `POST` | `/api/v1/login`    | логин, получение JWT            |

работа со ссылками:
| Метод  | Endpoint            | Описание                               |
| ------ | ------------------- | -------------------------------------- |
| `POST` | `/api/v1/reg/links` | создание короткой ссылки (нужен токен) |
| `GET`  | `/api/v1/:code`     | редирект по короткому коду             |


🧱 Архитектура
┌────────────────────┐
│     Auth Service   │
│ gRPC (JWT, Users)  │
└────────┬───────────┘
         │
         │ gRPC
         ▼
┌────────────────────┐
│   LinkHub Service  │── REST API
│ Short links, Redis │
└────────┬───────────┘
         │
  PostgreSQL + Redis




🧰 Миграции
Для миграций используется Goose:
# Пример для linkhub
goose -dir ./migrations postgres "postgres://metro:secret_pass@linkhub_postgres:5432/linkhub_db?sslmode=disable" up

# Для auth
goose -dir ./migrations postgres "postgres://metro:secret_pass@auth_postgres:5432/auth_db?sslmode=disable" up