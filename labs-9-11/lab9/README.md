# ЛР № 9. Работа с образами в Docker

Вариант 8. Сервис вычисляет SHA-256 и MD5 от байтов тела запроса. MD5 используется для демонстрации контрольной суммы.

```sh
docker build -f Dockerfile.naive -t q1wf3-lab9:naive .
docker build --target alpine -t q1wf3-lab9:alpine .
docker build --target distroless -t q1wf3-lab9:1.0.0 .
for tag in 1.0 1 latest stable; do
  docker tag q1wf3-lab9:1.0.0 "q1wf3-lab9:$tag"
done
docker images --digests q1wf3-lab9

docker run --rm -d --name lab9-ok -p 127.0.0.1:19090:8080 q1wf3-lab9:1.0.0
curl -fsS --data-binary abc http://127.0.0.1:19090/hash/sha256
curl -fsS --data-binary abc http://127.0.0.1:19090/hash/md5
docker run --rm -d --name lab9-fail -e DEMO_UNHEALTHY=1 q1wf3-lab9:1.0.0
docker ps --filter name=lab9-
docker rm -f lab9-ok lab9-fail
```

Контрольный замер контекста в `evidence/07-context-*.txt` выполнен в двух отдельных временных каталогах. В каждый помещён один и тот же файл `tmp/sample.log` размером 512 КиБ. В первом каталоге фильтр отсутствовал, во втором использован `.dockerignore`. Команды сборки запускались с `--no-cache --progress=plain`.

Для ЛР № 11 команда `./build-ticket.sh 1.0.0` собирает образ сервиса «Билеты» из соседнего каталога `lab10`. Версия задаётся аргументом сборки и проверяется через `/health`. Публикация образа хеширования в Docker Hub и его обратное скачивание остаются отдельным шагом.
