# pnp-pto

Агент ПТО платформы Lowcode: комплект ПД → черновик ВОР (очередь `inzh.*`, роли reader/composer/reviewer, LLM — только через шлюз платформы `POST /compose/ai/responses`). Образ: `docker.io/madnikulin50/pnp-pto:<tag>`.

## Отладка в IDE

Готовые конфигурации в репозитории: GoLand — `.run/pto.run.xml` (откройте каталог репозитория как проект, запустите «pto (debug)»), VSCode — `.vscode/launch.json` (F5, delve).

1. Скопируйте `.env.example` в `.env` (в git не попадает) и заполните: `AGENT_SHARED_SECRET`/`TOKEN` — из `.env` нужного стенда (`docker-conf/<стенд>/.env` монорепы), `LOWCODE_API` — origin платформы: GoLand `http://localhost:3333` или стенды test9 `:28083`, test11 `:28084`, test13 `:28088`, test14 `:28089`.
2. Запускайте под отладчиком — env подхватывается из `.env` (VSCode) или из конфигурации (GoLand).
Для полного пайплайна также задайте `PTO_DSN` и MinIO (см. «Локальный запуск»).
3. Отладка с правкой SDK: временный `replace github.com/madnikulin50/pnp-agent-sdk => ../pnp-agent-sdk` в `go.mod` (не коммитить; CI проверяет отсутствие replace).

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
