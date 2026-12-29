# ДЗ 6. Redis

Запуск PostgreSQL:

```sh
docker run --name movies-db -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=movies -p 5432:5432 -d postgres:16
```

Запуск из корня проекта:

```sh
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/movies?sslmode=disable'
go mod tidy
go run ./cmd/server
```

`MOVIE_BASE_URL` по умолчанию `https://homeworksite.site`, `HTTP_ADDR` по умолчанию `:8080`. `DATABASE_URL` задаёт подключение к PostgreSQL. gRPC на порту 50051.

При старте применяются SQL-миграции, затем загружаются недостающие фильмы. Все запросы к каталогу работают с БД.

```sh
curl 'http://localhost:8080/last-movie'
curl 'http://localhost:8080/load-movies?from=1&to=3'
```

Redis запускается командой `docker run --name movies-redis -p 6379:6379 -d redis:7`. Перед запуском приложения задайте `export REDIS_ADDR=localhost:6379`.

При старте из PostgreSQL строится индекс `movies:index:<слово>` (множества ID, без TTL). Поиск по нескольким словам использует AND. Кэш `movies:cache:<запрос>` живёт 3600 секунд и удаляется при перестроении индекса.

```sh
curl 'http://localhost:8080/search?q=Solaris'
curl 'http://localhost:8080/search?q=Tarkovsky'
```

### Перед проверкой

Выполните `go mod tidy` в корне проекта, чтобы загрузить зависимости и создать `go.sum`.
