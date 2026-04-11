ENV_FILE ?= .env

include $(ENV_FILE)
export

DB_DSN ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: migrate-up
migrate-up:
	goose -dir migrations postgres "$(DB_DSN)" up

.PHONY: migrate-down
migrate-down:
	goose -dir migrations postgres "$(DB_DSN)" down

.PHONY: migrate-status
migrate-status:
	goose -dir migrations postgres "$(DB_DSN)" status

.PHONY: migrate-create
migrate-create:
	goose -s -dir migrations create $(name) sql


.PHONY: swagger-gen
swagger-gen:
	@echo "Generating Swagger documentation..."
	swag init -g internal/shared/swagger/swagger.go -o docs --parseDependency --parseInternal