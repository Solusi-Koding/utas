BINARY := backend/utas

.PHONY: dev-backend dev-frontend build build-frontend build-backend linux test check

dev-backend:
	cd backend && go run . serve --port 8000

dev-frontend:
	cd frontend && pnpm dev

build: build-frontend build-backend

build-frontend:
	cd frontend && pnpm install --frozen-lockfile && pnpm run build

build-backend:
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o utas .

linux:
	cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o utas-linux-amd64 .

test:
	cd backend && go vet ./... && go test ./...

check: test
	cd frontend && pnpm run check
