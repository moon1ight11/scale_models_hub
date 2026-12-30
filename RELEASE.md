# Инструкция по релизу и деплою

Документ описывает, как выпускать версии ScaleModelsHub и разворачивать их на VPS.

- [1. Как устроен релиз](#1-как-устроен-релиз)
- [2. Подготовка к релизу](#2-подготовка-к-релизу)
- [3. Запуск релиза](#3-запуск-релиза)
- [4. Первый деплой на VPS](#4-первый-деплой-на-vps)
- [5. Обновление версии](#5-обновление-версии)
- [6. Откат](#6-откат)
- [7. HTTPS и домен](#7-https-и-домен)
- [8. Диагностика](#8-диагностика)

## 1. Как устроен релиз

Релиз полностью автоматизирован workflow
[`.github/workflows/release.yml`](.github/workflows/release.yml). Он запускается:

- при пуше тега вида `vX.Y.Z` (например `v0.1.0`);
- вручную через **Actions → Release → Run workflow** с указанием тега.

Workflow состоит из трёх задач:

| Job | Что делает |
| --- | --- |
| `test` | Проверяет формат тега, прогоняет `go test ./... -race`, собирает фронтенд |
| `publish` | Собирает и публикует образы `backend` и `frontend` в GHCR |
| `github-release` | Создаёт GitHub Release по тегу |

Теги образов, которые публикует `publish`:

- `{{version}}` — например `0.1.0`
- `{{major}}.{{minor}}` — например `0.1`
- `sha-<commit>`
- `latest`

Образы:

```text
ghcr.io/<owner>/scale-models-hub-backend:<tag>
ghcr.io/<owner>/scale-models-hub-frontend:<tag>
```

`<owner>` — владелец репозитория в нижнем регистре (`github.repository_owner`).

## 2. Подготовка к релизу

1. Убедитесь, что ветка `main` актуальна, тесты и сборка проходят локально:

   ```shell
   make test
   cd frontend && npm ci && npm run build
   ```

2. Обновите [`Changelog.md`](Changelog.md) — его содержимое попадёт в тело GitHub Release.
3. При необходимости поднимите версию в [`frontend/package.json`](frontend/package.json).
4. Закоммитьте и запушьте изменения в `main`.

## 3. Запуск релиза

**Вариант A — тег из командной строки (рекомендуется):**

```shell
git tag v0.1.0
git push origin v0.1.0
```

**Вариант B — вручную через GitHub UI:**

Actions → **Release** → **Run workflow** → указать тег (например `v0.1.0`) → Run.

После успешного завершения:

- в **Packages** репозитория появятся два образа;
- в **Releases** появится релиз с заметками;
- в summary job `publish` будет готовая команда деплоя.

> Тег должен соответствовать шаблону `v<major>.<minor>.<patch>` (суффикс вроде `-rc.1`
> допускается — такой релиз помечается как prerelease).

## 4. Первый деплой на VPS

### Предварительные требования

- Docker Engine + плагин `docker compose`
- Доступ к GHCR (токен с правом `read:packages` или публичные пакеты)

### Шаги

**1. Подготовить каталог на сервере и скопировать файлы**

Скопируйте на сервер [`docker-compose.prod.yml`](docker-compose.prod.yml) и
[`.env.prod.example`](.env.prod.example).

```shell
scp docker-compose.prod.yml .env.prod.example user@server:/opt/scalemodelshub/
```

**2. Создать `.env` и заполнить значения**

```shell
cd /opt/scalemodelshub
cp .env.prod.example .env
nano .env
```

Обязательно задайте:

- `IMAGE_PREFIX=ghcr.io/<owner>` — владелец репозитория в нижнем регистре;
- `IMAGE_TAG=v0.1.0` — версия релиза;
- `POSTGRES_PASSWORD` — надёжный пароль;
- `JWT_SECRET` — **не менее 64 символов** (в production это требование валидации);
- `ADMIN_USERNAME`, `ADMIN_PASSWORD` — учётка администратора (создаётся при старте);
- `FRONTEND_ORIGIN` — публичный адрес сайта (например `https://scale.example.com`);
- `HTTP_PORT` — порт, на котором слушает фронтенд (по умолчанию `80`).

**3. Войти в GHCR** (если пакеты приватные)

Создайте GitHub PAT (classic) с правом `read:packages` и выполните:

```shell
echo "<TOKEN>" | docker login ghcr.io -u <github-username> --password-stdin
```

Либо сделайте оба пакета публичными (Package settings → Change visibility).

**4. Запустить стек**

```shell
docker compose --env-file .env -f docker-compose.prod.yml pull
docker compose --env-file .env -f docker-compose.prod.yml up -d
```

**5. Проверить**

```shell
docker compose --env-file .env -f docker-compose.prod.yml ps
```

Все сервисы должны быть в состоянии `healthy`. Backend применяет goose-миграции
автоматически при старте.

Откройте сайт: `http://<server-ip>/` (или ваш домен). Войдите под учёткой админа из `.env`.

## 5. Обновление версии

При выходе новой версии:

```shell
cd /opt/scalemodelshub
# обновите IMAGE_TAG в .env на новый тег, например v0.2.0
docker compose --env-file .env -f docker-compose.prod.yml pull
docker compose --env-file .env -f docker-compose.prod.yml up -d
```

Можно не редактировать файл, а передать переменную разово:

```shell
IMAGE_TAG=v0.2.0 docker compose --env-file .env -f docker-compose.prod.yml up -d
```

## 6. Откат

Укажите предыдущий тег и перезапустите:

```shell
IMAGE_TAG=v0.1.0 docker compose --env-file .env -f docker-compose.prod.yml up -d
```

> Внимание: goose-миграции применяются только «вперёд». Если релиз содержит миграции
> с изменениями схемы, откат кода без отката БД может быть несовместим. Для таких релизов
> предусмотрите резервную копию БД (см. [Диагностика](#8-диагностика)).

## 7. HTTPS и домен

Контейнер `frontend` слушает `HTTP_PORT` (по умолчанию `80`) и не терминирует TLS.
Для HTTPS поставьте перед ним reverse-proxy (Caddy, Traefik или nginx) и проксируйте
на `127.0.0.1:${HTTP_PORT}`. Пример для Caddy:

```caddyfile
scale.example.com {
    reverse_proxy 127.0.0.1:80
}
```

После настройки домена укажите его в `FRONTEND_ORIGIN` в `.env` и перезапустите
`frontend`/`backend`.

## 8. Диагностика

**Просмотр статуса и логов**

```shell
docker compose --env-file .env -f docker-compose.prod.yml ps
docker compose --env-file .env -f docker-compose.prod.yml logs -f backend
docker compose --env-file .env -f docker-compose.prod.yml logs -f frontend
```

**Backend не стартует** — чаще всего не задан или слишком короткий `JWT_SECRET`
(в production нужно ≥ 64 символов), либо отсутствуют `DB_USER`/`DB_NAME`/`ADMIN_*`.

**Проверка живости backend** — endpoint `/health` (пинг БД). Он не проксируется наружу,
поэтому проверяйте через статус контейнера (`healthy`) или изнутри:

```shell
docker compose --env-file .env -f docker-compose.prod.yml exec backend wget -qO- http://127.0.0.1:8080/health
```

**Резервная копия БД**

```shell
docker compose --env-file .env -f docker-compose.prod.yml exec -T postgres \
  pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB" > backup_$(date +%F).sql
```

**Восстановление из дампа**

```shell
cat backup_2026-01-01.sql | docker compose --env-file .env -f docker-compose.prod.yml \
  exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"
```

**Данные (тома):** `pgdata` — база, `uploads` — изображения, `logs` — логи backend.
Они сохраняются между перезапусками и обновлениями.

## Переменные для деплоя (краткая справка)

| Переменная | Назначение |
| --- | --- |
| `IMAGE_PREFIX` | Префикс образов, `ghcr.io/<owner>` |
| `IMAGE_TAG` | Тег образа (версия релиза) |
| `HTTP_PORT` | Публичный порт фронтенда |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | Доступ к PostgreSQL |
| `JWT_SECRET` | Секрет JWT (≥ 64 символов в production) |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | Учётка администратора |
| `FRONTEND_ORIGIN` | Публичный адрес сайта (для CORS) |
| `LOG_LEVEL` | Уровень логирования backend |
| `MAX_UPLOAD_SIZE_MB` / `MAX_IMAGES_PER_MODEL` | Лимиты загрузки изображений |
| `READ_TIMEOUT_SEC` / `WRITE_TIMEOUT_SEC` | Таймауты HTTP-сервера |

Полное описание переменных backend — в [README.md](README.md#переменные-окружения).
