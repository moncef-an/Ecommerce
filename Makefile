# ==============================================================================
# 🛍️ NovaStore E-Commerce — Full-Stack Makefile
# ==============================================================================

.PHONY: run run-unified backend frontend build test docker-up docker-down help

# Default goal
.DEFAULT_GOAL := help

## 🚀 Run both Backend and Frontend concurrently (Separate Dev Windows)
run:
	@powershell -NoProfile -ExecutionPolicy Bypass -Command "\
		Write-Host '==================================================' -ForegroundColor Cyan; \
		Write-Host '   Starting NovaStore Full-Stack Application...   ' -ForegroundColor Cyan; \
		Write-Host '==================================================' -ForegroundColor Cyan; \
		Start-Process powershell -ArgumentList '-NoExit', '-Command', 'cd Backend; Write-Host \"=== [Go Fiber Backend API] ===\" -ForegroundColor Green; go run cmd/main.go'; \
		Start-Process powershell -ArgumentList '-NoExit', '-Command', 'cd frontend; Write-Host \"=== [Vite React Frontend] ===\" -ForegroundColor Magenta; npm run dev'; \
		Write-Host ''; \
		Write-Host '✅ Backend and Frontend launched in dedicated development windows!' -ForegroundColor Green; \
		Write-Host ''; \
		Write-Host '🌐 WHERE TO GO:' -ForegroundColor Yellow; \
		Write-Host '  👉 Storefront (Frontend UI):   http://localhost:5173' -ForegroundColor White; \
		Write-Host '  👉 REST API Base URL:          http://localhost:3030/api/v1' -ForegroundColor White; \
		Write-Host '  👉 Interactive Swagger Docs:   http://localhost:3030/swagger/' -ForegroundColor White; \
		Write-Host '==================================================' -ForegroundColor Cyan; \
	"

## 🔀 Run both Backend and Frontend in a single unified terminal
run-unified:
	@npx --yes concurrently --kill-others \
		-n "backend,frontend" \
		-c "green.bold,magenta.bold" \
		"cd Backend && go run cmd/main.go" \
		"cd frontend && npm run dev"

## 🐹 Run Go Backend only
backend:
	@echo Starting Go Fiber Backend on http://localhost:3030 ...
	@cd Backend && go run cmd/main.go

## ⚛️ Run Vite React Frontend only
frontend:
	@echo Starting Vite React Frontend on http://localhost:5173 ...
	@cd frontend && npm run dev

## 🐳 Start all services with Docker Compose (API + MySQL + Redis)
docker-up:
	@echo Starting Docker Compose stack...
	@cd Backend && docker compose up -d --build
	@echo Docker services running. Frontend can be started with 'make frontend'.

## 🛑 Stop Docker Compose services
docker-down:
	@echo Stopping Docker Compose stack...
	@cd Backend && docker compose down

## 🔨 Build both Backend and Frontend for production
build:
	@echo Building Go Backend binary...
	@cd Backend && go build -o bin/api.exe cmd/main.go
	@echo Building React Frontend bundle...
	@cd frontend && npm run build
	@echo Build completed successfully.

## 📖 Display available commands
help:
	@echo.
	@echo  NovaStore Makefile Commands:
	@echo  -------------------------------------------------------------
	@echo   make run          - Launch Backend and Frontend in separate windows (Recommended)
	@echo   make run-unified  - Launch both in a single terminal with colored output
	@echo   make backend      - Run Go Backend only (port 3030)
	@echo   make frontend     - Run Vite React Frontend only (port 5173)
	@echo   make docker-up    - Spin up backend, MySQL, and Redis with Docker Compose
	@echo   make docker-down  - Stop Docker Compose containers
	@echo   make build        - Compile Go binary and build frontend production bundle
	@echo  -------------------------------------------------------------
	@echo   Where to go:
	@echo   * Open your browser at: http://localhost:5173
	@echo   * Swagger API docs at:  http://localhost:3030/swagger/
	@echo.

