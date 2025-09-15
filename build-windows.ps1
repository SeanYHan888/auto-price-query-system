Write-Host "Building Auto Price Query System for Windows..." -ForegroundColor Green

# Build frontend
Write-Host "Building frontend..." -ForegroundColor Yellow
Set-Location frontend
npm install
npm run build
Set-Location ..

# Build Go binary for Windows
Write-Host "Building Windows executable..." -ForegroundColor Yellow
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -ldflags="-w -s -H=windowsgui" -o auto-price-query.exe main_standalone.go

Write-Host "Build complete! Output: auto-price-query.exe" -ForegroundColor Green
Write-Host "This executable can be run on any Windows PC without any dependencies." -ForegroundColor Cyan