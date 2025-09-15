#!/bin/bash

echo "Building Auto Price Query System for Windows..."

# Build frontend
echo "Building frontend..."
cd frontend
npm install
npm run build
cd ..

# Build Go binary for Windows
echo "Building Windows executable..."
GOOS=windows GOARCH=amd64 go build -ldflags="-w -s -H=windowsgui" -o auto-price-query.exe main_standalone.go

echo "Build complete! Output: auto-price-query.exe"
echo "This executable can be run on any Windows PC without any dependencies."