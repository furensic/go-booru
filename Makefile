migration:
	migrate create -ext sql -dir ./cmd/migrate/migrations -seq <name>

migrate-up:
	go run cmd/migrate/main.go up

migrate-down:
	go run cmd/migrate/main.go down

air:
	~/go/bin/air

swag:
	~/go/bin/swag init -g cmd/api/main.go

swagfmt:
	~/go/bin/swag fmt

sqlite:
	sqlite3 data.db

rmdb:
	rm data.db; \
	go run cmd/migrate/main.go up