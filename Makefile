migration:
	@echo "Migration: "; \
	read MIGRATION_NAME; \
	migrate create -ext sql -dir ./cmd/migrate/migrations -seq $$(MIGRATION_NAME)