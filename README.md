# ScaleModelsHub

Веб-приложение для коллекционирования масштабных моделей техники: каталог моделей с гибкими
параметрами, личный гараж, загрузка фотографий и админ-панель для ведения справочников.

Backend — Go (Gin) + PostgreSQL, frontend — React (сборка на esbuild), деплой — Docker + GitHub Actions.

## Оглавление

- [Возможности](#возможности)
- [Технологический стек](#технологический-стек)
- [Архитектура](#архитектура)
- [Быстрый старт](#быстрый-старт)
  - [Предварительные требования](#предварительные-требования)
  - [Переменные окружения](#переменные-окружения)
  - [Запуск](#запуск)
- [API](#api)
- [Безопасность](#безопасность)
- [Деплой](#деплой)
- [Релиз](#релиз)
- [Структура проекта](#структура-проекта)
- [Планы по развитию](#планы-по-развитию)

## Возможности

- **Регистрация и вход** — аккаунты пользователей, аутентификация по JWT в HttpOnly cookie
- **Личный гараж** — создание, редактирование и удаление своих моделей
- **Каталог с динамическими параметрами** — категории, подкатегории и набор параметров
  (`string` / `number` / `enum` / `bool`), задаваемый для каждой подкатегории
- **Справочники** — производители (со страной), марки, масштабы (со значением и цветом)
- **Загрузка фото** — до N изображений на модель, авто-поворот по EXIF, ресайз до 1200 px
  и конвертация в JPEG (q85)
- **Лента моделей** — фильтрация по параметрам и справочникам, пагинация
- **Статистика** — сводки по пользователю и по всей коллекции для админа
- **Админ-панель** — управление всеми справочниками (CRUD)
- **Swagger** — интерактивная документация API (доступна только в dev-режиме)

## Технологический стек

**Backend**
- Go 1.25, веб-фреймворк [Gin](https://github.com/gin-gonic/gin)
- PostgreSQL через [pgx/v5](https://github.com/jackc/pgx)
- Миграции — [goose](https://github.com/pressly/goose) (читаются с диска в рантайме)
- Аутентификация — [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt), пароли — `bcrypt`
- Ограничение частоты — `golang.org/x/time/rate`
- Обработка изображений — [disintegration/imaging](https://github.com/disintegration/imaging)
- Документация API — [swaggo](https://github.com/swaggo/swag)

**Frontend**
- React 18, React Router 6
- Сборка — [esbuild](https://esbuild.github.io/) (собственные скрипты `scripts/*.js`)
- Данные — [TanStack Query](https://tanstack.com/query)
- Формы и валидация — React Hook Form + Zod
- Качество кода — ESLint + Prettier

**Инфраструктура**
- PostgreSQL 15
- Docker (multi-stage образы backend и frontend)
- Docker Compose (dev и prod)
- GitHub Actions + GHCR (сборка и публикация образов)

## Архитектура

Слоистая архитектура с зависимостями «снаружи внутрь»:

- **cmd** — точка входа (`cmd/main.go`): загрузка конфига, сборка приложения, запуск HTTP-сервера
- **internal/config** — чтение и валидация переменных окружения
- **internal/app** — сборка зависимостей (пул БД, миграции, репозитории, сервисы, хендлеры, лимитеры)
- **internal/delivery** — транспортный слой:
  - `router` — маршруты Gin
  - `handlers/*` — HTTP-хендлеры по доменам (auth, catalog, models, users, admin, health)
  - `middleware` — auth, CSRF, CORS, rate limit, logger, recoverer, request-id
  - `httpx` — helpers для ответов и разбора параметров
  - `server` — `http.Server` с graceful shutdown
- **internal/services** — бизнес-логика (auth, user, catalog, parameter, model, upload)
- **internal/repos** — доступ к данным (по репозиторию на сущность + `db` для пула, миграций, транзакций)
- **internal/models** — доменные модели
- **pkg/logger** — структурированный логгер с ротацией файла

Миграции и порядок применения — `internal/repos/db/migrations/*.sql` (goose).

## Быстрый старт

### Предварительные требования

- **Go 1.25+**
- **Node.js 22+**
- **Docker** (для PostgreSQL) или локальный **PostgreSQL 15**
- **Make** (опционально, для удобных команд)

### Переменные окружения

Скопируйте шаблон и заполните значения:

```shell
cp .env.example .env
```

| Переменная | По умолчанию | Обязательна | Описание |
| --- | --- | :---: | --- |
| `DB_HOST` | `postgres` | нет | Хост PostgreSQL (локально — `localhost`) |
| `DB_PORT` | `5432` | нет | Порт PostgreSQL |
| `DB_USER` | — | **да** | Пользователь БД |
| `DB_PASSWORD` | — | нет | Пароль БД |
| `DB_NAME` | — | **да** | Имя БД |
| `JWT_SECRET` | — | **да** | Секрет подписи JWT (≥ 32 символов; в production ≥ 64) |
| `ADMIN_USERNAME` | — | **да** | Логин админа (создаётся при старте) |
| `ADMIN_PASSWORD` | — | **да** | Пароль админа |
| `ENV` | `development` | нет | `development` или `production` |
| `LOG_LEVEL` | `INFO` | нет | `DEBUG` / `INFO` / `WARN` / `ERROR` |
| `LOG_FILE` | `/app/logs/app.log` | нет | Путь к файлу лога (пусто — только stdout) |
| `FRONTEND_ORIGIN` | `http://localhost:5173` | нет | Origin фронтенда для CORS |
| `BACKEND_PORT` | `8080` | нет | Порт HTTP-сервера |
| `UPLOAD_DIR` | `/app/uploads` | нет | Каталог загруженных изображений |
| `MIGRATIONS_DIR` | `/app/migrations` | нет | Каталог goose-миграций |
| `MAX_UPLOAD_SIZE_MB` | `5` | нет | Максимальный размер одного изображения |
| `MAX_IMAGES_PER_MODEL` | `5` | нет | Максимум изображений на модель |
| `READ_TIMEOUT_SEC` | `15` | нет | Read timeout сервера |
| `WRITE_TIMEOUT_SEC` | `60` | нет | Write timeout сервера |

Дополнительно `.env.example` содержит `POSTGRES_*` — они нужны только контейнеру PostgreSQL в dev-compose.

### Запуск

**1. Клонировать репозиторий**

```shell
git clone https://github.com/<username>/ScaleModelsHub
cd ScaleModelsHub
```

**2. Подготовить окружение**

```shell
cp .env.example .env
# отредактируйте .env: DB_*, JWT_SECRET, ADMIN_*, MIGRATIONS_DIR=./internal/repos/db/migrations, UPLOAD_DIR=./uploads
```

**3. Поднять PostgreSQL**

```shell
docker compose up -d postgres
```

**4. Запустить backend** (миграции применяются автоматически при старте)

```shell
make run
# или: go run ./cmd
```

**5. Запустить frontend** (dev-сервер на `http://localhost:3000`, проксирует `/api` и `/uploads` на backend)

```shell
cd frontend
npm ci
npm run dev
```

**6. Swagger** (только в режиме `development`): `http://localhost:8080/swagger/index.html`

### Полезные команды (Makefile)

```shell
make run     # запуск backend
make build   # сборка бинарника в bin/api
make test    # go test ./... -race
make cover   # тесты с покрытием (coverage.html)
make swag    # генерация swagger-документации
make tidy    # go mod tidy
make fmt     # gofmt -w .
make lint    # go vet ./...
```

## API

Базовый путь — `/api`. Аутентификация — по cookie `access_token`; для изменяющих запросов
(`POST`/`PUT`/`DELETE`) требуется заголовок `X-CSRF-Token`, дублирующий cookie `csrf_token`.

**Health и статика**

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/health` | Проверка живости (пинг БД) |
| `GET` | `/uploads/*` | Отдача загруженных изображений |

**Аутентификация** (`/api/auth`)

| Метод | Путь | Описание |
| --- | --- | --- |
| `POST` | `/api/auth/register` | Регистрация |
| `POST` | `/api/auth/login` | Вход |
| `POST` | `/api/auth/logout` | Выход |
| `GET` | `/api/auth/me` | Текущий пользователь |

**Каталог** (требуется вход)

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/categories` | Категории |
| `GET` | `/api/categories/:id/subcategories` | Подкатегории категории |
| `GET` | `/api/subcategories/:id/parameters` | Параметры подкатегории |
| `GET` | `/api/manufacturers` | Производители |
| `GET` | `/api/marques` | Марки |
| `GET` | `/api/scales` | Масштабы |

**Модели** (требуется вход)

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/models` | Список с фильтрами и пагинацией |
| `GET` | `/api/models/:id` | Модель по id |
| `POST` | `/api/models` | Создать модель |
| `PUT` | `/api/models/:id` | Обновить модель |
| `DELETE` | `/api/models/:id` | Удалить модель |
| `POST` | `/api/models/:id/images` | Загрузить изображения |
| `DELETE` | `/api/models/:id/images/:image_id` | Удалить изображение |

**Пользователь** (требуется вход)

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/users/me` | Профиль |
| `PUT` | `/api/users/me` | Обновить профиль |
| `PUT` | `/api/users/me/password` | Сменить пароль |
| `GET` | `/api/users/me/stats` | Статистика пользователя |
| `GET` | `/api/users/me/models` | Мои модели |

**Админ** (требуется роль `admin`)

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/admin/stats` | Общая статистика |
| `POST`/`PUT`/`DELETE` | `/api/admin/categories` | CRUD категорий |
| `POST`/`PUT`/`DELETE` | `/api/admin/subcategories` | CRUD подкатегорий |
| `POST`/`PUT`/`DELETE` | `/api/admin/parameters` | CRUD параметров |
| `POST`/`PUT`/`DELETE` | `/api/admin/manufacturers` | CRUD производителей |
| `POST`/`PUT`/`DELETE` | `/api/admin/marques` | CRUD марок |
| `POST`/`PUT`/`DELETE` | `/api/admin/scales` | CRUD масштабов |

## Безопасность

- Пароли хранятся как `bcrypt`-хеши (cost 12)
- JWT (TTL 24 ч) передаётся в HttpOnly cookie `access_token`
- Защита от CSRF — double-submit: cookie `csrf_token` + заголовок `X-CSRF-Token`
- Ограничение частоты запросов (`golang.org/x/time/rate`): глобально 200/мин,
  логин 5/мин, регистрация 3/мин, создание модели 20/мин, загрузка изображений 10/мин
- CORS — строгий whitelist по `FRONTEND_ORIGIN`
- Загрузка изображений — проверка MIME (`jpeg`/`png`/`webp`), ресайз и перекодирование в JPEG
- `JWT_SECRET` — минимум 32 символа, в production — минимум 64

## Деплой

Приложение поставляется двумя Docker-образами:

- `scale-models-hub-backend` — Go-бинарник (Alpine, non-root, миграции в образе)
- `scale-models-hub-frontend` — статика React, раздаётся nginx с проксированием `/api` и `/uploads`

Образы публикуются в **GHCR** (`ghcr.io/<owner>/...`), на сервере поднимаются через
[`docker-compose.prod.yml`](docker-compose.prod.yml) с файлом переменных `.env`.

Пошаговая инструкция по деплою и обновлению — в [RELEASE.md](RELEASE.md).

## Релиз

Релиз выполняется автоматически при пуше тега вида `vX.Y.Z` (см.
[`.github/workflows/release.yml`](.github/workflows/release.yml)):

1. **test** — проверка формата тега, `go test ./... -race`, сборка фронтенда
2. **publish** — сборка и публикация обоих образов в GHCR (теги: `{{version}}`, `{{major}}.{{minor}}`, `sha-…`, `latest`)
3. **github-release** — создание GitHub Release с автогенерируемыми заметками

Подробное описание процесса — в [RELEASE.md](RELEASE.md).

## Структура проекта

```text
.
├── cmd/                     # точка входа (main.go)
├── internal/
│   ├── app/                 # сборка зависимостей приложения
│   ├── apperr/              # типы и конструкторы ошибок
│   ├── config/              # конфигурация из переменных окружения
│   ├── delivery/            # транспортный слой
│   │   ├── handlers/        # HTTP-хендлеры по доменам
│   │   ├── httpx/           # helpers ответов и параметров
│   │   ├── middleware/      # auth, csrf, cors, ratelimit, logger, ...
│   │   ├── router/          # маршруты Gin
│   │   └── server/          # HTTP-сервер с graceful shutdown
│   ├── models/              # доменные модели
│   ├── repos/               # репозитории и работа с БД
│   │   └── db/migrations/   # goose-миграции (*.sql)
│   └── services/            # бизнес-логика
├── pkg/logger/              # структурированный логгер
├── frontend/
│   ├── public/              # статика (index.html, favicon.svg)
│   ├── scripts/             # dev/build/preview на esbuild
│   └── src/                 # исходники React
├── docs/                    # сгенерированная swagger-документация
├── Dockerfile               # образ backend
├── frontend/Dockerfile      # образ frontend (nginx)
├── docker-compose.yml       # dev (PostgreSQL)
├── docker-compose.prod.yml  # prod (postgres + backend + frontend)
└── .github/workflows/       # CI/CD (release.yml)
```
