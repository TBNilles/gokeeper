@echo off
REM GoKeeper Setup Script for Windows
REM This batch script helps you set up GoKeeper on Windows

setlocal enabledelayedexpansion

echo.
echo ================================
echo    GoKeeper Windows Setup
echo ================================
echo.

REM Check if Go is installed
go version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Go is not installed. Please install Go 1.21 or later from https://golang.org/dl/
    pause
    exit /b 1
)

echo [INFO] Go is installed
go version

REM Check if Docker is available (optional)
docker --version >nul 2>&1
if errorlevel 1 (
    echo [WARN] Docker is not installed. This is optional but recommended for Keycloak.
    echo [WARN] You can install Docker Desktop from https://docker.com
) else (
    echo [INFO] Docker is available
    docker --version
)

REM Create .env file if it doesn't exist
if not exist .env (
    if exist .env.example (
        copy .env.example .env >nul
        echo [INFO] Created .env file from .env.example
    ) else (
        echo # GoKeeper Configuration > .env
        echo DEBUG=true >> .env
        echo SERVER_PORT=8081 >> .env
        echo SERVER_HOST=localhost >> .env
        echo COOKIE_DOMAIN=localhost >> .env
        echo COOKIE_SECURE=false >> .env
        echo JWT_SECRET=development-secret-change-in-production >> .env
        echo [INFO] Created basic .env file
    )
) else (
    echo [INFO] .env file already exists
)

REM Install dependencies
echo [INFO] Installing Go dependencies...
go mod tidy
if errorlevel 1 (
    echo [ERROR] Failed to install dependencies
    pause
    exit /b 1
)
echo [INFO] Dependencies installed successfully

REM Run tests
echo [INFO] Running tests...
go test -v ./...
if errorlevel 1 (
    echo [WARN] Some tests failed, but continuing with setup...
) else (
    echo [INFO] All tests passed!
)

REM Build the application
echo [INFO] Building GoKeeper...
if not exist bin mkdir bin
go build -o bin\gokeeper.exe .\main.go
if errorlevel 1 (
    echo [ERROR] Build failed
    pause
    exit /b 1
)
echo [INFO] Build successful! Binary created at bin\gokeeper.exe

REM Ask about Keycloak setup
echo.
set /p setup_keycloak="Do you want to set up Keycloak with Docker? (y/N): "
if /i "!setup_keycloak!"=="y" (
    docker-compose --version >nul 2>&1
    if errorlevel 1 (
        echo [WARN] docker-compose not found. Skipping Keycloak setup.
    ) else (
        echo [INFO] Setting up Keycloak with Docker Compose...
        docker-compose up -d keycloak
        echo [INFO] Keycloak is starting up...
        echo [INFO] It will be available at http://localhost:8080
        echo [INFO] Admin credentials: admin/admin
        echo [INFO] Waiting for Keycloak to be ready...
        timeout /t 30 /nobreak >nul
    )
) else (
    echo [INFO] Skipping Keycloak setup. You can run with mock authentication.
)

echo.
echo ================================
echo   Setup Complete!
echo ================================
echo.
echo Next steps:
echo 1. Edit .env file with your configuration
echo 2. Start GoKeeper:
echo    - For development: go run main.go
echo    - Or use the binary: bin\gokeeper.exe
echo 3. Open your browser to http://localhost:8081
echo 4. Check out the README.md for more information
echo.
echo Available test users for mock authentication:
echo - Username: admin, Password: any
echo - Username: user, Password: any
echo.
pause
