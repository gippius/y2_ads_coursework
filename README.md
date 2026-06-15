# Курсовой проект по АСД

Консольная информационная система для проката автомобилей.

## Состав проекта

- `cmd/course_project/main.go` — точка входа;
- `internal/service` — бизнес-логика и сохранение в JSON;
- `internal/ui` — консольный интерфейс;
- `internal/ds`, `internal/algorithms`, `internal/domain`, `internal/validation` — структуры данных, алгоритмы и модели;
- `internal/.../*_test.go` — тесты по пакетам;
- `screenshots/` — скриншоты работы программы;
- `docs/Гиппиус-АСД-КП-2026.docx` — пояснительная записка.

## Запуск

```bash
go run ./cmd/course_project
```

## Тесты

```bash
go test ./...
```
