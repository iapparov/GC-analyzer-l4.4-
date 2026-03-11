# GC Analyzer

Утилита анализа GC и памяти Go-приложения. Собирает метрики из `runtime.MemStats`, отдаёт их через HTTP в формате Prometheus, позволяет менять процент срабатывания GC и предоставляет профилирование через pprof.

---

## Структура проекта

```
├── cmd/gcAnalyzer/main.go           # Точка входа
├── internal/
│   ├── app/app.go                   # Инициализация запуск сервера
│   ├── config/config.go             # Конфигурация из .env
│   ├── service/
│   │   ├── collector_service.go     # Сбор runtime.MemStats
│   │   └── formatter_service.go     # Prometheus Gauge-метрики + обновление значений
│   └── web/
│       ├── handlers/gc_handler.go   # Эндпоинт для debug.SetGCPercent
│       └── router/router.go         # Роутинг: /metrics, /gc/percent, /debug/pprof/*
├── docker-compose.yaml              # Prometheus в Docker
├── prometheus.yml                   # Конфиг Prometheus
├── .env / .env.example              # Конфиг сервера
└── README.md
```

---

## Требования

- Go 1.21+
- Docker и Docker Compose (для Prometheus)

---

## Запуск

### 1. Клонировать и подготовить окружение

```bash
cd GC-analyzer-l4.4-
cp .env.example .env
```

Содержимое `.env`:

```dotenv
HOST=0.0.0.0
PORT=8080
TICKER=5s
```

- `HOST` — адрес, на котором слушает сервер
- `PORT` — порт сервера
- `TICKER` — интервал обновления метрик (каждые 5 секунд вызывается `runtime.ReadMemStats`)

### 2. Запустить приложение

```bash
go run cmd/gcAnalyzer/main.go
```

Сервер стартует на `http://localhost:8080`.

### 3. Запустить Prometheus

```bash
docker compose up -d
```

Prometheus будет доступен на `http://localhost:9090` и автоматически скрейпит метрики с `http://host.docker.internal:8080/metrics`.

---

## API-эндпоинты

| Эндпоинт | Метод | Описание |
|---|---|---|
| `/metrics` | GET | Метрики в формате Prometheus |
| `/gc/percent?value=<число>` | GET | Изменить процент срабатывания GC |
| `/debug/pprof/` | GET | Индекс профилей pprof |
| `/debug/pprof/profile` | GET | CPU-профиль (по умолчанию 30 сек) |
| `/debug/pprof/heap` | GET | Профиль кучи (через index) |
| `/debug/pprof/cmdline` | GET | Аргументы командной строки |
| `/debug/pprof/symbol` | GET/POST | Резолв адресов в имена функций |
| `/debug/pprof/trace` | GET | Трейс выполнения |

---

## Экспортируемые метрики

| Метрика | Тип | Описание |
|---|---|---|
| `go_memory_alloc_bytes` | Gauge | Текущая аллоцированная память (байты) |
| `go_memory_total_bytes` | Gauge | Суммарно аллоцированная память за всё время (байты) |
| `go_memory_mallocs` | Gauge | Количество операций выделения памяти |
| `go_memory_frees` | Gauge | Количество операций освобождения памяти |
| `go_memory_heap_alloc_bytes` | Gauge | Память в куче — аллоцированная (байты) |
| `go_memory_heap_sys_bytes` | Gauge | Память в куче — запрошенная у ОС (байты) |
| `go_memory_heap_idle_bytes` | Gauge | Память в куче — свободные спаны (байты) |
| `go_memory_heap_in_use_bytes` | Gauge | Память в куче — используемые спаны (байты) |
| `go_memory_num_gc` | Gauge | Количество завершённых циклов GC |
| `go_memory_last_gc_time_seconds` | Gauge | Unix-время последней сборки мусора (секунды) |

