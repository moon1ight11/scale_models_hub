# ROADMAP: ScaleModelsHub

Пошаговый план реализации. Каждый этап самодостаточен: на входе —
предыдущие этапы, на выходе — работающий кусок с критериями готовности.

Формат работы с ИИ:
1. Открыть TZ_scalemodelshub.md (единый контракт)
2. Открыть ROADMAP_scalemodelshub.md, найти текущий этап
3. Скормить ИИ промпт: «Реализуй этап N из ROADMAP_scalemodelshub.md,
   следуя TZ_scalemodelshub.md. Разделы TZ, релевантные этапу: ...»
4. Получить код, проверить по критериям готовности
5. Прогнать тесты
6. Перейти к следующему этапу

---

## Этап 0. Инициализация репозитория

**Цель:** скелет монорепо, Docker Compose, healthcheck, пустые
приложения бэка и фронта, CI-заглушка.

**Задачи:**
- Структура папок по TZ §2.2
- backend/go.mod (module github.com/yourname/scalemodelshub/backend,
  Go 1.22)
- backend/cmd/api/main.go — HTTP-сервер на Gin, только GET /health
- backend/internal/config — загрузка ENV из .env
- backend/internal/logger — заглушка кастомного логгера
- backend/Dockerfile (multi-stage, TZ §11.2)
- frontend/ — Vite + React, пустая App.jsx с заголовком
  ScaleModelsHub
- frontend/Dockerfile, vite.config.js (proxy /api → backend:8080
  в dev)
- nginx/nginx.conf (TZ §11.4)
- docker-compose.yml (postgres + backend + frontend + nginx, volumes)
- .env.example со всеми переменными (TZ §9.4)
- .gitignore, README.md (минимальный)
- .github/workflows/ci.yml — checkout + go build + go vet
- Makefile: make up, make down, make logs, make test, make build

**Критерии готовности:**
- docker compose up -d --build поднимает 4 контейнера
- http://localhost/health → {"status":"ok","db":"ok"}
- http://localhost открывает фронт с заголовком
- Логи backend пишутся в stdout

**Тесты:** smoke — healthcheck в CI.

**Промпт для ИИ:**
«Реализуй этап 0 из ROADMAP_scalemodelshub.md. Следуй
TZ_scalemodelshub.md разделы: 2.2, 2.3, 11. Создай все файлы,
Dockerfile, docker-compose, nginx.conf, Makefile. Код на Go 1.22
с Gin, фронт на Vite + React + JSX.»

---

## Этап 1. Модель данных и миграции

**Цель:** все таблицы, индексы, триггеры, сиды. Слой репозиториев.

**Задачи:**
- backend/migrations/00001_init_schema.sql (goose) — все таблицы
  из TZ §3, индексы, триггер set_updated_at
- backend/migrations/00002_seed_scales.sql — 15 масштабов (TZ §4.1)
- backend/migrations/00003_seed_categories.sql — 7 категорий
  (TZ §4.2)
- backend/migrations/00004_seed_examples.sql — примеры подкатегорий
  и параметров (TZ §4.3)
- backend/migrations/00005_seed_admin.sql — админ из ENV
- backend/internal/db/postgres.go — пул pgx/v5, применение миграций
  (goose.Up на старте)
- backend/internal/models/ — users.go, categories.go,
  subcategories.go, parameters.go, brands.go, scales.go, models.go,
  model_images.go
- backend/internal/repositories/ — по файлу на сущность, интерфейс
  + pgx-реализация, CRUD, WithTx
- backend/internal/apperr/ — AppError и конструкторы

**Критерии готовности:**
- Миграции применяются идемпотентно
- Все таблицы и индексы созданы
- Админ создан (проверить SQL)
- 7 категорий, 15 масштабов, примеры подкатегорий и параметров
  на месте
- GIN-индекс на models.parameters создан

**Тесты:**
- testcontainers-go, миграции, проверка всех таблиц и индексов
- Unit на репозитории: CRUD каждой сущности, фильтры, пагинация

**Промпт для ИИ:**
«Реализуй этап 1. TZ §3, §4, §9.1. Goose-миграции, pgx/v5,
репозитории с интерфейсами, apperr. Интеграционные тесты на
testcontainers-go.»

