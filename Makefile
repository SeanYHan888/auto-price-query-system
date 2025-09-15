.PHONY: build-windows build-mac build-linux clean build-frontend

# Build frontend
build-frontend:
	@echo "Building frontend..."
	cd frontend && npm install && npm run build

# Build for Windows
build-windows: build-frontend
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -ldflags="-w -s -H=windowsgui" -o dist/auto-price-query.exe main_standalone.go
	@echo "Windows build complete: dist/auto-price-query.exe"

# Build for macOS
build-mac: build-frontend
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -ldflags="-w -s" -o dist/auto-price-query-mac main_standalone.go
	@echo "macOS build complete: dist/auto-price-query-mac"

# Build for Linux
build-linux: build-frontend
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o dist/auto-price-query-linux main_standalone.go
	@echo "Linux build complete: dist/auto-price-query-linux"

# Build all platforms
build-all: build-windows build-mac build-linux

# Clean build artifacts
clean:
	rm -rf dist/
	rm -rf frontend/build/

# Run development server
dev:
	go run main.go

# Run frontend development server
dev-frontend:
	cd frontend && npm start