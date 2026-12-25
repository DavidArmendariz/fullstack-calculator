set shell := ["bash", "-euo", "pipefail", "-c"]

image := "fullstack-calculator"
port := env("PORT", "8080")

default:
    @just --list

install:
    cd backend && go mod download
    cd frontend && npm ci

backend:
    cd backend && PORT={{port}} go run ./cmd/server

frontend:
    cd frontend && npm run dev

test: test-backend test-frontend

test-backend:
    cd backend && go vet ./... && go test -race ./...

test-frontend:
    cd frontend && npm run typecheck && npm test

e2e:
    cd frontend && npx playwright test

e2e-screenshots:
    cd frontend && SCREENSHOT_DIR=../docs/screenshots npx playwright test -g "captures screenshots"

coverage: coverage-backend coverage-frontend

coverage-backend:
    cd backend && go test -covermode=atomic -coverprofile=coverage.out ./...
    cd backend && go tool cover -func=coverage.out | tail -n 1
    cd backend && go tool cover -html=coverage.out -o coverage.html
    @echo "Backend HTML report: backend/coverage.html"

coverage-frontend:
    cd frontend && npm run coverage
    @echo "Frontend HTML report: frontend/coverage/index.html"

build:
    cd frontend && npm run build
    cd backend && CGO_ENABLED=0 go build -trimpath -o bin/server ./cmd/server

serve: build
    STATIC_DIR=frontend/dist PORT={{port}} backend/bin/server

docker-build:
    docker build -t {{image}} .

docker: docker-build
    docker run --rm -p {{port}}:8080 {{image}}
