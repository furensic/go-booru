migration:
	migrate create -ext sql -dir ./cmd/migrate/migrations -seq <name>

migrate-up:
	go run cmd/migrate/main.go up

migrate-down:
	go run cmd/migrate/main.go down

air:
	~/go/bin/air
