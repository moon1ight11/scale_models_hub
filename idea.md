# Техническое задание: ScaleModelsHub

## 1. Общее описание

ScaleModelsHub — веб-приложение для коллекционирования масштабных моделей
техники. Пользователи ведут личный гараж, просматривают общую ленту всех
моделей, фильтруют и сортируют по параметрам.

Название: ScaleModelsHub
Язык интерфейса: русский
Тема: тёмная, металлик с красным акцентом
Репозиторий: scalemodelshub

### 1.1. Роли

- Гость — видит страницу аутентификации, всё остальное требует входа
- Пользователь (role=user) — ведёт свой гараж, смотрит общую ленту,
  редактирует только свои модели
- Админ (role=admin) — всё, что пользователь, плюс админка:
  управление категориями, подкатегориями, параметрами, марками,
  масштабами; может удалять любые модели

### 1.2. Ключевые сценарии

- Регистрация и вход по username + password
- Просмотр общей ленты моделей с фильтрами, сортировкой, пагинацией
- Просмотр детальной карточки модели в модалке
- Добавление модели в личный гараж (с фото до 5 штук и динамическими
  параметрами в зависимости от подкатегории)
- Редактирование и удаление своих моделей
- Просмотр статистики в личном кабинете
- Админ: CRUD справочников через отдельный UI

### 1.3. Принципы

- Одна команда запуска: `docker compose up -d --build`
- JWT в HttpOnly cookie + CSRF-защита
- Справочники (категории, подкатегории, параметры, марки, масштабы)
  управляются только админом
- Динамические параметры модели — JSONB, валидируются по
  parameter_defs подкатегории
- Фото хранятся локально в /uploads, имена — UUID
- Общая лента — все модели всех пользователей, без модерации

---

## 2. Архитектура

### 2.1. Компоненты

