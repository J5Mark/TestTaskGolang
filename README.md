## Тестовое задание

Вообще первый мой вебсервер на го. Чтобы применить миграции:

```sql
  migrate -path ./migrations \
  -database "postgres://postgres:woowooweewee@localhost:5432/postgres?sslmode=disable" up
```

Предварительно нужно сделать docker compose up --build

Доки будут на: http://localhost:4321/swagger/index.html
