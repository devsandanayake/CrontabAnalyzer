.PHONY: dev backend frontend test build docker

# Run backend and frontend together (Ctrl+C stops both).
dev:
	@$(MAKE) -j2 backend frontend

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && pnpm dev

test:
	cd backend && go vet ./... && go test ./...
	cd frontend && pnpm lint && pnpm build

build:
	cd backend && go build -o bin/server ./cmd/server
	cd frontend && pnpm build

docker:
	docker compose up --build
