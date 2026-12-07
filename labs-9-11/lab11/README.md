# ЛР № 11. Введение в Kubernetes

Сервис «Билеты» работает с in-memory хранилищем из ЛР № 6. У каждой реплики своё хранилище. Через `port-forward` запросы идут в один выбранный Pod, а для общего состояния нескольких реплик нужен внешний репозиторий наподобие PostgreSQL из ЛР № 10.

```sh
kind create cluster --name q1wf3-labs
../lab9/build-ticket.sh 1.0.0
../lab9/build-ticket.sh 1.1.0
kind load docker-image --name q1wf3-labs q1wf3-ticket-lab9:1.0.0 q1wf3-ticket-lab9:1.1.0

k() { kubectl --context kind-q1wf3-labs "$@"; }
k create namespace q1wf3-lab11
kn() { k -n q1wf3-lab11 "$@"; }
kn apply -f deployment.yaml -f service.yaml
kn rollout status deployment/ticket-service
kn get pods
kn port-forward service/ticket-service 19110:80
# Из другого терминала: curl http://127.0.0.1:19110/health
```

```sh
kn scale deployment/ticket-service --replicas=4
kn rollout status deployment/ticket-service
kn get pods
kn scale deployment/ticket-service --replicas=2
kn rollout status deployment/ticket-service

kn set image deployment/ticket-service ticket=q1wf3-ticket-lab9:1.1.0
kn rollout status deployment/ticket-service
kn rollout undo deployment/ticket-service
kn rollout status deployment/ticket-service
# Перед повторным port-forward дождаться завершения старых Pod и проверить /health.

kn set image deployment/ticket-service ticket=q1wf3-ticket-lab9:does-not-exist-demo
kn get pods -w
kn describe pod ИМЯ_POD_С_ImagePullBackOff
kn apply -f deployment.yaml
kn rollout status deployment/ticket-service

kn delete pod ИМЯ_РАБОТАЮЩЕГО_POD
kn rollout status deployment/ticket-service
kn get pods

kn apply -f service-loadbalancer.yaml
kn get service ticket-service
```

В kind без контроллера балансировки поле `EXTERNAL-IP` остаётся `<pending>`. Локальный `port-forward` продолжает работать. В облачном Kubernetes с поддержкой LoadBalancer контроллер создаёт внешний балансировщик, а его адрес появляется в `.status.loadBalancer.ingress`. Сервис будет доступен на порту 80 по присвоенному IP или DNS-имени.
