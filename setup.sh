#!/bin/bash

# GoKeeper Setup Script
# This script helps you set up GoKeeper for development or production

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}$1${NC}"
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to install Go if not present
install_go() {
    if ! command_exists go; then
        print_error "Go is not installed. Please install Go 1.21 or later from https://golang.org/dl/"
        exit 1
    fi

    GO_VERSION=$(go version | cut -d' ' -f3 | sed 's/go//')
    print_status "Found Go version: $GO_VERSION"
}

# Function to install Docker if not present
check_docker() {
    if ! command_exists docker; then
        print_warning "Docker is not installed. You can install it from https://docker.com"
        print_warning "Docker is optional but recommended for running with Keycloak"
        return 1
    fi

    print_status "Docker is available"
    return 0
}

# Function to setup environment file
setup_env() {
    print_status "Setting up environment configuration..."
    
    if [ ! -f .env ]; then
        if [ -f .env.example ]; then
            cp .env.example .env
            print_status "Created .env file from .env.example"
        else
            cat > .env << EOF
# GoKeeper Configuration
DEBUG=true
SERVER_PORT=8081
SERVER_HOST=localhost
COOKIE_DOMAIN=localhost
COOKIE_SECURE=false
JWT_SECRET=development-secret-change-in-production
EOF
            print_status "Created basic .env file"
        fi
    else
        print_status ".env file already exists"
    fi
}

# Function to install dependencies
install_deps() {
    print_status "Installing Go dependencies..."
    go mod tidy
    go mod download
    print_status "Dependencies installed successfully"
}

# Function to run tests
run_tests() {
    print_status "Running tests..."
    if go test -v ./...; then
        print_status "All tests passed!"
    else
        print_error "Some tests failed"
        return 1
    fi
}

# Function to build the application
build_app() {
    print_status "Building GoKeeper..."
    mkdir -p bin
    if go build -o bin/gokeeper ./main.go; then
        print_status "Build successful! Binary created at bin/gokeeper"
    else
        print_error "Build failed"
        return 1
    fi
}

# Function to setup Keycloak with Docker
setup_keycloak() {
    if ! check_docker; then
        print_warning "Skipping Keycloak setup (Docker not available)"
        return 0
    fi

    if ! command_exists docker-compose; then
        print_warning "docker-compose not found. Skipping Keycloak setup."
        return 0
    fi

    print_status "Setting up Keycloak with Docker Compose..."
    
    # Check if docker-compose.yml exists
    if [ ! -f docker-compose.yml ]; then
        print_error "docker-compose.yml not found"
        return 1
    fi

    # Start Keycloak
    docker-compose up -d keycloak
    
    print_status "Keycloak is starting up..."
    print_status "It will be available at http://localhost:8080"
    print_status "Admin credentials: admin/admin"
    
    # Wait for Keycloak to be ready
    print_status "Waiting for Keycloak to be ready (this may take a minute)..."
    for i in {1..30}; do
        if curl -f -s http://localhost:8080/realms/master >/dev/null 2>&1; then
            print_status "Keycloak is ready!"
            break
        fi
        echo -n "."
        sleep 2
    done
    echo
}

# Function to show next steps
show_next_steps() {
    print_header "🎉 GoKeeper Setup Complete!"
    echo
    print_status "Next steps:"
    echo "1. 📝 Edit .env file with your configuration"
    echo "2. 🚀 Start GoKeeper:"
    echo "   - For development with mock auth: make run"
    echo "   - For development with Keycloak: make run-keycloak"
    echo "   - Direct command: go run main.go"
    echo "3. 🌐 Open your browser to http://localhost:8081"
    echo "4. 📚 Check out the README.md for more information"
    echo
    print_status "Available commands:"
    echo "   make help       - Show all available commands"
    echo "   make test       - Run tests"
    echo "   make build      - Build binary"
    echo "   make dev        - Start full development environment"
    echo
}

# Main setup function
main() {
    print_header "🔐 GoKeeper Setup Script"
    echo

    # Check prerequisites
    install_go
    check_docker

    # Setup environment
    setup_env

    # Install dependencies
    install_deps

    # Run tests
    if ! run_tests; then
        print_warning "Tests failed, but continuing with setup..."
    fi

    # Build application
    build_app

    # Ask user if they want to setup Keycloak
    echo
    read -p "Do you want to set up Keycloak with Docker? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        setup_keycloak
    else
        print_status "Skipping Keycloak setup. You can run with mock authentication."
    fi

    # Show next steps
    show_next_steps
}

# Help function
show_help() {
    print_header "GoKeeper Setup Script Help"
    echo
    echo "Usage: $0 [OPTION]"
    echo
    echo "Options:"
    echo "  --help, -h          Show this help message"
    echo "  --skip-tests        Skip running tests during setup"
    echo "  --skip-keycloak     Skip Keycloak setup"
    echo "  --production        Setup for production (with PostgreSQL)"
    echo
    echo "Environment Variables:"
    echo "  SKIP_TESTS=1        Skip tests"
    echo "  SKIP_KEYCLOAK=1     Skip Keycloak setup"
    echo "  PRODUCTION=1        Production setup"
    echo
}

# Parse command line arguments
SKIP_TESTS=false
SKIP_KEYCLOAK=false
PRODUCTION=false

while [[ $# -gt 0 ]]; do
    case $1 in
        --help|-h)
            show_help
            exit 0
            ;;
        --skip-tests)
            SKIP_TESTS=true
            shift
            ;;
        --skip-keycloak)
            SKIP_KEYCLOAK=true
            shift
            ;;
        --production)
            PRODUCTION=true
            shift
            ;;
        *)
            print_error "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Check environment variables
if [ "${SKIP_TESTS}" = "1" ]; then
    SKIP_TESTS=true
fi

if [ "${SKIP_KEYCLOAK}" = "1" ]; then
    SKIP_KEYCLOAK=true
fi

if [ "${PRODUCTION}" = "1" ]; then
    PRODUCTION=true
fi

# Run main setup
main
