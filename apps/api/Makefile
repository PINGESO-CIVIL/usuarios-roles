# Tareas de la API

SQLC_VERSION := v1.29.0

.PHONY: generate
# generate regenera internal/repository desde db/migrations y db/queries
generate:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate