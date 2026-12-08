# RentEstate — система управления арендой недвижимости

Прототип (MVP) к курсовой работе по дисциплине «Архитектура клиент-серверных приложений»,
тема «Разработка архитектуры и прототипа системы управления арендой недвижимости и сдачей в аренду».

Арендодатель размещает объекты с фотографиями. Арендатор ищет жильё и подаёт заявку.
Когда арендодатель одобряет заявку, система заключает договор аренды и строит помесячный график платежей.
Сведения о договорах и поступивших оплатах автоматически выгружаются в 1С:Бухгалтерию через OData.

## Архитектура

Система построена на микросервисах с единой точкой входа (API Gateway):

```
Браузер (React + TS) ──HTTP/GraphQL──► nginx ──► api-gateway (Go, gqlgen)
                                                    │ gRPC
               ┌────────────────┬───────────────────┼──────────────────┐
               ▼                ▼                   ▼                  ▼
          auth-service   property-service    lease-service    integration-service ──OData──► 1С:Бухгалтерия
          PG auth_db     PG property_db      PG lease_db      PG integration_db
          Redis          Redis, MinIO        outbox ─┐                ▲
                               ▲                     ▼                │
                               └───────────── RabbitMQ (rentestate.events) ─┘
```

| Компонент | Назначение | Хранилища |
|---|---|---|
| `gateway` | GraphQL API (gqlgen), проверка JWT, агрегация данных, DataLoader, выдача фото | — |
| `services/auth` | регистрация, вход, роли, JWT; защита от перебора паролей | PostgreSQL, Redis |
| `services/property` | каталог объектов, поиск, фото | PostgreSQL, Redis (кэш), MinIO |
| `services/lease` | заявки, договоры, график и оплата платежей, Transactional Outbox | PostgreSQL |
| `services/integration` | выгрузка контрагентов, договоров и поступлений в 1С (OData) | PostgreSQL |
| `mocks/onec-odata` | эмулятор стандартного OData-интерфейса 1С для разработки | память |
| `web` | SPA на React + TypeScript (Vite, Apollo Client) | — |

Синхронные вызовы идут по gRPC (контракты лежат в `proto/`), асинхронные — через события RabbitMQ:
- `lease.signed`: property-service помечает объект как «сдан», а integration-service создаёт в 1С контрагента и договор;
- `payment.paid`: integration-service создаёт в 1С документ «Поступление на расчётный счёт».

## Запуск

Нужен Docker Desktop.

```bash
docker compose up --build -d      # первая сборка занимает несколько минут
python scripts/seed.py            # демо-данные (по умолчанию http://localhost:3000)
```

| Адрес | Что там |
|---|---|
| http://localhost:3000 | веб-интерфейс |
| http://localhost:3000/playground | GraphQL Playground |
| http://localhost:8090 | эмулятор 1С: выгруженные данные |
| http://localhost:15672 | RabbitMQ (guest / guest) |
| http://localhost:9001 | консоль MinIO (minioadmin / minioadmin) |

Если какой-то порт на компьютере занят, его можно переопределить переменной окружения
(`WEB_PORT`, `ONEC_PORT`, `RABBIT_UI_PORT`, `MINIO_UI_PORT`), например в PowerShell: `$env:WEB_PORT=3001; docker compose up -d`.

Учётные записи:
- администратор: `admin@rentestate.local` / `admin123`;
- после `seed.py`: `petrov@rentestate.demo`, `orlova@rentestate.demo` (арендодатели), `sidorova@rentestate.demo`, `kuznetsov@rentestate.demo` (арендаторы), пароль `demo123`.

### Kubernetes (minikube)

```bash
minikube start && minikube addons enable ingress
eval $(minikube docker-env) && docker compose build   # образы собираются внутри minikube
kubectl apply -k deploy/k8s
# в hosts добавить: <minikube ip> rentestate.local → http://rentestate.local
```

CI/CD описан в `Jenkinsfile`: тесты → сборка образов → публикация → `kubectl apply -k` → smoke-тест.

## Разработка

```bash
go mod tidy && go test ./...                 # бэкенд
cd web && npm install && npm run dev         # фронтенд на :5173 (проксирует /graphql на :8080)
make proto                                   # перегенерировать gRPC-код
make gql                                     # перегенерировать GraphQL-код шлюза
```

## Структура

```
proto/                   контракты gRPC (Protocol Buffers)
gen/go/                  сгенерированный gRPC-код
pkg/                     общие пакеты: конфигурация, логирование, gRPC, события, JWT, миграции
services/<сервис>/       main.go, internal/{domain,repository,service,grpcapi}, migrations/
gateway/                 GraphQL-схема, резолверы, middleware
mocks/onec-odata/        эмулятор 1С OData
web/                     фронтенд
deploy/                  init-скрипт PostgreSQL, манифесты Kubernetes
docs/diagrams/           диаграммы архитектуры (draw.io + PNG)
scripts/                 демо-данные
```
