# go-course-8

Репозиторий с 10 изолированными заданиями по основам Go.

Используется Go `1.26.3`.

## Структура

- `TASKS.md` - пояснения по каждому заданию.
- `cmd/task01hello` - запуск программы Hello, World!.
- `cmd/task02variables` - запуск примера с переменными и типами.
- `cmd/task03conditions` - запуск примера с условным оператором.
- `cmd/task04loops` - запуск примера с циклом `for`.
- `cmd/task05functions` - запуск примера с функцией суммы.
- `cmd/task06slices` - запуск примера со срезом и суммой элементов.
- `cmd/task07structs` - запуск примера со структурой `Person`.
- `cmd/task08pointers` - запуск примера с указателями.
- `cmd/task09errors` - запуск примера с обработкой ошибки деления на ноль.
- `cmd/task10goroutines` - запуск примера с горутинами и каналом.
- `internal/tasks/task01hello` - реализация задания 1.
- `internal/tasks/task02variables` - реализация задания 2.
- `internal/tasks/task03conditions` - реализация задания 3.
- `internal/tasks/task04loops` - реализация задания 4.
- `internal/tasks/task05functions` - реализация задания 5.
- `internal/tasks/task06slices` - реализация задания 6.
- `internal/tasks/task07structs` - реализация задания 7.
- `internal/tasks/task08pointers` - реализация задания 8.
- `internal/tasks/task09errors` - реализация задания 9.
- `internal/tasks/task10goroutines` - реализация задания 10.

## Запуск

Проверить все задания:

```powershell
go test ./...
```

Запустить отдельное задание:

```powershell
go run ./cmd/task01hello
go run ./cmd/task02variables
go run ./cmd/task03conditions
go run ./cmd/task04loops
go run ./cmd/task05functions
go run ./cmd/task06slices
go run ./cmd/task07structs
go run ./cmd/task08pointers
go run ./cmd/task09errors
go run ./cmd/task10goroutines
```

## Принцип изоляции

Каждое задание вынесено в отдельный подпакет внутри `internal/tasks`.
Команды в `cmd` нужны только для запуска примеров из консоли, а основная логика остается в маленьких функциях, которые легко читать и проверять тестами.
