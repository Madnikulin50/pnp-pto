# pnp-pto

Агент ПТО платформы Lowcode: комплект ПД → черновик ВОР (очередь `inzh.*`, роли reader/composer/reviewer, LLM — только через шлюз платформы `POST /compose/ai/responses`). Образ: `docker.io/madnikulin50/pnp-pto:<tag>`.

## Сборка и тесты

```bash
make test
make build-linux
make ddebug      # локальный образ pnp-pto:dev
```

## Локальный запуск

Требует БД очереди (`queue.Migrate`, миграции 001–008) и MinIO (`kits/`). Основные env:

- `PTO_API_DB_DSN` — подключение к БД очередей;
- `MINIO_ENDPOINT`/`MINIO_ACCESS_KEY`/`MINIO_SECRET_KEY`/`MINIO_BUCKET` — хранилище комплектов;
- `PTO_PLATFORM_API` + `PTO_PLATFORM_TOKEN` (или enroll-секрет) — шлюз платформы;
- `PTO_AI_MODEL` — модель (например `qwen3.5:latest`), `OLLAMA_NUM_CTX` у сервера шлюза.

Провижининг платформы (namespace `pto`): `compose/apply.mjs`; загрузка комплектов — `compose/load-project.mjs` (см. README в `compose/`).

## Релиз

Пуш тега `vX.Y.Z` → GitHub Actions публикует образ в Docker Hub.

## Зависимости

`github.com/madnikulin50/pnp-agent-sdk` (теги) — см. [pnp-agent-sdk](../pnp-agent-sdk).
