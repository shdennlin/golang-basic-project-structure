#!/bin/bash

# generate.sh - Code generation script for golang-basic-project-structure
# This script runs all code generation tools (protobuf, GraphQL, mocks)

set -e  # Exit on error
set -u  # Exit on undefined variable

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Project root directory
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo -e "${BLUE}=================================================${NC}"
echo -e "${BLUE}  Code Generation Script${NC}"
echo -e "${BLUE}=================================================${NC}"
echo ""

# Check if required tools are installed
check_tools() {
    echo -e "${YELLOW}Checking required tools...${NC}"

    local tools_missing=0

    # Check protoc
    if ! command -v protoc &> /dev/null; then
        echo -e "${RED}✗ protoc not found. Please install Protocol Buffers compiler.${NC}"
        echo -e "${YELLOW}  Install: https://grpc.io/docs/protoc-installation/${NC}"
        tools_missing=1
    else
        echo -e "${GREEN}✓ protoc found: $(protoc --version)${NC}"
    fi

    # Check gqlgen
    if ! command -v gqlgen &> /dev/null; then
        echo -e "${RED}✗ gqlgen not found.${NC}"
        echo -e "${YELLOW}  Install: go install github.com/99designs/gqlgen@latest${NC}"
        tools_missing=1
    else
        echo -e "${GREEN}✓ gqlgen found${NC}"
    fi

    # Check mockgen
    if ! command -v mockgen &> /dev/null; then
        echo -e "${RED}✗ mockgen not found.${NC}"
        echo -e "${YELLOW}  Install: go install go.uber.org/mock/mockgen@latest${NC}"
        tools_missing=1
    else
        echo -e "${GREEN}✓ mockgen found${NC}"
    fi

    if [ $tools_missing -eq 1 ]; then
        echo -e "${RED}Some required tools are missing. Please install them first.${NC}"
        exit 1
    fi

    echo ""
}

# Generate Protocol Buffers code
generate_proto() {
    echo -e "${YELLOW}Generating Protocol Buffers code...${NC}"

    if [ ! -d "api/proto" ]; then
        echo -e "${YELLOW}  No proto files found in api/proto, skipping...${NC}"
        return
    fi

    # Find all .proto files
    proto_files=$(find api/proto -name "*.proto")

    if [ -z "$proto_files" ]; then
        echo -e "${YELLOW}  No .proto files found, skipping...${NC}"
        return
    fi

    for proto_file in $proto_files; do
        echo -e "${BLUE}  Processing: $proto_file${NC}"

        # Generate Go code
        protoc \
            --go_out=. \
            --go_opt=paths=source_relative \
            --go-grpc_out=. \
            --go-grpc_opt=paths=source_relative \
            "$proto_file"
    done

    echo -e "${GREEN}✓ Protocol Buffers code generated${NC}"
    echo ""
}

# Generate GraphQL code
generate_graphql() {
    echo -e "${YELLOW}Generating GraphQL code...${NC}"

    if [ ! -f "api/graphql/gqlgen.yml" ]; then
        echo -e "${YELLOW}  gqlgen.yml not found, skipping...${NC}"
        return
    fi

    cd api/graphql
    gqlgen generate
    cd "$PROJECT_ROOT"

    echo -e "${GREEN}✓ GraphQL code generated${NC}"
    echo ""
}

# Generate mocks for testing
generate_mocks() {
    echo -e "${YELLOW}Generating mocks...${NC}"

    # Create mocks directory if it doesn't exist
    mkdir -p tests/mocks

    # Generate mocks for repository interfaces
    echo -e "${BLUE}  Generating repository mocks...${NC}"

    mockgen \
        -source=internal/domain/repository/user_repository.go \
        -destination=tests/mocks/mock_user_repository.go \
        -package=mocks \
        || echo -e "${YELLOW}  Warning: Could not generate user repository mock${NC}"

    mockgen \
        -source=internal/domain/repository/task_repository.go \
        -destination=tests/mocks/mock_task_repository.go \
        -package=mocks \
        || echo -e "${YELLOW}  Warning: Could not generate task repository mock${NC}"

    mockgen \
        -source=internal/domain/repository/attachment_repository.go \
        -destination=tests/mocks/mock_attachment_repository.go \
        -package=mocks \
        || echo -e "${YELLOW}  Warning: Could not generate attachment repository mock${NC}"

    mockgen \
        -source=internal/domain/repository/file_storage.go \
        -destination=tests/mocks/mock_file_storage.go \
        -package=mocks \
        || echo -e "${YELLOW}  Warning: Could not generate file storage mock${NC}"

    echo -e "${GREEN}✓ Mocks generated${NC}"
    echo ""
}

# Format generated code
format_code() {
    echo -e "${YELLOW}Formatting generated code...${NC}"

    go fmt ./...

    echo -e "${GREEN}✓ Code formatted${NC}"
    echo ""
}

# Tidy dependencies
tidy_dependencies() {
    echo -e "${YELLOW}Tidying dependencies...${NC}"

    go mod tidy

    echo -e "${GREEN}✓ Dependencies tidied${NC}"
    echo ""
}

# Main execution
main() {
    check_tools
    generate_proto
    generate_graphql
    generate_mocks
    format_code
    tidy_dependencies

    echo -e "${GREEN}=================================================${NC}"
    echo -e "${GREEN}  Code generation completed successfully!${NC}"
    echo -e "${GREEN}=================================================${NC}"
}

# Run main function
main "$@"
