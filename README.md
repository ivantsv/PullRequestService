# Сервис назначения ревьюеров

Backend микросервис для автоматического назначения ревьюеров на Pull Request'ы внутри команд. Реализован на Go + PostgreSQL.

---

## Быстрый старт

Для запуска сервиса требуется только одна команда:

```bash
docker-compose up --build
```

После запуска сервис будет доступен по адресу **http://localhost:8080**

Все конфигурационные переменные окружения уже сконфигурированы в `docker-compose.yaml`, миграции БД применяются автоматически.

---

## Технический стек

| Компонент | Версия/Инструмент |
|-----------|-------------------|
| Язык программирования | Go 1.23 |
| Веб-фреймворк | Gin |
| База данных | PostgreSQL 15 |
| Драйвер БД | pgx/v5 |
| Unit-тестирование | testify |
| Integration-тестирование | testcontainers |

---

## Архитектура

Проект разработан с использованием **Clean Architecture** с чётким разделением ответственности:

**Handler слой** - отвечает за HTTP-коммуникацию, валидацию JSON-запросов и маппинг бизнес-ошибок в HTTP-коды ответов.

**Service слой** - содержит всю бизнес-логику, включая выбор кандидатов, проверку статусов и управление транзакциями.

**Repository слой** - обрабатывает взаимодействие с PostgreSQL.

---

## Тестирование

**Unit-тесты**

Проверяют корректность бизнес-логики с использованием моков репозитория.

```bash
go test ./internal/service/...
```

**Integration/E2E-тесты**

Поднимают реальный PostgreSQL в Docker-контейнере и тестируют API end-to-end.

```bash
go test ./tests/...
```

**Нагрузочное тестирование (k6)**

Для запуска нагрузочных тестов установите k6 и выполните:

```bash
k6 run k6-script.js
```

**Результаты:**
```bash
THRESHOLDS 
http_req_duration ✓ 'p(95)<300' p(95)=33.46ms 
http_req_failed ✓ 'rate<0.001' rate=0.00%

█ TOTAL RESULTS
checks_total.......: 745 24.003067/s
checks_succeeded...: 100.00% 745 out of 745
checks_failed......: 0.00% 0 out of 745
✓ Setup: Team created
✓ GET status is 200
✓ POST PR status is 201
✓ PR assigned reviewers

HTTP
http_req_duration..............: avg=15.94ms min=891.36µs
med=3.19ms max=46.43ms p(90)=32.96ms p(95)=33.46ms
{ expected_response:true }...: avg=15.94ms min=891.36µs
med=3.19ms max=46.43ms p(90)=32.96ms p(95)=33.46ms
http_req_failed................: 0.00% 0 out of 497
http_reqs......................: 497 16.012784/s

EXECUTION
iteration_duration.............: avg=1.03s min=1s med=1.03s
max=1.04s p(90)=1.03s p(95)=1.03s
iterations.....................: 248 7.990283/s
vus............................: 1 min=1 max=10
vus_max........................: 10 min=10 max=10

NETWORK
data_received..................: 222 kB 7.2 kB/s
data_sent......................: 87 kB 2.8 kB/s

running (0m31.0s), 00/10 VUs, 248 complete and 0 interrupted
iterations
default ✓ [ 100% ] 00/10 VUs 30s
```

---

## Реализованные дополнительные задания

- **Статистика** - эндпоинт `GET /stats` для получения аналитики
- **Массовая деактивация** - эндпоинт `POST /team/massDeactivate` с оптимизированным SQL
- **Docker Compose** - полная автоматизация окружения и зависимостей
- **Линтер** - конфигурация `.golangci.yaml` для контроля качества кода


---