Nginx (единая точка входа, порт 80):
- /            → frontend (SPA, статика)
- /api/*       → backend (порт 8080)
- /uploads/*   → backend (статика фото, public)
- /swagger/*   → backend (только в dev)

Backend (Go):
- HTTP API на Gin
- Services (бизнес-логика)
- Repositories (pgx, чистый SQL)
- JWT в HttpOnly cookie + CSRF
- Загрузка и ресайз фото
- Раздача /uploads

PostgreSQL 15 — единственная БД, том pgdata.

Frontend (React):
- SPA на Vite
- CSS Modules
- fetch + useState (без Redux)
- React Router v6
- Context для авторизации

### 2.2. Структура репозитория

scalemodelshub/
├── backend/
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── config/          — загрузка ENV
│   │   ├── logger/          — кастомный логгер
│   │   ├── db/              — подключение pgx, goose
│   │   ├── models/          — доменные структуры
│   │   ├── repositories/    — SQL-запросы
│   │   ├── services/        — бизнес-логика
│   │   ├── handlers/        — HTTP-хендлеры
│   │   ├── middleware/      — auth, csrf, cors, logger, ratelimit
│   │   ├── upload/          — загрузка фото, ресайз
│   │   ├── validator/       — валидация
│   │   └── apperr/          — типы ошибок
│   ├── migrations/          — goose SQL
│   ├── uploads/             — фото (volume)
│   ├── static/placeholder.jpg
│   ├── go.mod, go.sum, Dockerfile
├── frontend/
│   ├── src/
│   │   ├── api/             — fetch-обёртки
│   │   ├── types/           — TS-типы API (вручную)
│   │   ├── context/         — AuthContext
│   │   ├── router/          — маршруты, guards
│   │   ├── pages/           — страницы
│   │   ├── components/      — переиспользуемые
│   │   ├── hooks/           — кастомные хуки
│   │   ├── utils/           — утилиты
│   │   ├── styles/          — глобальные стили, переменные
│   │   ├── App.jsx, main.jsx
│   ├── public/
│   ├── index.html, vite.config.js, Dockerfile
├── nginx/nginx.conf
├── docker-compose.yml
├── .env.example
├── .github/workflows/ci.yml
├── TZ.md
├── ROADMAP.md
└── README.md

Примечание: в исходном ТЗ фронт на JSX (без TypeScript). Оставляем JSX,
но добавляем JSDoc-комментарии к функциям API. Типы — в types/api.js
в виде JSDoc-typedef.

### 2.3. Технологический стек

Backend:
- Go 1.22+
- Gin (github.com/gin-gonic/gin)
- pgx/v5 (jackc/pgx) — чистый SQL, без ORM
- goose (pressly/goose) — миграции
- golang-jwt/jwt/v5 — JWT HS256
- bcrypt (golang.org/x/crypto)
- google/uuid — v4
- go-playground/validator/v10
- golang.org/x/time/rate — rate limit
- disintegration/imaging — ресайз фото
- swaggo/swag — Swagger
- log/slog + кастомная обёртка
- testify, testcontainers-go — тесты
- golangci-lint

Frontend:
- React 18
- Vite 5
- JSX (без TypeScript)
- React Router v6
- CSS Modules
- fetch + useState/useEffect
- Context API для авторизации
- Никакого Redux, никакого React Query

Инфраструктура:
- Docker + Docker Compose
- Nginx (reverse proxy + static)
- GitHub Actions (CI: lint + test backend)

### 2.4. Потоки данных

Регистрация/вход:
1. Frontend → POST /api/auth/register (JSON, credentials: include)
2. Backend валидирует, хэширует пароль, создаёт user, генерит JWT
3. Backend ставит две cookie: access_token (HttpOnly, SameSite=Lax),
   csrf_token (не HttpOnly, SameSite=Lax)
4. Frontend читает csrf_token из document.cookie, кладёт в Context
5. Frontend редиректит на /

Любой мутирующий запрос:
1. fetch-обёртка добавляет заголовок X-CSRF-Token из Context
2. Backend middleware сравнивает с cookie csrf_token
3. Не совпало → 403 FORBIDDEN

Добавление модели:
1. Frontend → POST /api/models (JSON с параметрами)
2. Backend валидирует, создаёт запись, возвращает 201 с model.id
3. Frontend → POST /api/models/{id}/images (multipart, до 5 файлов
   за раз или по одному)
4. Backend ресайзит каждое фото до 1200px по большей стороне,
   конвертирует в JPEG (quality 85), сохраняет под UUID-именем
   в /uploads/models/{uuid}.jpg, создаёт записи в model_images
5. Frontend редиректит на /garage

Раздача фото:
- Nginx проксирует /uploads/* на backend, который раздаёт файлы
  без auth (публично)
- Имена файлов — UUID, перебор нерелевантен

---

## 3. Модель данных (PostgreSQL)

### 3.1. Общие правила

- Все ID — BIGSERIAL PRIMARY KEY
- created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
- updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() (где нужно), триггер
- Soft delete не используется (hard delete с каскадами)
- Enum-значения — CHECK constraint
- JSONB для параметров и опций

### 3.2. Триггер updated_at

Функция set_updated_at() на plpgsql, при UPDATE присваивает
NEW.updated_at = NOW(). Привязывается к таблицам users и models.

### 3.3. Таблица users

- id — BIGSERIAL PRIMARY KEY
- username — VARCHAR(50) UNIQUE NOT NULL
- phone — VARCHAR(20) NULL
- city — VARCHAR(100) NULL
- password_hash — TEXT NOT NULL
- role — VARCHAR(20) NOT NULL DEFAULT 'user'
  CHECK (role IN ('user','admin'))
- created_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()
- updated_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()

Индексы: idx_users_username (уже уникальный).

### 3.4. Таблица categories

- id — BIGSERIAL PRIMARY KEY
- name — VARCHAR(100) NOT NULL
- slug — VARCHAR(100) UNIQUE NOT NULL
- created_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()

### 3.5. Таблица subcategories

- id — BIGSERIAL PRIMARY KEY
- category_id — BIGINT NOT NULL REFERENCES categories(id) ON DELETE CASCADE
- name — VARCHAR(100) NOT NULL
- slug — VARCHAR(100) UNIQUE NOT NULL
- created_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()

Индексы: idx_subcategories_category_id.

### 3.6. Таблица parameter_defs

- id — BIGSERIAL PRIMARY KEY
- subcategory_id — BIGINT NOT NULL REFERENCES subcategories(id)
  ON DELETE CASCADE
- name — VARCHAR(100) NOT NULL
- type — VARCHAR(20) NOT NULL
  CHECK (type IN ('string','number','enum','bool'))
- options — JSONB NULL — только для type='enum', массив строк
- unit — VARCHAR(50) NULL — единица измерения (мм, кг, шт)
- is_filterable — BOOLEAN NOT NULL DEFAULT TRUE
- sort_order — INT NOT NULL DEFAULT 0

Индексы: idx_parameter_defs_subcategory_id.

### 3.7. Таблица brands

- id — BIGSERIAL PRIMARY KEY
- category_id — BIGINT NOT NULL REFERENCES categories(id) ON DELETE CASCADE
- name — VARCHAR(100) NOT NULL
- country — VARCHAR(100) NULL

Индексы: idx_brands_category_id.
Уникальность: UNIQUE (category_id, name) — чтобы не было дублей
марок в одной категории.

### 3.8. Таблица scales

- id — BIGSERIAL PRIMARY KEY
- value — VARCHAR(20) UNIQUE NOT NULL (например, «1:43»)

### 3.9. Таблица models

- id — BIGSERIAL PRIMARY KEY
- user_id — BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE
- category_id — BIGINT NOT NULL REFERENCES categories(id)
- subcategory_id — BIGINT NOT NULL REFERENCES subcategories(id)
- brand_id — BIGINT NOT NULL REFERENCES brands(id)
- scale_id — BIGINT NOT NULL REFERENCES scales(id)
- name — VARCHAR(200) NOT NULL
- description — TEXT NULL
- parameters — JSONB NOT NULL DEFAULT '{}'
- created_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()
- updated_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()

Триггер: models_updated_at BEFORE UPDATE.
Индексы:
- idx_models_user_id
- idx_models_category_id
- idx_models_subcategory_id
- idx_models_brand_id
- idx_models_scale_id
- idx_models_created_at (для сортировки по дате)
- idx_models_name (для сортировки по названию)
- idx_models_parameters GIN (для фильтрации по параметрам)

Все FK без ON DELETE каскада (RESTRICT по умолчанию) — админ не может
удалить категорию/подкатегорию/марку/масштаб, если они используются
в моделях. При попытке — 409 CONFLICT с сообщением.

### 3.10. Таблица model_images

- id — BIGSERIAL PRIMARY KEY
- model_id — BIGINT NOT NULL REFERENCES models(id) ON DELETE CASCADE
- file_path — TEXT NOT NULL
- sort_order — INT NOT NULL DEFAULT 0
- created_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()

Индексы: idx_model_images_model_id.

Ограничение: не более 5 фото на модель (проверяется в сервисе).

### 3.11. Диаграмма связей (текстом)

users 1 — ∞ models
categories 1 — ∞ subcategories
categories 1 — ∞ brands
subcategories 1 — ∞ parameter_defs
categories 1 — ∞ models
subcategories 1 — ∞ models
brands 1 — ∞ models
scales 1 — ∞ models
models 1 — ∞ model_images

### 3.12. Миграции (goose)

Файлы в backend/migrations/:
- 00001_init_schema.sql — все таблицы, индексы, триггеры, функция
  set_updated_at
- 00002_seed_scales.sql — 15 предзаполненных масштабов
- 00003_seed_categories.sql — 7 категорий
- 00004_seed_examples.sql — 2-3 примера подкатегорий и параметров
- 00005_seed_admin.sql — админ из ENV (ADMIN_USERNAME, ADMIN_PASSWORD)

---

## 4. Справочники: предзаполнение

### 4.1. Масштабы

1:8, 1:12, 1:18, 1:24, 1:32, 1:43, 1:64, 1:72, 1:87, 1:100,
1:144, 1:200, 1:350, 1:700, 1:1000

### 4.2. Категории

Автомобили (avtomobili), Мотоциклы (motocikly), Танки (tanki),
Самолёты (samolety), Корабли (korabli), Грузовики (gruzoviki),
Спецтехника (spectehnika)

### 4.3. Примеры подкатегорий и параметров

Автомобили → Легковые (legkovye):
- Год выпуска (number, unit: год, filterable)
- Цвет (string, filterable)
- Количество дверей (enum: 2, 3, 4, 5, filterable)
- Материал (enum: металл, пластик, смола, filterable)

Автомобили → Спорткары (sportkary):
- Год выпуска (number, filterable)
- Цвет (string, filterable)
- Максимальная скорость (number, unit: км/ч, filterable)

Танки → Средние (srednie):
- Год выпуска (number, filterable)
- Страна-производитель (string, filterable)
- Калибр (number, unit: мм, filterable)

Остальные категории — пустые, админ наполнит через UI.

### 4.4. Марки

Не предзаполняем — админ добавляет через UI. Для тестового сценария
можно вручную добавить 2-3 марки после запуска.

---

## 5. API-контракт

### 5.0. Общие правила

Базовый префикс: /api

Формат: JSON, Content-Type: application/json; charset=utf-8

Аутентификация: HttpOnly cookie access_token (JWT HS256, TTL 24ч).
CSRF: cookie csrf_token (не HttpOnly) + заголовок X-CSRF-Token
для POST/PUT/DELETE/PATCH.

Коды ответов:
- 200 — успех
- 201 — создано
- 204 — успех без тела
- 400 — ошибка валидации
- 401 — не авторизован
- 403 — нет прав или CSRF не совпал
- 404 — не найдено
- 409 — конфликт
- 413 — файл слишком большой
- 429 — rate limit
- 500 — внутренняя ошибка

Единый формат ошибки:
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Поле username обязательно",
    "details": { "username": "required" }
  }
}

Коды: VALIDATION_ERROR, UNAUTHORIZED, FORBIDDEN, NOT_FOUND,
CONFLICT, PAYLOAD_TOO_LARGE, RATE_LIMITED, INTERNAL_ERROR.

Пагинация (списки):
- Параметры: page (default 1), limit (default 10, max 100)
- Ответ: { items[], total, page, limit }

Даты: RFC3339 UTC для timestamp, YYYY-MM-DD для дат.

ID: целые числа (int64).

### 5.1. Аутентификация

POST /api/auth/register — публичный.
Тело: username (3–50, [a-zA-Z0-9_]), phone (опционально),
city (опционально), password (мин 8, буква+цифра),
confirm_password.
Ответ 201: { user: { id, username, phone, city, role,
created_at } }.
Cookie: access_token (HttpOnly), csrf_token.
409 если username занят.

POST /api/auth/login — публичный.
Тело: username, password.
Ответ 200: тот же user.
Cookie: те же.
Rate limit 5/мин на IP.
401 если неверные данные (единое сообщение).

POST /api/auth/logout — авторизованный.
Ответ 204, cookie очищены.

GET /api/auth/me — авторизованный.
Ответ 200: { user: {...} }.

### 5.2. Справочники (чтение)

GET /api/categories — публичный (или авторизованный? делаем
авторизованный, чтобы не светить структуру гостям).
Ответ 200: { items: [{ id, name, slug, created_at }] }.

GET /api/categories/{id}/subcategories — авторизованный.
Ответ 200: { items: [{ id, category_id, name, slug }] }.

GET /api/subcategories/{id}/parameters — авторизованный.
Ответ 200: { items: [{ id, subcategory_id, name, type, options,
unit, is_filterable, sort_order }] }.

GET /api/brands?category_id={id} — авторизованный.
Ответ 200: { items: [{ id, category_id, name, country }] }.

GET /api/scales — авторизованный.
Ответ 200: { items: [{ id, value }] }.

### 5.3. Справочники (админ)

Все ручки требуют role=admin.

POST /api/admin/categories
Тело: { name, slug }
201: объект категории. 409 если slug занят.

PUT /api/admin/categories/{id}
Тело: { name, slug } (опционально)

DELETE /api/admin/categories/{id}
204. 409 если есть подкатегории, марки или модели.

Аналогично для subcategories (с полем category_id), brands
(с category_id и country), scales (только value).

POST /api/admin/parameters
Тело: { subcategory_id, name, type, options?, unit?,
is_filterable?, sort_order? }
Валидация: если type=enum, options обязателен и это массив строк.

PUT /api/admin/parameters/{id}
DELETE /api/admin/parameters/{id} — 204.
При удалении параметра — из parameters всех моделей этой
подкатегории ключ удаляется (в сервисе, в транзакции).

### 5.4. Модели

GET /api/models — общая лента, авторизованный.
Параметры:
- page, limit
- sort — created_at_desc (default), created_at_asc,
  name_asc, name_desc
- category_id, subcategory_id, brand_id, scale_id
- param_<parameter_id> — точное совпадение (для enum, string, bool)
- param_<parameter_id>_from, param_<parameter_id>_to —
  диапазон (для number)
- search — поиск по name (ILIKE)

Ответ 200:
{
  items: [
    {
      id, name, description,
      category: { id, name, slug },
      subcategory: { id, name, slug },
      brand: { id, name, country },
      scale: { id, value },
      parameters: { ... },
      images: [{ id, file_path, sort_order }],
      owner: { id, username, city },
      created_at, updated_at
    }
  ],
  total, page, limit
}

GET /api/models/{id} — авторизованный.
То же, что элемент items, но с полным описанием и всеми фото.

POST /api/models — авторизованный.
Тело:
{
  category_id, subcategory_id, brand_id, scale_id,
  name, description?,
  parameters: { ... }
}
Валидация:
- subcategory принадлежит category
- brand принадлежит category
- parameters соответствует parameter_defs подкатегории:
  - все обязательные ключи присутствуют (все parameter_defs
    этой подкатегории)
  - типы совпадают (number → число, enum → значение из options,
    bool → true/false, string → строка)
Ответ 201: объект модели с id.

PUT /api/models/{id} — автор или админ.
Тело как POST, все поля опциональны.
403 если не автор и не админ.

DELETE /api/models/{id} — автор или админ.
204. Каскадно удаляются model_images и файлы с диска.

POST /api/models/{id}/images — автор или админ.
multipart/form-data, поля: files[] (до 5 файлов за раз, но суммарно
не более 5 на модель).
Валидация: JPEG/PNG/WebP, до 5 МБ каждое.
Backend: ресайз до 1200px по большей стороне, конвертация в JPEG
(quality 85), сохранение /uploads/models/{uuid}.jpg.
Ответ 200: { items: [{ id, file_path, sort_order }] }.
413 если файл больше 5 МБ.
400 если формат не поддерживается.
409 если суммарно больше 5 фото.

DELETE /api/models/{id}/images/{image_id} — автор или админ.
204. Файл удаляется с диска.

### 5.5. Пользователь

GET /api/users/me — авторизованный.
Ответ 200: { user: {...} }.

PUT /api/users/me — авторизованный.
Тело: username?, phone?, city?.
409 если username занят.

GET /api/users/me/stats — авторизованный.
Ответ 200:
{
  total_models,
  by_category: [{ category_id, category_name, count }],
  by_subcategory: [{ subcategory_id, subcategory_name,
                     category_name, count }],
  by_scale: [{ scale_id, scale_value, count }],
  by_year: [{ year, count }]
}

GET /api/users/me/models — личный гараж.
Те же параметры, что у /api/models, но всегда только свои модели.
Дополнительно: sort=updated_at_desc/asc.

### 5.6. Служебные

GET /health — публичный.
200: { status: "ok", db: "ok" }.

GET /swagger/* — только в dev (ENV=development).
## 6. Аутентификация и безопасность

### 6.1. JWT и cookie

Алгоритм: HS256. Секрет — ENV JWT_SECRET (минимум 32 символа).
Payload:
- sub — user_id (int64)
- role — "user" | "admin"
- iat — issued at (Unix)
- exp — expiration (iat + 24ч)

Транспорт: HttpOnly cookie access_token.
Атрибуты:
- HttpOnly
- SameSite=Lax
- Path=/
- Max-Age=86400 (24ч)
- Secure=true только в production

Отдельная cookie csrf_token:
- НЕ HttpOnly (читается JS)
- SameSite=Lax, Path=/, Max-Age=86400, Secure как выше
- Значение — 32 случайных байта в hex (crypto/rand)

### 6.2. CSRF-защита

Double-submit cookie (как в rateBooks):
1. Backend при логине/регистрации ставит cookie csrf_token
2. Frontend читает csrf_token из document.cookie при bootstrap
   и хранит в AuthContext
3. fetch-обёртка добавляет заголовок X-CSRF-Token ко всем
   POST/PUT/DELETE/PATCH
4. Backend middleware на мутирующих методах сравнивает значение
   из заголовка с cookie. Не совпало или пусто → 403 FORBIDDEN.

Освобождены от CSRF-проверки:
- POST /api/auth/register
- POST /api/auth/login

### 6.3. Middleware-цепочка (порядок важен)

1. RequestID — UUID на запрос, в контекст и заголовок X-Request-ID
2. Logger — логирует запрос после завершения
3. Recoverer — ловит панику, отвечает 500
4. CORS — только для FRONTEND_ORIGIN, с Allow-Credentials: true
5. RateLimit — /api/auth/login (5/мин на IP),
   /api/auth/register (3/мин на IP),
   /api/models (POST) (20/мин на user),
   /api/models/{id}/images (10/мин на user),
   глобальный (200/мин на IP)
6. Auth — читает cookie access_token, валидирует JWT,
   кладёт user в контекст
7. CSRF — проверяет заголовок на мутирующих методах
8. RequireAuth — 401, если user нет в контексте
9. RequireAdmin — 403, если role != admin

### 6.4. Rate limiting

Реализация: golang.org/x/time/rate, in-memory map с периодической
очисткой (раз в час).

Лимиты:
- POST /api/auth/login — 5/мин на IP
- POST /api/auth/register — 3/мин на IP
- POST /api/models — 20/мин на user_id
- POST /api/models/{id}/images — 10/мин на user_id
- Глобальный — 200/мин на IP

При превышении — 429 RATE_LIMITED с Retry-After.

### 6.5. Валидация входных данных

Библиотека: go-playground/validator/v10.
Теги: required, email, min, max, uuid, oneof, gte, lte, url.

Дополнительно в сервисах:
- username — только [a-zA-Z0-9_], 3–50
- password — минимум 8 символов, минимум 1 буква + 1 цифра
- slug — только [a-z0-9-], 2–100
- name модели — 1–200
- description — до 5000
- phone — только цифры, +, -, (, ), пробелы, 5–20
- city — 1–100

Динамические параметры модели валидируются отдельно:
- Получить parameter_defs для subcategory_id
- Для каждого def проверить наличие ключа в parameters (для всех def)
- Проверить тип значения:
  - number → JSON number (не строка)
  - string → JSON string, длина 1–500
  - bool → JSON boolean
  - enum → значение входит в options
- Проверить unit (если задан) — просто сохраняем, не валидируем

### 6.6. SQL-инъекции

Только параметризованные запросы через pgx.
Никаких fmt.Sprintf для SQL.
Динамические фильтры (param_xxx) — через плейсхолдеры $1, $2, ...
собранные в слайс args. Для JSONB — оператор @> с параметром
или ->> для конкретного ключа.

Пример подхода (описательно): для каждого фильтра param_<id>=<value>
проверяем, что <id> — целое, тип параметра — из parameter_defs,
и добавляем условие parameters->>$N = $M (для string/enum) или
(parameters->>$N)::numeric BETWEEN $M AND $K (для number).

Значения всегда через параметры, ключи — тоже через параметры
(не подставляем в SQL).

### 6.7. XSS

- Описания моделей — plain text, на фронте рендерится как есть
  через textContent (не innerHTML)
- Markdown не поддерживается (в отличие от rateBooks)
- CSP на Nginx: default-src 'self'; img-src 'self' data:;
  style-src 'self' 'unsafe-inline' https://fonts.googleapis.com;
  font-src 'self' https://fonts.gstatic.com; script-src 'self'

### 6.8. Пароли

bcrypt, cost 12.
При смене пароля — не в MVP (только через админа или пересоздание
аккаунта; см. backlog).

### 6.9. CORS

Разрешён только FRONTEND_ORIGIN (http://localhost:5173 в dev,
https://scalemodelshub.example в prod).
Методы: GET, POST, PUT, DELETE, OPTIONS.
Заголовки: Content-Type, X-CSRF-Token, X-Request-ID.
Allow-Credentials: true.
В production фронт и бэк на одном origin через Nginx.

### 6.10. Загрузка файлов

- Разрешённые MIME: image/jpeg, image/png, image/webp
- Проверка MIME — по содержимому (http.DetectContentType),
  не по расширению
- Максимальный размер файла — 5 МБ (проверяется через
  http.MaxBytesReader)
- Максимум 5 фото на модель (проверка в сервисе перед вставкой)
- Ресайз до 1200px по большей стороне, конвертация в JPEG (quality 85)
- Сохранение с UUID-именем в /uploads/models/{uuid}.jpg
- Оригиналы не сохраняются
- При удалении модели — все файлы удаляются с диска
- При удалении отдельного фото — файл удаляется

---

## 7. Логирование

### 7.1. Формат

Кастомный логгер на базе log/slog с обёрткой.

Формат строки:
[2024-01-01T12:00:00Z] [LEVEL] [component] message key=value key=value

Уровни: DEBUG, INFO, WARN, ERROR.
Уровень — ENV LOG_LEVEL (default INFO).

Вывод:
- INFO/WARN/ERROR → stdout И файл /app/logs/app.log
- DEBUG → только stdout

Ротация: при 100 МБ файл переименовывается в app.log.1
(старый .1 удаляется). Своя реализация, без lumberjack.

### 7.2. Что логируем

HTTP-запросы (middleware, после ответа):
- request_id, method, path, status, duration_ms, user_id (если есть), ip
INFO для 2xx/3xx, WARN для 4xx, ERROR для 5xx.

Аутентификация:
- INFO: успешный вход (user_id), регистрация (user_id)
- WARN: неудачный вход (username без user_id), невалидный CSRF
- INFO: выход

Модели:
- INFO: создание модели (user_id, model_id, category, subcategory)
- INFO: обновление модели (user_id, model_id)
- INFO: удаление модели (user_id, model_id)
- INFO: загрузка фото (user_id, model_id, count, size_total)

Админ-действия:
- INFO: CRUD категорий, подкатегорий, параметров, марок, масштабов
  (admin_id, entity, entity_id, action)

Ошибки:
- ERROR: все 500-е со стектрейсом
- ERROR: ошибки БД (запрос, err) без PII

### 7.3. Чего НЕ логируем

- Пароли
- JWT-токены
- Содержимое cookie
- Полные тела запросов
- Содержимое загружаемых файлов

### 7.4. Интерфейс логгера

Пакет internal/logger:
- logger.Debug(msg, kv...)
- logger.Info(msg, kv...)
- logger.Warn(msg, kv...)
- logger.Error(msg, kv...)
- logger.With(kv...) Logger — дочерний логгер с полями

---

## 8. Обработка ошибок

### 8.1. Типы ошибок (internal/apperr)

AppError:
- Code string — VALIDATION_ERROR, NOT_FOUND, ...
- Message string
- Details map[string]any
- HTTPStatus int

Конструкторы:
- Validation(msg, details)
- Unauthorized(msg)
- Forbidden(msg)
- NotFound(msg)
- Conflict(msg)
- PayloadTooLarge(msg)
- Internal(err)

### 8.2. Обработка в хендлерах

Хендлеры возвращают error. Централизованный respondError(w, err):
- *AppError → сериализуем как есть
- Обычная ошибка → лог ERROR со стеком, 500 INTERNAL_ERROR
  с обобщённым сообщением

### 8.3. Формат ответа

{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "...",
    "details": { ... }
  }
}

details опционально.

### 8.4. Ошибки БД

- pgx.ErrNoRows → NOT_FOUND
- UNIQUE violation (23505) → CONFLICT
  (username занят / slug занят / марка уже есть в категории)
- FK violation (23503) → CONFLICT
  (нельзя удалить категорию, используемую в моделях)
- CHECK violation (23514) → VALIDATION_ERROR
- Остальное → INTERNAL_ERROR

Разбор через pgconn.PgError.

---

## 9. Конвенции кода

### 9.1. Backend

Слои:
- handlers → services → repositories → db

Правила:
- Хендлеры тонкие: парсят, вызывают сервис, отдают ответ
- Сервисы содержат бизнес-логику, работают с репозиториями
  через интерфейсы
- Репозитории — только SQL
- Модели (models) — простые структуры
- Ошибки оборачиваются через fmt.Errorf("...: %w", err)

Нейминг:
- Файлы: snake_case (user_service.go)
- Пакеты: короткие (auth, models)
- Экспортируемые — PascalCase, приватные — camelCase

Контекст:
- Все методы с БД/сетью принимают ctx context.Context первым
- Таймауты на уровне хендлера (30с)

Транзакции:
- Через pgx.Tx, обёртка repositories.WithTx(ctx, fn)

### 9.2. Frontend

Структура:
- pages/ — компоненты страниц
- components/ — переиспользуемые (Button, Input, Card, Modal, ...)
- api/ — fetch-обёртки, JSDoc-типы
- context/ — AuthContext (user, csrfToken, login, logout, ...)
- router/ — маршруты, guards (RequireAuth, RequireAdmin)
- hooks/ — useDebounce, useAuth, useFetch, ...
- utils/ — чистые функции

Правила:
- Функциональные компоненты + хуки, без классов
- Один компонент — один файл (PascalCase.jsx)
- CSS Modules: Component.module.css рядом
- JSDoc-typedef для API-типов в api/types.js
- Никаких any-подобных вещей, JSDoc описывает структуры

### 9.3. Git

- Ветки: main (стабильная), dev (интеграция), feature/xxx
- Коммиты: Conventional Commits
- PR в main — только через ревью, CI зелёный

### 9.4. ENV-переменные

.env.example в корне:
- POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, POSTGRES_PORT
- DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME
- JWT_SECRET (мин. 32)
- ADMIN_USERNAME, ADMIN_PASSWORD
- ENV (development | production)
- LOG_LEVEL (DEBUG | INFO | WARN | ERROR)
- FRONTEND_ORIGIN (http://localhost:5173 в dev)
- UPLOAD_DIR (/app/uploads)
- MAX_UPLOAD_SIZE_MB (5)
- MAX_IMAGES_PER_MODEL (5)
- BACKEND_PORT (default 8080)
- VITE_API_URL (для фронта, default /api)
## 10. Frontend

### 10.1. Общие принципы

- SPA на React 18 + Vite 5, JSX (без TypeScript)
- CSS Modules для стилей, один общий variables.css
- fetch + useState/useEffect (без Redux, без React Query)
- React Router v6 для навигации
- AuthContext — единственный глобальный контекст
- JSDoc-typedef для описания API-типов в api/types.js
- Всё взаимодействие с API — через обёртки в api/
- Интерфейс полностью на русском

### 10.2. Маршруты

Публичные:
- /auth — аутентификация (вход/регистрация)

Авторизованные (redirect на /auth):
- / — общая лента
- /garage — мой гараж
- /garage/new — добавление модели
- /garage/:id/edit — редактирование модели
- /profile — личный кабинет
- /models/:id — детальная страница модели (опционально,
  можно только в модалке — решаем: только модалка, отдельной
  страницы нет)

Только админ (redirect на /):
- /admin — админка

404 — для неизвестных маршрутов (страница «Не найдено»).

### 10.3. Структура папок

src/
├── api/
│   ├── client.js         — базовый fetch с credentials и CSRF
│   ├── auth.js           — register, login, logout, me
│   ├── categories.js     — CRUD категорий
│   ├── subcategories.js
│   ├── parameters.js
│   ├── brands.js
│   ├── scales.js
│   ├── models.js         — CRUD моделей, изображения
│   ├── users.js          — профиль, статистика
│   └── types.js          — JSDoc-typedef
├── context/
│   └── AuthContext.jsx
├── router/
│   ├── AppRouter.jsx
│   ├── RequireAuth.jsx
│   └── RequireAdmin.jsx
├── pages/
│   ├── AuthPage/
│   ├── FeedPage/
│   ├── GaragePage/
│   ├── ModelFormPage/
│   ├── ProfilePage/
│   ├── AdminPage/
│   └── NotFoundPage/
├── components/
│   ├── Layout/
│   ├── Header/
│   ├── ModelCard/
│   ├── ModelModal/
│   ├── ModelForm/
│   ├── FiltersPanel/
│   ├── Pagination/
│   ├── ImageGallery/
│   ├── ImageUploader/
│   ├── DynamicParams/
│   ├── AdminTables/
│   ├── Button/
│   ├── Input/
│   ├── Select/
│   ├── Textarea/
│   ├── Modal/
│   ├── Spinner/
│   ├── Toast/
│   └── EmptyState/
├── hooks/
│   ├── useAuth.js
│   ├── useDebounce.js
│   ├── useFetch.js
│   └── useToast.js
├── utils/
│   ├── format.js         — форматирование чисел, дат
│   └── constants.js      — константы (scale values, sort options)
├── styles/
│   ├── variables.css
│   ├── global.css
│   └── fonts.css
├── App.jsx
└── main.jsx

### 10.4. Дизайн-система

Цвета (CSS-переменные в styles/variables.css):

- --color-bg: #1a1a1a — глубокий угольный (фон страницы)
- --color-card: #262626 — графит (фон карточек, инпутов)
- --color-panel: #2d2d2d — светлее графита (фон модалок, панелей)
- --color-border: #3d3d3d — стальной (рамки, разделители)
- --color-text: #f5f5f5 — почти белый
- --color-text-dim: #b0b0b0 — серый (вторичный)
- --color-accent: #e63946 — яркий красный
- --color-accent-hover: #c1121f — тёмно-красный
- --color-success: #4ade80 — зелёный
- --color-danger: #ef4444 — красный (удаление)
- --color-shadow: rgba(0,0,0,0.4)

Шрифты (Google Fonts, подключены в index.html):
- Заголовки: Russo One (кириллица, технический стиль)
- Основной текст: Exo 2 (кириллица, читаемый)

Применение:
- Хедер: фон #1a1a1a, нижняя рамка 1px #3d3d3d, sticky top
- Кнопки основные: фон var(--color-accent), текст белый,
  hover var(--color-accent-hover), скругление 4px
- Кнопки вторичные: прозрачные, рамка 1px var(--color-border),
  текст var(--color-text)
- Кнопки danger: фон var(--color-danger), текст белый
- Инпуты: фон var(--color-card), рамка 1px var(--color-border),
  фокус — рамка var(--color-accent), скругление 4px,
  padding 10px 12px
- Карточки: фон var(--color-card), рамка 1px var(--color-border),
  скругление 8px, hover — рамка var(--color-accent)
- Модалки: фон var(--color-panel), max-width 900px,
  max-height 90vh, скролл внутри
- Скроллбар: тонкий, тёмный трек, красный ползунок

Типографика:
- h1: Russo One, 32px
- h2: Russo One, 24px
- h3: Russo One, 20px
- body: Exo 2, 15px, line-height 1.5
- small: Exo 2, 13px, color var(--color-text-dim)

Сетка и отступы:
- Контейнер: max-width 1400px, центрирование, padding 0 20px
- Отступы кратны 4px (4, 8, 12, 16, 24, 32)
- Сетка карточек: grid, 4 колонки (desktop), 3 (tablet 1024),
  2 (mobile 768), 1 (mobile 480)

### 10.5. AuthContext

Экспортирует:
- user — текущий пользователь или null
- csrfToken — строка или null
- loading — идёт ли проверка при старте
- login(username, password) — Promise
- register(data) — Promise
- logout() — Promise
- updateUser(data) — обновляет user после PUT /users/me
- isAdmin() — user?.role === 'admin'

Bootstrap при загрузке App:
1. Прочитать csrf_token из document.cookie → setCsrfToken
2. Вызвать api.auth.me()
   - 200 → setUser
   - 401 → user=null
3. Снять loading

### 10.6. api/client.js

Единая функция request(path, options):
- Базовый URL из import.meta.env.VITE_API_URL (default '/api')
- credentials: 'include' (для cookie)
- Заголовки:
  - Accept: application/json
  - Content-Type: application/json (если body не FormData)
  - X-CSRF-Token: csrfToken (для POST/PUT/DELETE, если есть)
- Если body — объект и не FormData → JSON.stringify
- Ответ:
  - Если 2xx → парсит JSON, возвращает
  - Если 401 → бросает UnauthorizedError (AuthContext ловит
    и редиректит на /auth)
  - Если 4xx/5xx → парсит { error }, бросает ApiError с code,
    message, details
- Сетевые ошибки → NetworkError

Экспортирует хелперы:
- get(path)
- post(path, body)
- put(path, body)
- del(path)
- upload(path, formData) — для multipart

### 10.7. Страница /auth — AuthPage

Layout:
- Центрированная карточка 400px по центру экрана
- Логотип ScaleModelsHub сверху (Russo One, красный акцент)
- Переключатель Вход/Регистрация (две кнопки-таба)
- Форма под переключателем
- Ошибки — под полями и общая внизу формы

Форма «Вход»:
- username
- password
- Кнопка «Войти» (accent)
- Внизу ссылка «Нет аккаунта? Зарегистрироваться» —
  переключает таб

Форма «Регистрация»:
- username (3–50, [a-zA-Z0-9_])
- phone (опционально)
- city (опционально)
- password (мин 8, буква+цифра)
- confirm_password
- Кнопка «Зарегистрироваться»
- Внизу ссылка «Уже есть аккаунт? Войти»

Валидация на клиенте:
- username — regex, длина
- password — regex
- confirm_password — совпадение
- phone — regex (если заполнено)

После успеха — redirect на / (или на /garage, если пришли
с редиректа).

### 10.8. Layout

Компонент Layout оборачивает авторизованные страницы.

Структура:
- Header (sticky top)
  - Слева: логотип ScaleModelsHub (кликабельный, ведёт на /)
  - Центр/справа (desktop): навигация
    - Лента (/)
    - Мой гараж (/garage)
    - Профиль (/profile)
    - Админ (/admin) — только если isAdmin
  - Справа: username + dropdown
    - Профиль
    - Выйти
  - Mobile (< 768px): бургер-меню, выезжает слева
- <main> — контент страницы, контейнер max-width 1400px
- Toast-контейнер (fixed bottom-right)
- (Опционально) Footer с копирайтом

### 10.9. / — Общая лента (FeedPage)

Layout:
- Header (из Layout)
- Заголовок «Лента моделей» (Russo One)
- Панель управления:
  - Слева: кнопка «Фильтры» (на мобильных сворачивает панель)
  - Справа: сортировка (Select) + выбор limit (Select 10/20/50)
- Фильтры (панель над сеткой или слева на desktop)
- Сетка карточек
- Пагинация внизу

Панель фильтров (FiltersPanel):
- Категория (Select, single)
- Подкатегория (Select, зависит от категории)
- Марка (Select, зависит от категории, с поиском при большом
  количестве)
- Масштаб (Select, single или multi)
- Параметры (динамические):
  - Загружаются при выборе подкатегории
  - Для type=enum — Select (multi)
  - Для type=string — Input (точное совпадение)
  - Для type=bool — Select (Да/Нет/Все)
  - Для type=number — два Input (от/до)
- Кнопка «Сбросить фильтры»
- На мобильных — сворачивается в кнопку, при клике — выезжает
  снизу панель

Синхронизация с URL:
- Все фильтры, сортировка, limit, page — в query-параметрах
- При загрузке страницы — читаются из URL
- При изменении — обновляется URL (history.replaceState)

Карточка (ModelCard):
- Фото (первое из images, если нет — placeholder.jpg)
- Название (2 строки, ellipsis)
- Марка + масштаб (например, «Tamiya • 1:24»)
- Владелец (username)
- Клик → открытие ModelModal

Сетка:
- Desktop (> 1024): 4 колонки
- Tablet (768–1024): 3 колонки
- Mobile (480–768): 2 колонки
- Small mobile (< 480): 1 колонка

Пагинация (Pagination):
- «Назад», номера страниц (с ellipsis при > 7), «Вперёд»
- Текущая — accent
- Выбор limit — рядом

Сортировка:
- По дате добавления (новые) — created_at_desc (default)
- По дате добавления (старые) — created_at_asc
- По названию (А-Я) — name_asc
- По названию (Я-А) — name_desc

### 10.10. ModelModal — модалка модели

Открывается при клике на карточку.

Структура:
- Оверлей (затемнение фона, z-index 100)
- Модалка (max-width 900px, max-height 90vh, overflow-y auto)
- Кнопка закрытия (крестик, fixed в правом верхнем углу модалки)
- Секция галереи:
  - ImageGallery — большое фото слева (или сверху на мобильных)
  - Миниатюры под большим фото (до 5)
  - Стрелки влево/вправо, счётчик «1 / 5»
  - Если фото нет — placeholder
- Секция информации:
  - Название (h2, Russo One)
  - Марка + категория + подкатегория (chips или строка)
  - Масштаб (chip)
  - Год добавления (из created_at)
  - Описание (textContent, не innerHTML)
  - Таблица параметров (ключ-значение, значения форматируются
    по типу: number → с unit, bool → Да/Нет)
  - Владелец: username + city
- Кнопки внизу (если это своя модель или админ):
  - «Редактировать» → переход на /garage/:id/edit
  - «Удалить» → модалка подтверждения
  - «Закрыть» (вторичная)

Закрытие:
- Клик на крестик
- Клик на оверлей (вне модалки)
- Escape
- Focus trap внутри модалки

### 10.11. /garage — Мой гараж (GaragePage)

Layout:
- Header
- Заголовок «Мой гараж» (Russo One)
- Кнопка «Добавить модель» (accent, справа от заголовка)
- Панель управления: фильтры, сортировка, limit
  (те же, что на ленте, плюс сортировка по updated_at)
- Сетка карточек
- Пагинация

Фильтры — те же, что на ленте.
API — GET /api/users/me/models.

Модалка — та же ModelModal, но с активными кнопками
«Редактировать» и «Удалить».

EmptyState при 0 моделей:
«В вашем гараже пока пусто. Добавьте первую модель.»
+ кнопка «Добавить модель».

### 10.12. /garage/new и /garage/:id/edit — ModelFormPage

Одна страница для создания и редактирования.
Режим определяется наличием id в URL.

Структура формы:
- Заголовок «Добавить модель» / «Редактировать модель»
- Секция «Основное»:
  - Категория (Select, обязательна)
  - Подкатегория (Select, обязательна, зависит от категории)
  - Марка (Select, обязательна, зависит от категории,
    с поиском)
  - Масштаб (Select, обязателен)
  - Название (Input, обязателен, 1–200)
  - Описание (Textarea, опционально, до 5000)
- Секция «Параметры»:
  - Загружается при выборе подкатегории
  - Для каждого parameter_def — соответствующий input:
    - string → Input
    - number → Input type=number (с unit рядом)
    - enum → Select (options из def)
    - bool → Checkbox
  - Обязательные помечены звёздочкой
- Секция «Фотографии»:
  - ImageUploader
  - До 5 фото
  - Drag-and-drop или клик
  - Превью загруженных с возможностью удаления
  - При редактировании — существующие фото + новые
- Кнопки:
  - «Сохранить» (accent)
  - «Отмена» (вторичная, ведёт на /garage)

Поведение:
- При создании: сначала POST /api/models, потом
  POST /api/models/{id}/images (последовательно или параллельно,
  но не больше 5)
- При редактировании: PUT /api/models/{id}, потом загрузка
  новых и удаление помеченных
- Валидация на клиенте: все обязательные поля, типы параметров
- Ошибки бэка — под соответствующими полями или toast

ImageUploader:
- Скрытый input type=file, multiple, accept="image/jpeg,image/png,image/webp"
- Клик по зоне → открывает диалог
- Drag-and-drop в зону
- Валидация на клиенте: формат, размер ≤ 5 МБ, всего ≤ 5
- Превью через URL.createObjectURL
- Кнопка удаления на каждом превью

### 10.13. /profile — Личный кабинет (ProfilePage)

Layout:
- Header
- Заголовок «Профиль»
- Секция «Данные»:
  - Форма: username, phone, city
  - Кнопка «Сохранить»
- Секция «Статистика»:
  - Карточки: Всего моделей
  - Bar chart: по категориям
  - Bar chart: по подкатегориям (топ-10)
  - Pie chart: по масштабам
  - Line chart: по годам добавления
  - Если графиков нет — заглушка «Добавьте модели, чтобы
    увидеть статистику»

Графики — на Recharts (или Chart.js, но Recharts проще).
Цвета графиков — из палитры (accent, серые оттенки).

### 10.14. /admin — Админка (AdminPage)

Layout:
- Header
- Заголовок «Админка»
- Табы (в URL: ?tab=categories):
  - Категории
  - Подкатегории
  - Параметры
  - Марки
  - Масштабы

Каждый таб — компонент AdminTables/<Entity>Table.

Таблица:
- Колонки: ID, поля сущности, действия
- Кнопка «Создать» над таблицей
- Кнопки в строке: «Редактировать», «Удалить»
- Пагинация (если много)
- Поиск (для сущностей с name)

Модалки создания/редактирования:
- Форма с полями сущности
- Валидация на клиенте
- При ошибке 409 — сообщение под полем (slug/name занят)

Категории:
- Поля: name, slug

Подкатегории:
- Поля: category_id (Select), name, slug

Параметры:
- Поля: subcategory_id (Select), name, type (Select),
  options (Textarea/список, если type=enum), unit (Input),
  is_filterable (Checkbox), sort_order (Input number)
- Для type=enum — динамический список опций (добавить/удалить)

Марки:
- Поля: category_id (Select), name, country

Масштабы:
- Поля: value (Input, например «1:43»)

При удалении — модалка подтверждения с предупреждением:
«Удаление невозможно, если сущность используется в моделях».
Ошибка 409 → toast.

### 10.15. Toast-уведомления

Компонент Toast + useToast хук.

API:
- toast.success(message)
- toast.error(message)
- toast.warning(message)
- toast.info(message)

Поведение:
- Появляются в правом нижнем углу
- Авто-скрытие через 5 сек
- Можно закрыть вручную
- Максимум 3 одновременно
- Анимация появления/исчезновения

Глобальные ошибки:
- 401 → AuthContext.logout() + редирект на /auth
- 403 → toast.error('Нет прав')
- 404 → toast.error('Не найдено')
- 429 → toast.warning('Слишком много запросов')
- 500+ → toast.error('Ошибка сервера')
- Network → toast.error('Проверьте соединение')

### 10.16. Адаптивность

Брейкпоинты:
- < 480px — маленькие мобильные (1 колонка)
- 480–768px — мобильные (2 колонки)
- 768–1024px — планшеты (3 колонки)
- 1024–1400px — десктоп (4 колонки)
- > 1400px — широкий десктоп (контейнер центрируется)

Модалки:
- Mobile (< 768px): fullscreen, свой header с кнопкой закрытия
- Desktop: центрированные, max-width 900px

Фильтры:
- Mobile: сворачиваются в кнопку «Фильтры», выезжают снизу
- Desktop: боковая панель слева или панель над сеткой

Формы:
- Mobile: одноколоночные
- Desktop: можно двухколоночные для коротких полей

Хедер:
- Mobile: бургер-меню
- Desktop: горизонтальная навигация

### 10.17. Обработка состояний загрузки

- Spinner-компонент (CSS-анимация вращения)
- Для страниц — полноэкранный спиннер при первой загрузке
- Для карточек — skeleton-заглушка (серые блоки на месте
  фото и текста)
- Для кнопок — disabled + spinner при отправке формы
- Пустые состояния — EmptyState с иконкой и текстом

### 10.18. Производительность

- Ленивая загрузка изображений (loading="lazy")
- Code splitting по маршрутам через React.lazy:
  - AdminPage грузится отдельно
  - ModelFormPage грузится отдельно
- useMemo для тяжёлых вычислений (списки параметров)
- useCallback для обработчиков, передаваемых в дочерние
- Debounce 300мс для поиска и текстовых фильтров
## 11. Деплой

### 11.1. Docker Compose (корень репозитория)

Сервисы:

1. postgres
   - image: postgres:15-alpine
   - env: POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB из .env
   - volume: pgdata:/var/lib/postgresql/data
   - порт наружу НЕ публикуется
   - healthcheck: pg_isready, interval 5s, retries 5
   - restart: unless-stopped

2. backend
   - build: ./backend
   - env: DB_HOST=postgres, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME,
     JWT_SECRET, ADMIN_USERNAME, ADMIN_PASSWORD, ENV, LOG_LEVEL,
     FRONTEND_ORIGIN, UPLOAD_DIR, MAX_UPLOAD_SIZE_MB,
     MAX_IMAGES_PER_MODEL
   - volume: uploads:/app/uploads, logs:/app/logs
   - depends_on: postgres (condition: service_healthy)
   - healthcheck: wget -qO- http://localhost:8080/health, interval 10s
   - restart: unless-stopped
   - наружу порт НЕ публикуется

3. frontend
   - build: ./frontend (multi-stage: node build → nginx static)
   - зависит от backend
   - наружу порт НЕ публикуется

4. nginx
   - image: nginx:1.25-alpine
   - volumes: ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro,
     frontend_dist:/usr/share/nginx/html:ro
   - ports: 80:80 (443 в prod)
   - depends_on: backend, frontend
   - restart: unless-stopped

Volumes: pgdata, uploads, logs, frontend_dist

### 11.2. Backend Dockerfile (multi-stage)

Stage 1 — builder:
- FROM golang:1.22-alpine
- WORKDIR /app
- COPY go.mod go.sum → RUN go mod download
- COPY . .
- RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w"
  -o /app/bin/api ./cmd/api

Stage 2 — runtime:
- FROM alpine:3.19
- RUN apk add --no-cache ca-certificates tzdata wget
- WORKDIR /app
- COPY --from=builder /app/bin/api /app/api
- COPY --from=builder /app/static /app/static
- COPY --from=builder /app/migrations /app/migrations
- RUN mkdir -p /app/uploads/models /app/logs
- EXPOSE 8080
- CMD ["/app/api"]

Миграции применяются на старте приложения (goose.Up) перед
запуском HTTP-сервера. При падении миграции приложение не стартует.

### 11.3. Frontend Dockerfile (multi-stage)

Stage 1 — builder:
- FROM node:20-alpine
- WORKDIR /app
- COPY package*.json → RUN npm ci
- COPY . .
- RUN npm run build

Stage 2 — runtime:
- FROM nginx:1.25-alpine
- COPY --from=builder /app/dist /usr/share/nginx/html
- COPY nginx/frontend.conf /etc/nginx/conf.d/default.conf
- EXPOSE 80

### 11.4. Nginx конфигурация

upstream backend { server backend:8080; }

server {
  listen 80;
  client_max_body_size 6M;

  # SPA
  location / {
    root /usr/share/nginx/html;
    try_files $uri $uri/ /index.html;
    add_header Cache-Control "no-cache";
  }

  # Статика фронта (js/css с хешем)
  location /assets/ {
    root /usr/share/nginx/html;
    expires 1y;
    add_header Cache-Control "public, immutable";
  }

  # API
  location /api/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 60s;
  }

  # Фото (публичные)
  location /uploads/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
    expires 1d;
    add_header Cache-Control "public, max-age=86400";
  }

  # Swagger (только dev)
  location /swagger/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
  }

  # Безопасность
  add_header X-Content-Type-Options "nosniff" always;
  add_header X-Frame-Options "DENY" always;
  add_header Referrer-Policy "strict-origin-when-cross-origin" always;
  add_header Content-Security-Policy "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; script-src 'self'; connect-src 'self'" always;

  # gzip
  gzip on;
  gzip_types text/plain text/css application/json application/javascript
             text/xml application/xml image/svg+xml;
  gzip_min_length 1024;
}

### 11.5. ENV и секреты

.env.example в корне со всеми переменными.
.env в .gitignore.
JWT_SECRET в prod — минимум 64 случайных символа
(openssl rand -hex 32).
ADMIN_PASSWORD — менять после первого входа.

### 11.6. Первый запуск

1. cp .env.example .env → заполнить переменные
2. docker compose up -d --build
3. Дождаться healthy postgres → backend применит миграции
4. Открыть http://localhost → попасть на /auth
5. Войти под админом (ADMIN_USERNAME, ADMIN_PASSWORD)
6. Перейти в /admin, добавить категории, подкатегории,
   параметры, марки, масштабы
7. Зарегистрировать обычного пользователя и добавить модель

### 11.7. Обновление

1. git pull
2. docker compose up -d --build
3. Миграции применяются автоматически

### 11.8. Бэкапы

- pgdata — volume, бэкап через pg_dump по крону (документируется
  в README)
- uploads — volume с фото

---

## 12. Тестирование

### 12.1. Backend: unit-тесты

Покрытие: минимум 70% на пакеты services, validator, upload.

Что тестируем:
- Сервисы с моками репозиториев:
  - auth_service: регистрация, логин, хэширование, JWT
  - model_service: валидация параметров, проверка принадлежности
    subcategory→category, brand→category, лимит 5 фото
  - user_service: обновление профиля, уникальность username
  - admin_services: CRUD справочников, проверка FK-конфликтов
- Валидация входных данных (позитив/негатив)
- Динамическая валидация параметров:
  - number: число, диапазон
  - enum: значение из options
  - bool: true/false
  - string: длина
  - отсутствие обязательного ключа → ошибка
- Разбор pgconn.PgError → AppError
- Утилиты upload: проверка MIME, ресайз (с тестовым JPEG),
  генерация UUID-имени

Библиотеки: testify.

### 12.2. Backend: интеграционные тесты

Тег integration. testcontainers-go поднимает PostgreSQL 15.
Миграции прогоняются на старте. Между тестами — TRUNCATE.

Что тестируем:
- Полный флоу регистрации → логина → доступа
- CRUD категорий, подкатегорий, параметров, марок, масштабов
  (только админ)
- CRUD моделей: создание, чтение, обновление, удаление
- Загрузка изображений: multipart, ресайз, лимит 5
- Фильтры: по категории, подкатегории, марке, масштабу,
  параметрам (string, number, enum, bool)
- Сортировки
- Пагинация
- Статистика /api/users/me/stats
- Ошибки: 400, 401, 403, 404, 409, 413, 429
- CSRF: без заголовка → 403
- Rate limit: 6-й логин → 429
- Каскады: удаление модели → фото удалены с диска

### 12.3. Backend: CI (GitHub Actions)

.github/workflows/ci.yml.

Триггеры: push в main/dev, pull_request в main.

Шаги:
1. checkout
2. setup-go 1.22
3. cache go modules
4. go mod download
5. golangci-lint run ./...
6. go test ./... -race -coverprofile=coverage.out
7. go test ./... -tags=integration -race
8. go tool cover -func=coverage.out
9. Проверка покрытия ≥ 70% (скрипт падает при меньшем)

Окружение: ubuntu-latest.

### 12.4. Frontend: тесты

По решению — тесты на фронте не пишем.
Проверка вручную по чек-листу приёмки.

### 12.5. Что НЕ тестируем

- Реальный ресайз больших изображений (> 5 МБ) — только
  логика проверки размера
- Реальный браузер (Playwright)
- Nginx-конфиг

---

## 13. Приёмка

### 13.1. Backend — чек-лист

Аутентификация:
- [ ] POST /api/auth/register → 201, cookie, user в БД
- [ ] Регистрация с занятым username → 409
- [ ] POST /api/auth/login с верными данными → 200, cookie
- [ ] Логин с неверными → 401
- [ ] 6-й логин за минуту → 429
- [ ] POST /api/auth/logout → 204, cookie очищены
- [ ] GET /api/auth/me → 200 с user
- [ ] Без cookie на защищённом → 401
- [ ] POST без X-CSRF-Token → 403

Справочники:
- [ ] GET /api/categories → 200, 7 предзаполненных
- [ ] GET /api/categories/{id}/subcategories → 200
- [ ] GET /api/subcategories/{id}/parameters → 200
- [ ] GET /api/brands?category_id= → 200
- [ ] GET /api/scales → 200, 15 предзаполненных
- [ ] POST /api/admin/categories от админа → 201
- [ ] POST от обычного юзера → 403
- [ ] POST с занятым slug → 409
- [ ] DELETE категории, используемой в моделях → 409
- [ ] DELETE параметра → ключ удалён из parameters всех моделей
  этой подкатегории

Модели:
- [ ] GET /api/models → 200, пагинация работает
- [ ] Фильтры по category_id, subcategory_id, brand_id, scale_id
- [ ] Фильтр по param_<id>=<value> для enum/string/bool
- [ ] Фильтр по param_<id>_from/_to для number
- [ ] Сортировки created_at_asc/desc, name_asc/desc
- [ ] GET /api/models/{id} → 200
- [ ] POST /api/models → 201, валидация параметров
- [ ] POST с параметром не из def → 400
- [ ] POST с параметром неправильного типа → 400
- [ ] PUT /api/models/{id} автором → 200
- [ ] PUT /api/models/{id} чужим юзером → 403
- [ ] PUT админом чужой модели → 200
- [ ] DELETE /api/models/{id} автором → 204
- [ ] DELETE чужим юзером → 403

Изображения:
- [ ] POST /api/models/{id}/images → 200, файлы сохранены,
  ресайз до 1200px, JPEG
- [ ] Загрузка > 5 фото → 409
- [ ] Файл > 5 МБ → 413
- [ ] Файл не-картинка → 400
- [ ] DELETE /api/models/{id}/images/{image_id} → 204,
  файл удалён с диска
- [ ] При удалении модели — все файлы удалены

Пользователь:
- [ ] GET /api/users/me → 200
- [ ] PUT /api/users/me → 200, уникальность username
- [ ] PUT с занятым username → 409
- [ ] GET /api/users/me/stats → 200, все агрегаты
- [ ] GET /api/users/me/models → 200, только свои

Общее:
- [ ] GET /health → 200, db: ok
- [ ] Swagger доступен на /swagger/ в dev
- [ ] Все ошибки в едином формате
- [ ] Логи пишутся в stdout и файл
- [ ] CORS: неверный origin отклоняется
- [ ] JWT с истёкшим сроком → 401

### 13.2. Frontend — чек-лист

Аутентификация:
- [ ] /auth показывает переключатель Вход/Регистрация
- [ ] Валидация форм на клиенте
- [ ] Успешный вход → redirect на /
- [ ] Ошибка входа → сообщение под формой

Лента:
- [ ] / показывает сетку карточек
- [ ] Карточка: фото, название, марка, масштаб, владелец
- [ ] Клик → модалка
- [ ] Фильтры работают и синхронизируются с URL
- [ ] Сортировка работает
- [ ] Пагинация работает
- [ ] Limit сохраняется (в URL)
- [ ] Сброс фильтров очищает всё
- [ ] EmptyState при 0 моделей

Модалка модели:
- [ ] Галерея фото со стрелками и миниатюрами
- [ ] Все параметры показаны
- [ ] Владелец с городом
- [ ] Если своя — кнопки Редактировать/Удалить
- [ ] Закрытие по крестику, оверлею, Escape

Мой гараж:
- [ ] /garage показывает только свои модели
- [ ] Кнопка «Добавить модель»
- [ ] EmptyState при 0 моделей

Добавление/редактирование:
- [ ] /garage/new — форма с зависимыми селектами
- [ ] Выбор категории → фильтрует подкатегории и марки
- [ ] Выбор подкатегории → загружает параметры
- [ ] Параметры рендерятся по типу (string, number, enum, bool)
- [ ] Валидация обязательных полей
- [ ] Загрузка до 5 фото, превью, удаление
- [ ] Сохранение → редирект на /garage
- [ ] /garage/:id/edit — предзаполненная форма
- [ ] Удаление фото при редактировании

Профиль:
- [ ] /profile — форма данных пользователя
- [ ] Статистика: карточки и графики
- [ ] EmptyState при 0 моделей

Админка:
- [ ] /admin — доступна только админу
- [ ] Табы: Категории, Подкатегории, Параметры, Марки, Масштабы
- [ ] CRUD каждой сущности
- [ ] 409 при удалении используемой сущности — понятное сообщение
- [ ] Для type=enum — динамический список опций

Общее:
- [ ] Адаптивность: 320, 480, 768, 1024, 1400
- [ ] Бургер-меню на мобильных
- [ ] Тёмная тема, красные акценты
- [ ] Шрифты Russo One (заголовки) и Exo 2 (текст)
- [ ] 401 → редирект на /auth
- [ ] Toast об ошибках
- [ ] 404-страница

### 13.3. Интеграция

- [ ] docker compose up -d --build поднимает всё за < 3 мин
- [ ] http://localhost открывает фронт
- [ ] Полный флоу: регистрация → админ добавляет справочники →
  юзер добавляет модель → лента показывает → фильтры работают →
  редактирование → удаление
- [ ] Перезапуск контейнеров сохраняет данные

---

## 14. Глоссарий

- Модель — экземпляр масштабной модели техники, добавленный
  пользователем
- Категория — верхний уровень (Автомобили, Танки, ...)
- Подкатегория — уточнение внутри категории (Легковые, Средние, ...)
- Параметр — динамическое поле модели, зависящее от подкатегории
  (год выпуска, цвет, ...)
- parameter_def — определение параметра (имя, тип, опции)
- parameters — JSONB-объект в models со значениями параметров
- Марка — производитель (Tamiya, Revell, ...)
- Масштаб — 1:43, 1:24, ...
- Гараж — личная коллекция моделей пользователя
- Лента — общий список всех моделей
- CSRF-токен — значение в cookie csrf_token, дублируется
  в заголовке X-CSRF-Token
- access_token — JWT в HttpOnly cookie

---

## 15. Что вне MVP (backlog)

- Смена пароля пользователем
- Восстановление пароля по email
- Модерация моделей (публикация после проверки админом)
- Комментарии и лайки к моделям
- Подписки на пользователей
- Избранное
- Экспорт гаража (CSV, PDF)
- Публичные профили пользователей
- Рейтинг моделей и пользователей
- Поиск по параметрам с нечёткими значениями
- Мультиязычность
- Светлая тема
- Мобильное приложение
- S3-хранилище для фото вместо локального диска
- Websocket-уведомления
- Аудит-лог админ-действий
- Восстановление удалённых моделей
- Массовая загрузка моделей из CSV
- Интеграция с внешними каталогами (Scalemates и т.п.)