---

## Этап 2. Аутентификация

**Цель:** register/login/logout/me, JWT в HttpOnly cookie, CSRF,
middleware.

**Задачи:**
- backend/internal/services/auth_service.go — Register, Login,
  Logout, GetMe
- backend/internal/middleware/ — requestid, logger, recoverer,
  cors, ratelimit, auth, csrf, require_auth, require_admin
- backend/internal/handlers/auth_handler.go — 4 эндпоинта
  из TZ §5.1
- backend/internal/validator/ — валидация request-структур
  (username regex, password regex, phone)
- Cookie: HttpOnly access_token, не-HttpOnly csrf_token (TZ §6.1)
- Rate limit на login (5/мин), register (3/мин), глобальный (200/мин)
- Логирование входа/выхода/ошибок

**Критерии готовности:**
- register → user в БД, cookie в ответе
- login → 200 + cookie, неверный пароль → 401
- 6-й login за минуту → 429
- logout → cookie очищены
- GET /api/auth/me → 200 с user
- Без cookie на защищённом → 401
- POST без X-CSRF-Token → 403

**Тесты:**
- Unit: auth_service с моками repo
- Integration: все 4 эндпоинта, полный флоу, rate limit, csrf

**Промпт:**
«Этап 2. TZ §5.1, §6.1–6.5, §7, §8.
JWT HS256, bcrypt cost 12, cookie с правильными атрибутами,
CSRF double-submit, все middleware из TZ §6.3.»

---

## Этап 3. Справочники: чтение и админ-CRUD

**Цель:** GET-эндпоинты справочников для всех, CRUD для админа.

**Задачи:**
- backend/internal/services/category_service.go,
  subcategory_service.go, parameter_service.go, brand_service.go,
  scale_service.go
- backend/internal/handlers/ — соответствующие хендлеры
  (TZ §5.2 и §5.3)
- Проверка FK-конфликтов при удалении (409)
- При удалении параметра — удаление ключа из parameters всех
  моделей подкатегории (в транзакции)
- Валидация slug (regex [a-z0-9-], 2–100)

**Критерии готовности:**
- GET-эндпоинты возвращают данные
- POST/PUT/DELETE доступны только админу
- 409 при удалении используемой категории/подкатегории/марки/масштаба
- При удалении параметра ключ удаляется из моделей
- 409 при занятом slug (категории/подкатегории)

**Тесты:**
- Integration: все эндпоинты, позитив/негатив
- Отдельно: удаление параметра → проверка моделей
- Отдельно: удаление используемой категории → 409

**Промпт:**
«Этап 3. TZ §5.2, §5.3. Удаление параметра с каскадной очисткой
parameters у моделей — в одной транзакции. Тесты на каждый кейс.»

---

## Этап 4. Модели: CRUD + валидация параметров

**Цель:** CRUD моделей с динамической валидацией parameters.

**Задачи:**
- backend/internal/services/model_service.go:
  - Create: валидация category/subcategory/brand, принадлежность
    subcategory→category, brand→category
  - Валидация parameters по parameter_defs подкатегории
    (типы, обязательность, enum из options)
  - Update: автор или админ
  - Delete: автор или админ, каскадное удаление файлов
  - List: фильтры, сортировки, пагинация
  - GetByID: полный объект с images, owner, справочниками
- backend/internal/handlers/model_handler.go (TZ §5.4)
- Фильтрация по параметрам:
  - param_<id> для string/enum/bool
  - param_<id>_from / param_<id>_to для number
  - Динамическое построение SQL с плейсхолдерами
  - Проверка, что <id> принадлежит подкатегории фильтра
- Сортировки: created_at_asc/desc, name_asc/desc
- Поиск по name (ILIKE)

**Критерии готовности:**
- POST создаёт модель, валидация parameters строгая
- POST с отсутствующим обязательным параметром → 400
- POST с параметром неверного типа → 400
- POST с enum-значением не из options → 400
- PUT автором → 200, чужим → 403, админом → 200
- DELETE автором → 204, чужим → 403
- GET /api/models с фильтрами работает
- GET /api/models/{id} отдаёт всё вложенное

