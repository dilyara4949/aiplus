initswag:
	swag init -g main.go
migrate-up:
	migrate -path internal/migration -database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable" up
create-migration:
	@read -p "migration name: " name; \
	migrate create -ext sql -dir internal/migration -seq $$name