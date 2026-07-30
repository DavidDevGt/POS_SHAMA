SHELL := /bin/bash
DATABASE_URL ?= postgres://shama:shama_dev@localhost:5432/pos_shama?sslmode=disable
TEST_DATABASE_URL ?= postgres://shama:shama_dev@localhost:5432/pos_shama_test?sslmode=disable
MIGRATIONS := backend/migrations

.PHONY: db-up db-down migrate-up migrate-down api test test-integration-db test-integration test-all lint web web-test web-build

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

migrate-up:
	docker run --rm --network host -v $(PWD)/$(MIGRATIONS):/migrations \
		migrate/migrate -path=/migrations -database "$(DATABASE_URL)" up

migrate-down:
	docker run --rm --network host -v $(PWD)/$(MIGRATIONS):/migrations \
		migrate/migrate -path=/migrations -database "$(DATABASE_URL)" down 1

api:
	cd backend && go run ./cmd/api

# Tests unitarios: dominio, app, httpapi, worker, fel/mock, config — todos
# contra fakes en memoria (internal/storage/storagetest). Rápidos,
# deterministas, no requieren Postgres ni Docker.
test:
	cd backend && go test ./...

# Prepara una base de datos de prueba desechable (separada de la de
# desarrollo) y le aplica las migraciones. Requiere postgres corriendo
# (`make db-up`).
test-integration-db:
	docker exec pos_shama_postgres dropdb -U shama --if-exists pos_shama_test
	docker exec pos_shama_postgres createdb -U shama pos_shama_test
	docker run --rm --network host -v $(PWD)/$(MIGRATIONS):/migrations \
		migrate/migrate -path=/migrations -database "$(TEST_DATABASE_URL)" up

# Tests de integración: ejercitan internal/storage/postgres contra un
# PostgreSQL real (CHECKs, transacciones, atomicidad) — lo que los fakes no
# pueden validar. Quedan fuera de `go test ./...` por el build tag
# `integration`; se corren aparte a propósito porque son más lentos y
# necesitan Docker.
test-integration: test-integration-db
	cd backend && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -tags=integration ./internal/storage/postgres/... -count=1 -v

# Corre toda la suite: unitarios + integración.
test-all: test test-integration

lint:
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"

web:
	cd frontend && npm start

# Tests del frontend: vitest sobre jsdom (sin navegador real, ver
# frontend/angular.json target "test").
web-test:
	cd frontend && npx ng test

web-build:
	cd frontend && npm run build