**Тесты:**
- Integration: CRUD, все фильтры, сортировки, пагинация
- Отдельно: валидация parameters (все типы, все ошибки)
- Отдельно: проверка прав (автор/чужой/админ)

**Промпт:**
«Этап 4. TZ §5.4. Динамическая валидация parameters —
самое сложное. Фильтры по параметрам — через JSONB-операторы
с плейсхолдерами. Покрой всё тестами.»

---

## Этап 5. Загрузка изображений

**Цель:** POST/DELETE изображений, ресайз, лимиты.

**Задачи:**
- backend/internal/upload/upload.go:
  - Валидация MIME через http.DetectContentType
  - Проверка размера (MaxBytesReader 5 МБ)
  - Ресайз через disintegration/imaging: до 1200px по большей
    стороне, конвертация в JPEG quality 85
  - Сохранение /uploads/models/{uuid}.jpg
  - Удаление файла
- backend/internal/services/image_service.go:
  - AddImages: проверка лимита 5 на модель
  - DeleteImage: удаление записи + файла
  - DeleteAllForModel: при удалении модели
- backend/internal/handlers/image_handler.go
- Раздача /uploads/* через Gin static (без auth)
- Плейсхолдер static/placeholder.jpg через go:embed

**Критерии готовности:**
- POST /api/models/{id}/images → 200, файлы на диске, JPEG,
  ≤ 1200px
- Загрузка > 5 фото суммарно → 409
- Файл > 5 МБ → 413
- Не-картинка → 400
- DELETE image → файл удалён
- DELETE model → все файлы удалены
- GET /uploads/models/{uuid}.jpg → 200

**Тесты:**
- Unit: upload валидация, ресайз (тестовый JPEG)
- Integration: загрузка, лимиты, удаление

**Промпт:**
«Этап 5. TZ §5.4 (images), §6.10. disintegration/imaging.
MIME через DetectContentType. Тесты с реальными тестовыми
картинками (сгенерируй минимальный JPEG).»

---

## Этап 6. Пользователь и статистика

**Цель:** /users/me, /users/me/stats, /users/me/models.

**Задачи:**
- backend/internal/services/user_service.go:
  - GetMe, UpdateMe (уникальность username)
  - GetStats: агрегаты по категориям, подкатегориям, масштабам,
    годам
  - GetMyModels: те же фильтры, что /api/models, но только свои
- backend/internal/handlers/user_handler.go (TZ §5.5)

**Критерии готовности:**
- GET /api/users/me → 200
- PUT /api/users/me → 200, 409 при занятом username
- GET /api/users/me/stats → все агрегаты корректны
- GET /api/users/me/models → только свои, фильтры работают

**Тесты:**
- Integration: все 4 эндпоинта
- Отдельно: статистика на подготовленном наборе данных

**Промпт:**
«Этап 6. TZ §5.5. Статистика — SQL GROUP BY, подготовь тестовые
данные для проверки.»

---

## Этап 7. Swagger, логи, обработка ошибок

**Цель:** довести до продакшн-качества.

**Задачи:**
- swaggo/swag — аннотации на все хендлеры
- swag init при сборке, docs/ в репо
- /swagger/* — только в dev (ENV=development)
- Единый respondError (TZ §8.2)
- Разбор pgconn.PgError → AppError (TZ §8.4)
- Логгер: формат TZ §7.1, ротация по 100 МБ, stdout + файл
- Логирование всех действий (TZ §7.2)

**Критерии готовности:**
- Swagger UI открывается в dev, все эндпоинты описаны
- Ошибки везде в едином формате
- Логи в /app/logs/app.log, ротация работает

**Тесты:** unit на парсинг PgError, на формат логов.

**Промпт:**
«Этап 7. TZ §7, §8. Swag-аннотации. Ротация логов — своя
реализация без внешних зависимостей.»

---

## Этап 8. Frontend: скелет, роутинг, дизайн-система

**Цель:** каркас SPA: роутер, AuthContext, дизайн-система, Layout.

**Задачи:**
- React Router v6 с RequireAuth, RequireAdmin
- AuthContext (user, csrfToken, login, register, logout)
- api/client.js — fetch с credentials и CSRF
- styles/variables.css — палитра, шрифты (TZ §10.4)
- Компоненты: Button, Input, Select, Textarea, Card, Modal,
  Spinner, Toast, EmptyState, Pagination
- Layout с Header (desktop + mobile burger)
- Страница 404
- Bootstrap: чтение csrf из cookie, вызов /api/auth/me

**Критерии готовности:**
- Пустые страницы /auth, /, /garage, /profile, /admin рендерятся
- Header с навигацией, burger на мобильных
- Тёмная тема, шрифты подключены
- Все компоненты дизайн-системы работают

**Промпт:**
«Этап 8. TZ §10.1–10.6, §10.8, §10.15. CSS Modules.
Шрифты Google Fonts в index.html. Все компоненты — отдельные
файлы в components/.»

---

## Этап 9. Frontend: AuthPage

**Цель:** вход и регистрация.

**Задачи:**
- Компонент-переключатель Вход/Регистрация (табы)
- Формы Login и Register
- Валидация на клиенте
- api.auth.register, api.auth.login
- После успеха — updateUser, redirect
- Ошибки под полями и общие

**Критерии готовности:**
- Переключение работает
- Валидация клиента
- Успешный вход → /
- Ошибка → сообщение

**Промпт:**
«Этап 9. TZ §10.7.»

---

## Этап 10. Frontend: лента и модалка

**Цель:** главный экран — сетка, фильтры, пагинация, модалка.

**Задачи:**
- FeedPage: сетка ModelCard, FiltersPanel, Pagination
- Фильтры: категория, подкатегория, марка, масштаб, параметры
- Динамические параметры: при выборе подкатегории загружаются
  parameter_defs и рендерятся соответствующие inputs
- Синхронизация фильтров с URL (query params)
- Сортировка, выбор limit (10/20/50)
- ModelModal: галерея, параметры, владелец, кнопки для своих
- api.models.list, api.models.get
- EmptyState при 0

**Критерии готовности:**
- Сетка адаптивна (1/2/3/4 колонки)
- Карточки с фото/плейсхолдером
- Клик → модалка со всеми данными
- Фильтры работают и в URL
- Динамические параметры рендерятся по типу
- Пагинация работает

**Промпт:**
«Этап 10. TZ §10.9, §10.10. Самый объёмный этап. Разбей на
подкомпоненты. Синхронизируй фильтры с URLSearchParams.
Динамические параметры — по типу def.»

---

## Этап 11. Frontend: гараж и форма модели

**Цель:** /garage, /garage/new, /garage/:id/edit.

**Задачи:**
- GaragePage: те же фильтры, что на ленте, но /users/me/models,
  кнопка «Добавить модель», EmptyState
- ModelFormPage: одна страница для создания и редактирования
  - Зависимые селекты (категория → подкатегория, марка)
  - Динамические параметры по подкатегории
  - ImageUploader: drag-and-drop, превью, до 5 фото
  - Валидация клиента
  - api.models.create, api.models.update, api.models.uploadImages,
    api.models.deleteImage
- Редирект на /garage после сохранения

**Критерии готовности:**
- Форма работает в обоих режимах
- Селекты зависят друг от друга
- Параметры рендерятся по типу
- Загрузка фото, превью, удаление
- Валидация обязательных полей
- После сохранения — редирект

**Промпт:**
«Этап 11. TZ §10.11, §10.12. ImageUploader — отдельный компонент.
При редактировании — существующие фото + новые + удаление
помеченных.»

---

## Этап 12. Frontend: профиль и статистика

**Цель:** /profile с формой и графиками.

**Задачи:**
- ProfilePage: форма данных + статистика
- Форма: username, phone, city, PUT /users/me
- Статистика: карточки + графики (Recharts или Chart.js)
  - Bar по категориям
  - Bar по подкатегориям (топ-10)
  - Pie по масштабам
  - Line по годам
- EmptyState при 0 моделей

**Критерии готовности:**
- Форма обновляет данные
- Все графики рендерятся с данными
- EmptyState

**Промпт:**
«Этап 12. TZ §10.13. Recharts, цвета из палитры.
EmptyState при отсутствии данных.»

---

## Этап 13. Frontend: админка

**Цель:** /admin со всеми табами.

**Задачи:**
- AdminPage с табами (URL: ?tab=categories)
- AdminTables/CategoriesTable, SubcategoriesTable,
  ParametersTable, BrandsTable, ScalesTable
- CRUD-модалки для каждой сущности
- Для параметров — динамический список опций (type=enum)
- Обработка 409 с понятным сообщением
- Проверка isAdmin при входе на /admin

**Критерии готовности:**
- Доступ только админу
- Все табы работают
- CRUD каждой сущности
- 409 обрабатывается

**Промпт:**
«Этап 13. TZ §10.14. Каждый таб — отдельный компонент.
Для enum — список опций с добавлением/удалением.»

---

## Этап 14. Тесты бэкенда

**Цель:** покрытие unit и integration, CI.

**Задачи:**
- Unit-тесты services (auth, model, user, admin)
- Unit-тесты validator (все правила)
- Unit-тесты upload (валидация, ресайз)
- Integration-тесты всех хендлеров через testcontainers
- Тесты фильтров по параметрам (все типы)
- Тесты прав доступа
- Тесты rate limit, CSRF
- Обновить CI: go test + integration + проверка покрытия

**Критерии готовности:**
- make test — unit зелёные
- make test-integration — integration зелёные
- go test -race без гонок
- Покрытие ≥ 70% (services, validator, upload)
- CI зелёный

**Промпт:**
«Этап 14. TZ §12. Покрой все сервисы и хендлеры. Особое внимание
валидации parameters и фильтрам.»

---

## Этап 15. Интеграция, полировка, README

**Цель:** довести до приёмки, документация.

**Задачи:**
- Прогон чек-листа TZ §13
- Прогон e2e вручную: регистрация → админ добавляет справочники →
  юзер добавляет модель → лента → фильтры → редактирование →
  удаление
- Багфиксы
- README.md: описание, стек, установка, ENV, команды, скриншоты
- CONTRIBUTING.md (кратко)
- Проверка CI
- Проверка покрытия
- docker compose up с нуля
- Финальный golangci-lint

**Критерии готовности:**
- Все чек-листы TZ §13 пройдены
- CI зелёный
- README позволяет поднять проект с нуля за < 5 минут
- Нет TODO в коде

**Промпт:**
«Этап 15. TZ §13. Финальная полировка. README.»

---

## Сводная таблица этапов

| Этап | Название                              | Зависит от |
|------|---------------------------------------|------------|
| 0    | Инициализация репозитория             | —          |
| 1    | Модель данных и миграции              | 0          |
| 2    | Аутентификация                        | 1          |
| 3    | Справочники: чтение + админ-CRUD      | 2          |
| 4    | Модели: CRUD + валидация параметров   | 3          |
| 5    | Загрузка изображений                  | 4          |
| 6    | Пользователь и статистика             | 5          |
| 7    | Swagger, логи, ошибки                 | 6          |
| 8    | Frontend: скелет и дизайн-система     | 7          |
| 9    | Frontend: AuthPage                    | 8          |
| 10   | Frontend: лента и модалка             | 9          |
| 11   | Frontend: гараж и форма модели        | 10         |
| 12   | Frontend: профиль и статистика        | 11         |
| 13   | Frontend: админка                     | 12         |
| 14   | Тесты бэкенда                         | 6, 9       |
| 15   | Интеграция, полировка, README         | 14         |

Этап 14 (тесты) можно вести параллельно с 8–13 (фронт),
если есть возможность распараллелить.

---

## Как пользоваться

Для каждого этапа:
1. Открыть TZ_scalemodelshub.md и ROADMAP_scalemodelshub.md
2. Скопировать промпт из этапа
3. Добавить: «Следуй TZ_scalemodelshub.md, разделы указаны
   в промпте. Не выходи за рамки этапа. Если что-то не описано
   в TZ — спроси перед тем, как писать код.»
4. Проверить результат по критериям готовности
5. Прогнать тесты (для бэкенд-этапов)
6. Закоммитить (Conventional Commits)

Если ИИ пытается забежать вперёд — остановить и напомнить
про границы этапа.

Для быстрого результата можно объединять этапы:
- 0+1 — скелет + БД
- 2+3 — auth + справочники
- 4+5+6 — модели + фото + пользователь
- 8+9 — скелет фронта + auth
- 10+11 — лента + гараж
- 12+13 — профиль + админка