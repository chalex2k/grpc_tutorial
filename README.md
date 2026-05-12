# gRPC Tutorial: Полный учебный пример

Этот проект показывает основные возможности gRPC на Go:
- Unary RPC
- Server streaming
- Client streaming
- Bidirectional streaming
- Metadata (входящая/исходящая)
- Deadline и cancellation
- Коды ошибок (`InvalidArgument`, `Unauthenticated`, `PermissionDenied`, `DeadlineExceeded`)
- Unary и stream interceptors

## Структура проекта

- `api/demo/v1/demo.proto` - контракт API
- `internal/gen/demo/v1/*` - сгенерированный код
- `internal/demo/service.go` - реализация сервиса
- `cmd/server/main.go` - gRPC-сервер + interceptors
- `cmd/client/main.go` - демо-клиент, который вызывает все RPC

## Установка инструментов

### 1) Установить protoc

Linux (Debian/Ubuntu):

```bash
sudo apt-get update
sudo apt-get install -y protobuf-compiler
```

macOS (Homebrew):

```bash
brew install protobuf
```

Проверка:

```bash
protoc --version
```

### 2) Установить Go-генераторы

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Добавить `$GOPATH/bin` в `PATH` (для текущей сессии):

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
```

Проверка:

```bash
protoc-gen-go --version
protoc-gen-go-grpc --version
```

## Генерация кода из .proto

Вариант через Makefile (рекомендуется):

```bash
make proto
```

Проверка генерации + сборки:

```bash
make proto-check
```

Эквивалентная команда `protoc` из корня репозитория:

```bash
PATH="$(go env GOPATH)/bin:$PATH" protoc -I api \
  --go_out=. \
  --go-grpc_out=. \
  api/demo/v1/demo.proto
```

Важно:
- Путь генерации определяется `option go_package` в `api/demo/v1/demo.proto`.
- В этом проекте `go_package` указывает на `internal/gen/demo/v1`, поэтому generated-код кладется именно туда.

## Запуск

Терминал 1 (сервер):

```bash
go run ./cmd/server
```

Терминал 2 (клиент):

```bash
go run ./cmd/client
```

## Как отправлять запросы вручную

Для ручных запросов удобно использовать `grpcurl`.

### Установить grpcurl

Linux/macOS через Go:

```bash
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
export PATH="$(go env GOPATH)/bin:$PATH"
```

Проверка:

```bash
grpcurl --version
```

### Важно для этого проекта

Сервер в демо использует проверку metadata:
- `authorization: Bearer demo-token`

Поэтому в каждый ручной запрос добавляйте заголовок:
- `-H 'authorization: Bearer demo-token'`

### Unary: `Echo`

```bash
grpcurl -plaintext \
  -H 'authorization: Bearer demo-token' \
  -H 'x-request-id: manual-1' \
  -d '{"message":"hello from grpcurl"}' \
  localhost:50051 demo.v1.DemoService/Echo
```

### Server streaming: `ServerStreamCountdown`

```bash
grpcurl -plaintext \
  -H 'authorization: Bearer demo-token' \
  -d '{"from":5}' \
  localhost:50051 demo.v1.DemoService/ServerStreamCountdown
```

### SlowOperation (демо deadline)

```bash
grpcurl -plaintext \
  -H 'authorization: Bearer demo-token' \
  -d '{"waitSeconds":3}' \
  localhost:50051 demo.v1.DemoService/SlowOperation
```

Примечание:
- Методы `ClientStreamSum` и `BidiChat` технически можно дергать вручную, но для них удобнее использовать программный клиент (`cmd/client`), потому что это стриминговые сценарии с несколькими сообщениями.

## Что смотреть в выводе

- `Echo` читает `x-request-id` из metadata и возвращает его в ответе.
- `ServerStreamCountdown` отправляет несколько сообщений от сервера к клиенту.
- `ClientStreamSum` получает несколько сообщений от клиента и возвращает один итоговый ответ.
- `BidiChat` показывает двунаправленный обмен сообщениями в одном стриме.
- `SlowOperation` демонстрирует поведение при `DeadlineExceeded`.
- Interceptors проверяют `authorization` и логируют длительность вызовов.
