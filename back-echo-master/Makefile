APP ?= safar-api

.PHONY: deps
deps:
	go mod tidy

.PHONY: lint
lint:
	GOCACHE=$(PWD)/.gocache GOLANGCI_LINT_CACHE=$(PWD)/.golangci-lint-cache golangci-lint run

.PHONY: lint-fix
lint-fix:
	GOCACHE=$(PWD)/.gocache GOLANGCI_LINT_CACHE=$(PWD)/.golangci-lint-cache golangci-lint run --fix

.PHONY: sqlc
sqlc:
	sqlc generate

.PHONY: migrate-diff
migrate-diff:
	@test -n "$(name)" || (echo "usage: make migrate-diff name=add_books_table" >&2; exit 1)
	atlas migrate diff --env local "$(name)"

.PHONY: migrate-hash
migrate-hash:
	atlas migrate hash --env local

.PHONY: test
test:
	GOCACHE=$(PWD)/.gocache go test ./...

.PHONY: run
run:
	go run ./cmd/api

.PHONY: run-bot
run-bot:
	go run ./cmd/bot

# Atlas'siz: migratsiyalarni docker compose'dagi Postgres'ga to'g'ridan-to'g'ri yozadi (local dev).
# Bir marta ishlatiladi; keyingi yangi migratsiyalar uchun migrate-apply (Atlas) ishlating.
.PHONY: db-init
db-init:
	docker compose up -d postgres
	@until docker compose exec -T postgres pg_isready -U postgres >/dev/null 2>&1; do sleep 1; done
	@for f in db/migrations/*.sql; do echo "-> $$f"; docker compose exec -T postgres psql -q -v ON_ERROR_STOP=1 -U postgres -d safar < $$f || exit 1; done

.PHONY: migrate-apply
migrate-apply:
	atlas migrate apply --env local --url "$$DATABASE_DSN"

.PHONY: migrate-status
migrate-status:
	atlas migrate status --env local --url "$$DATABASE_DSN"

.PHONY: migrate-lint
migrate-lint:
	atlas migrate lint --env local --latest 1

.PHONY: build
build:
	GOCACHE=$(PWD)/.gocache go build ./...
