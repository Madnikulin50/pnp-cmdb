# pnp-cmdb

Агент CMDB платформы Lowcode (сканирование, инвентаризация, инструмент `cmdb_scan`). Образ: `docker.io/madnikulin50/pnp-cmdb:<tag>` (порт :8085). Для сканирования нужны `NET_RAW`/`NET_ADMIN`.

## Отладка в IDE

Готовые конфигурации в репозитории: GoLand — `.run/cmdb.run.xml` (откройте каталог репозитория как проект, запустите «cmdb (debug)»), VSCode — `.vscode/launch.json` (F5, delve).

1. Скопируйте `.env.example` в `.env` (в git не попадает) и заполните: `AGENT_SHARED_SECRET`/`TOKEN` — из `.env` нужного стенда (`docker-conf/<стенд>/.env` монорепы), `LOWCODE_API` — origin платформы: GoLand `http://localhost:3333` или стенды test9 `:28083`, test11 `:28084`, test13 `:28088`, test14 `:28089`.
2. Запускайте под отладчиком — env подхватывается из `.env` (VSCode) или из конфигурации (GoLand).
3. Отладка с правкой SDK: временный `replace github.com/madnikulin50/pnp-agent-sdk => ../pnp-agent-sdk` в `go.mod` (не коммитить; CI проверяет отсутствие replace).

## Сборка и тесты

```bash
make test
make build-linux
make ddebug
```

## Локальный запуск

```bash
docker run --rm --cap-add NET_RAW --cap-add NET_ADMIN \
  -p 8085:8085 -v cmdb-data:/data \
  -e AGENT_SHARED_SECRET=<секрет стенда> \
  pnp-cmdb:dev --listen=:8085 --db-path=/data/cmdb.db --api=http://<платформа>
```

## Релиз

Пуш тега `vX.Y.Z` → GitHub Actions публикует образ в Docker Hub.

## Changelog

### 1.0.1
- Release drill: проверка независимого релизного пайплайна (specs/006-agents-external-repos, T027).
