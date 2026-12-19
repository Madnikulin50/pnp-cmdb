# pnp-cmdb

Агент CMDB платформы Lowcode (сканирование, инвентаризация, инструмент `cmdb_scan`). Образ: `docker.io/madnikulin50/pnp-cmdb:<tag>` (порт :8085). Для сканирования нужны `NET_RAW`/`NET_ADMIN`.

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
