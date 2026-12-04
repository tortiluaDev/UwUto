.PHONY: setup storage backend frontend demo demo-avatars build test check stop migrate-up migrate-down
setup:
	./scripts/setup.sh
storage:
	docker compose up -d minio
backend:
	./scripts/backend.sh
demo:
	./scripts/backend.sh -seed-demo
demo-avatars:
	python3 scripts/upload-demo-avatars.py
frontend:
	cd frontend && npm run dev -- --host 127.0.0.1
build:
	mkdir -p work
	cd frontend && npm run build
	cd backend && go build -o ../work/uwuto ./cmd/server
test:
	cd backend && go test ./...
check: test
	cd frontend && npm run check
	cd frontend && npm run build
migrate-up:
	./scripts/backend.sh -migrate up
# Destructive for the current database; use only with a disposable DB.
migrate-down:
	./scripts/backend.sh -migrate down
stop:
	docker compose stop
