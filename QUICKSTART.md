# 🔐 GoKeeper - Quick Start Guide

**GoKeeper** is now ready! This guide will help you move the project to your GolandProjects directory and get started.

## 📁 Moving to GolandProjects

Since I created the project in `C:\Users\Thomas\OneDrive\Documents\vibeProjects\gokeeper`, you'll want to move it to your GolandProjects directory:

### Option 1: Copy via File Explorer
1. Navigate to `C:\Users\Thomas\OneDrive\Documents\vibeProjects\`
2. Copy the entire `gokeeper` folder
3. Paste it to `C:\Users\Thomas\OneDrive\Documents\GolandProjects\`

### Option 2: Copy via Command Line
```cmd
# Open Command Prompt and run:
xcopy "C:\Users\Thomas\OneDrive\Documents\vibeProjects\gokeeper" "C:\Users\Thomas\OneDrive\Documents\GolandProjects\gokeeper" /E /I
```

### Option 3: Move via Command Line
```cmd
# Move the entire directory:
move "C:\Users\Thomas\OneDrive\Documents\vibeProjects\gokeeper" "C:\Users\Thomas\OneDrive\Documents\GolandProjects\"
```

## 🚀 Getting Started

### Method 1: Automated Setup (Recommended)

1. **Open Command Prompt or PowerShell** in the gokeeper directory:
   ```cmd
   cd C:\Users\Thomas\OneDrive\Documents\GolandProjects\gokeeper
   ```

2. **Run the Windows setup script:**
   ```cmd
   setup.bat
   ```
   
   This will:
   - Check if Go is installed
   - Install dependencies
   - Create configuration files
   - Run tests
   - Build the application
   - Optionally set up Keycloak with Docker

3. **Start GoKeeper:**
   ```cmd
   go run main.go
   ```

4. **Open your browser** to `http://localhost:8081`

### Method 2: Manual Setup

1. **Install dependencies:**
   ```cmd
   go mod tidy
   ```

2. **Create environment file:**
   ```cmd
   copy .env.example .env
   ```

3. **Run tests:**
   ```cmd
   go test ./...
   ```

4. **Start the application:**
   ```cmd
   go run main.go
   ```

## 🎯 Test the Demo

1. **Open your browser** to `http://localhost:8081`

2. **Try the demo authentication:**
   - Username: `admin` (roles: admin, user)
   - Username: `user` (roles: user)
   - Password: any password works in mock mode

3. **Test the JavaScript API:**
   - Login/logout functionality
   - Resource access testing
   - Role-based authorization
   - Session management

## 🔧 Configuration

### Mock Authentication (Default)
The project starts with mock authentication enabled. No additional setup required.

### Real Keycloak Authentication
To use with a real Keycloak instance, edit your `.env` file:

```env
KEYCLOAK_URL=http://localhost:8080
KEYCLOAK_REALM=your-realm
KEYCLOAK_CLIENT_ID=your-client-id
KEYCLOAK_CLIENT_SECRET=your-client-secret
```

## 📚 Using as a Library

To integrate GoKeeper into your existing Go project:

```go
import (
    "gokeeper/auth"
    "gokeeper/config"
    "gokeeper/web"
)

func main() {
    cfg := config.New()
    authService := auth.NewKeycloakService(/* config params */)
    cookieManager := auth.NewCookieManager(/* config params */)
    handler := web.NewHandler(authService, cookieManager, cfg)
    
    // Add to your Gin router
    handler.SetupRoutes(router)
}
```

## 🌐 JavaScript Integration

Include the GoKeeper JavaScript client in your web pages:

```html
<script src="/static/gokeeper.js"></script>
<script>
    const auth = new GoKeeper();
    
    // Authenticate user
    await auth.authenticate('username', 'password');
    
    // Access user properties (read-only)
    console.log(auth.user.first_name);
    console.log(auth.user.roles);
    
    // Check permissions
    const canAccess = await auth.resourceAuthenticate('admin', 'read');
    const hasRole = auth.hasRole('admin');
</script>
```

## 🐳 Docker Support

### Quick Start with Docker Compose
```bash
# Start everything (GoKeeper + Keycloak)
docker-compose up --build

# Start only Keycloak
docker-compose up keycloak
```

### Build Docker Image
```bash
docker build -t gokeeper:latest .
```

## 🛠️ Development Commands

GoKeeper includes a comprehensive Makefile with useful commands:

```bash
# Show all available commands
make help

# Development
make run              # Start with mock auth
make run-keycloak     # Start with Keycloak
make dev             # Full development setup

# Building
make build           # Build binary
make build-prod      # Production build

# Testing
make test            # Run tests
make test-coverage   # Run with coverage
make bench           # Benchmarks

# Docker
make docker          # Build Docker image
make docker-compose  # Start with compose
```

## 📂 Project Structure

```
gokeeper/
├── auth/              # Authentication logic
│   ├── auth.go        # Core interfaces and types
│   ├── cookies.go     # Cookie chunking management
│   ├── keycloak.go    # Keycloak integration
│   └── *_test.go      # Comprehensive tests
├── config/
│   └── config.go      # Configuration management
├── web/
│   └── handlers.go    # HTTP handlers and middleware
├── static/
│   ├── gokeeper.js    # JavaScript client library
│   └── example.html   # Interactive demo page
├── examples/
│   └── integration.go # Integration examples
├── main.go            # Standalone service entry
├── docker-compose.yml # Development environment
├── Dockerfile         # Container build
├── Makefile          # Development commands
├── setup.bat         # Windows setup script
├── setup.sh          # Unix setup script
└── README.md         # Comprehensive documentation
```

## 🔑 Key Features

✅ **Complete Keycloak Integration** - Full wrapper around go-keycloak  
✅ **Secure Cookie Management** - Automatic chunking for large data  
✅ **JavaScript Client** - Modern ES6 class with read-only properties  
✅ **Resource Authorization** - Granular access control  
✅ **Standalone or Library** - Use as service or import  
✅ **Mock Service** - Built-in testing/development auth  
✅ **Docker Support** - Complete containerization  
✅ **Comprehensive Tests** - Unit tests with high coverage  
✅ **Production Ready** - Security best practices  

## 🆘 Troubleshooting

### Common Issues

**Go not found:**
- Install Go 1.21+ from https://golang.org/dl/

**Port 8081 already in use:**
- Change `SERVER_PORT` in `.env` file

**Docker issues:**
- Install Docker Desktop from https://docker.com
- Or skip Docker setup and use mock authentication

**Module issues:**
- Run `go mod tidy` to fix dependencies

### Getting Help

1. Check the comprehensive README.md
2. Look at the example.html for JavaScript usage
3. Review examples/integration.go for Go usage
4. Run tests to verify setup: `go test ./...`

## 🎉 You're Ready!

GoKeeper is now set up and ready to use. The project provides:

- **A working authentication service** with mock and Keycloak support
- **A JavaScript client library** for frontend integration
- **Complete examples** showing all functionality
- **Docker support** for easy deployment
- **Comprehensive documentation** and tests

Start with the demo at `http://localhost:8081` and explore the code to see how everything works together!

---

**🔐 GoKeeper** - Secure, Simple, Scalable Authentication for Go & JavaScript
