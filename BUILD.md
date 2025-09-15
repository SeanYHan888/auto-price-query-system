# Building Auto Price Query System for Windows

## Prerequisites

### On Development Machine (macOS/Linux):
- Go 1.19 or higher
- Node.js 16+ and npm
- Make (optional, for using Makefile)

### On Windows (for building):
- Go 1.19 or higher
- Node.js 16+ and npm
- Inno Setup (optional, for creating installer)

## Quick Build

### Method 1: Using Make (macOS/Linux)
```bash
# Build for Windows
make build-windows

# The executable will be in: dist/auto-price-query.exe
```

### Method 2: Using Shell Script (macOS/Linux)
```bash
chmod +x build-windows.sh
./build-windows.sh
```

### Method 3: Using PowerShell (Windows)
```powershell
.\build-windows.ps1
```

### Method 4: Manual Build
```bash
# 1. Build frontend
cd frontend
npm install
npm run build
cd ..

# 2. Build Windows executable
GOOS=windows GOARCH=amd64 go build -ldflags="-w -s -H=windowsgui" -o auto-price-query.exe main_standalone.go
```

## Build Options

### Console vs GUI Mode

- **GUI Mode** (no console window):
  ```bash
  go build -ldflags="-w -s -H=windowsgui" -o auto-price-query.exe main_standalone.go
  ```

- **Console Mode** (with console window for debugging):
  ```bash
  go build -ldflags="-w -s" -o auto-price-query.exe main_standalone.go
  ```

### Build Flags Explanation
- `-ldflags="-w -s"`: Strips debug information, reduces file size
- `-H=windowsgui`: Hides console window on Windows
- `GOOS=windows`: Target Windows OS
- `GOARCH=amd64`: Target 64-bit architecture

## Creating Windows Installer

1. Install [Inno Setup](https://jrsoftware.org/isinfo.php) on Windows
2. Build the executable first
3. Run Inno Setup with the provided script:
   ```
   iscc installer-windows.iss
   ```
4. The installer will be created in `dist/AutoPriceQuerySetup.exe`

## Deployment

### Single Executable
The built `auto-price-query.exe` is a standalone executable that includes:
- Go backend server
- React frontend (embedded)
- All dependencies

Simply copy `auto-price-query.exe` to any Windows PC and run it.

### With Installer
The installer will:
- Install the application to Program Files
- Create Start Menu shortcuts
- Create Desktop shortcut (optional)
- Register uninstaller

## Configuration

Create a `.env` file in the same directory as the executable:
```env
PORT=8080
# Add other configuration as needed
```

## Running the Application

1. **Direct Execution**: Double-click `auto-price-query.exe`
2. **Command Line**: `./auto-price-query.exe`
3. **After Installation**: Use Start Menu or Desktop shortcut

The application will:
- Start the server on port 8080 (or configured port)
- Automatically open the browser to http://localhost:8080
- Serve both API and frontend from the same port

## Architecture

The standalone build combines:
- **Backend**: Go server with Gin framework
- **Frontend**: React app built to static files
- **Embedding**: Frontend files embedded into Go binary using `embed` package

This creates a true single-file executable with no external dependencies.

## Troubleshooting

### Build Errors

1. **"pattern frontend/build/*: no matching files found"**
   - Make sure to build frontend first: `cd frontend && npm run build`

2. **"main redeclared in this block"**
   - Use `main_standalone.go` for building standalone version
   - Use `main.go` for development

3. **Large executable size**
   - Normal size is 15-25 MB due to embedded frontend
   - Use UPX for additional compression if needed

### Runtime Issues

1. **Port already in use**
   - Change port in `.env` file
   - Or kill existing process using the port

2. **Can't access from browser**
   - Check Windows Firewall settings
   - Allow the application through firewall

## Advanced Options

### Cross-Platform Builds
```bash
# Build for all platforms
make build-all

# Outputs:
# - dist/auto-price-query.exe (Windows)
# - dist/auto-price-query-mac (macOS)
# - dist/auto-price-query-linux (Linux)
```

### Custom Icon
To add a custom icon to the Windows executable:
1. Create an `.ico` file
2. Use a resource compiler or tools like `goversioninfo`

### Auto-Update
Consider implementing auto-update functionality using:
- GitHub Releases
- Custom update server
- Tools like `go-selfupdate`