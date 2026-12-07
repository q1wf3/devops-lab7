# ЛР № 10. Docker Compose

Сервис «Билеты» из ЛР № 6 использует PostgreSQL при заданном `PGHOST`. Nginx кэширует успешные GET-ответы по билету на 5 секунд. Сразу после продажи актуальное состояние можно прочитать через прямой порт приложения либо с заголовком `Cache-Control: no-cache` через Nginx.

```sh
cp .env.example .env
# Заменить POSTGRES_PASSWORD в .env
docker compose up -d --build --wait
docker compose ps

curl -fsS -H 'Content-Type: application/json' \
  --data '{"event_name":"Compose","seat":"B8","price":1500}' \
  http://127.0.0.1:19100/tickets
# Подставить ID из ответа
curl -i http://127.0.0.1:19101/tickets/ID
curl -i http://127.0.0.1:19101/tickets/ID
curl -i -X PATCH http://127.0.0.1:19101/tickets/ID/sell
docker compose exec app sh
docker compose logs -f app
```

`docker compose config` показывает подставленные переменные, включая пароль. Для журнала удалить секретные значения. Изменить `APP_PORT` в `.env` и выполнить `docker compose up -d --wait`, чтобы проверить новый порт. После `stop` сохраняются контейнеры, сеть и том. После `down` сохраняется том. `down -v` удаляет том вместе с данными.

Для демонстрации гонки запуска использовать отдельный проект с чистым томом. Файл `compose.race.yaml` даёт PostgreSQL искусственную задержку и позволяет приложению стартовать сразу после запуска контейнера БД.

```sh
docker compose -p lab10-race -f compose.yaml -f compose.race.yaml up -d db app
docker compose -p lab10-race -f compose.yaml -f compose.race.yaml logs app
docker compose -p lab10-race -f compose.yaml -f compose.race.yaml down -v
```
