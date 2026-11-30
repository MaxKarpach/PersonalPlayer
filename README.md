# Music backend

Минимальная заготовка backend-сервиса на Go. Пока сервер отвечает `ok` на `GET /health`.

## Запуск

```sh
go run ./cmd/server
```

По умолчанию сервер слушает порт `8080`. Порт можно изменить переменной `PORT`.

```sh
PORT=3000 go run ./cmd/server
```

Проверить вручную: открыть `http://localhost:8080/health`.
# PersonalPlayer
