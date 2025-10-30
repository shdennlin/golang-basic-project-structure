#!/usr/bin/env bash

# Seed Data Script for Task Management Application
# Populates database with example users, tasks, and attachments
# Supports: PostgreSQL, MongoDB, SQLite
# Usage: ./scripts/seed.sh [postgres|mongodb|sqlite] [--clean]

set -euo pipefail

# ============================================================================
# Configuration
# ============================================================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Default values
DB_TYPE="${1:-postgres}"
CLEAN_MODE=false
API_BASE_URL="${API_BASE_URL:-http://localhost:8080}"
API_V1="${API_BASE_URL}/api/v1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# ============================================================================
# Helper Functions
# ============================================================================

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1" >&2
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1" >&2
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1" >&2
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

check_dependencies() {
    log_info "Checking dependencies..."

    if ! command -v curl &> /dev/null; then
        log_error "curl is required but not installed"
        exit 1
    fi

    if ! command -v jq &> /dev/null; then
        log_warning "jq is not installed - JSON parsing will be limited"
    fi

    log_success "Dependencies check passed"
}

wait_for_api() {
    log_info "Waiting for API to be ready..."

    local max_attempts=30
    local attempt=1

    while [ $attempt -le $max_attempts ]; do
        if curl -s "${API_BASE_URL}/health" > /dev/null 2>&1; then
            log_success "API is ready!"
            return 0
        fi

        echo -n "."
        sleep 2
        attempt=$((attempt + 1))
    done

    log_error "API did not become ready within ${max_attempts} attempts"
    log_error "Make sure the API server is running: docker compose up -d"
    exit 1
}

cleanup_data() {
    log_warning "Cleaning up existing data..."

    case "$DB_TYPE" in
        postgres)
            log_info "Cleaning PostgreSQL database..."
            docker compose exec -T postgres psql -U postgres -d taskdb << 'EOF'
                TRUNCATE TABLE attachments CASCADE;
                TRUNCATE TABLE tasks CASCADE;
                TRUNCATE TABLE users CASCADE;
EOF
            ;;
        mongodb)
            log_info "Cleaning MongoDB database..."
            docker compose exec -T mongodb mongosh --quiet taskdb --eval '
                db.tasks.deleteMany({});
                db.users.deleteMany({});
                print("Database cleaned");
            '
            ;;
        sqlite)
            log_warning "SQLite cleanup not implemented (database file would need to be recreated)"
            ;;
    esac

    log_success "Database cleaned"
}

# ============================================================================
# User Creation
# ============================================================================

create_user() {
    local email="$1"
    local name="$2"
    local password="$3"

    log_info "Creating user: $name ($email)"

    local response
    response=$(curl -s -X POST "${API_V1}/auth/register" \
        -H "Content-Type: application/json" \
        -d "{
            \"email\": \"$email\",
            \"name\": \"$name\",
            \"password\": \"$password\"
        }")

    if command -v jq &> /dev/null; then
        local user_id=$(echo "$response" | jq -r '.user.id // empty')
        local token=$(echo "$response" | jq -r '.token // empty')

        if [ -n "$user_id" ] && [ -n "$token" ]; then
            log_success "Created user: $name (ID: $user_id)"
            echo "$token"
            return 0
        else
            log_error "Failed to create user: $name"
            echo "$response" >&2
            return 1
        fi
    else
        # Without jq, just check for success
        if echo "$response" | grep -q "\"id\""; then
            log_success "Created user: $name"
            # Extract token manually (less reliable)
            local token=$(echo "$response" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
            echo "$token"
            return 0
        else
            log_error "Failed to create user: $name"
            echo "$response" >&2
            return 1
        fi
    fi
}

# ============================================================================
# Task Creation
# ============================================================================

create_task() {
    local token="$1"
    local title="$2"
    local description="$3"
    local priority="$4"
    local due_date="${5:-}"

    log_info "Creating task: $title"

    local due_date_json=""
    if [ -n "$due_date" ]; then
        due_date_json=",\"due_date\":\"$due_date\""
    fi

    local response
    response=$(curl -s -X POST "${API_V1}/tasks" \
        -H "Authorization: Bearer $token" \
        -H "Content-Type: application/json" \
        -d "{\"title\":\"$title\",\"description\":\"$description\",\"priority\":\"$priority\"$due_date_json}")

    if command -v jq &> /dev/null; then
        # Check if response is valid JSON first
        if ! echo "$response" | jq empty 2>/dev/null; then
            log_error "Failed to create task: $title"
            echo "$response" >&2
            return 1
        fi

        local task_id=$(echo "$response" | jq -r '.id // empty')
        local error_msg=$(echo "$response" | jq -r '.error // empty')

        if [ -n "$error_msg" ]; then
            log_error "Failed to create task: $title - $error_msg"
            echo "$response" >&2
            return 1
        elif [ -n "$task_id" ]; then
            log_success "Created task: $title (ID: $task_id)"
            echo "$task_id"
            return 0
        else
            log_error "Failed to create task: $title"
            echo "$response" >&2
            return 1
        fi
    else
        if echo "$response" | grep -q "\"id\""; then
            log_success "Created task: $title"
            local task_id=$(echo "$response" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -n1)
            echo "$task_id"
            return 0
        else
            log_error "Failed to create task: $title"
            echo "$response" >&2
            return 1
        fi
    fi
}

# ============================================================================
# Seed Data
# ============================================================================

seed_users() {
    log_info "=== Seeding Users ==="

    # User 1: Admin user
    USER1_TOKEN=$(create_user \
        "admin@example.com" \
        "Admin User" \
        "Admin123!")

    # User 2: Regular user
    USER2_TOKEN=$(create_user \
        "john.doe@example.com" \
        "John Doe" \
        "JohnDoe123!")

    # User 3: Another regular user
    USER3_TOKEN=$(create_user \
        "jane.smith@example.com" \
        "Jane Smith" \
        "JaneSmith123!")

    log_success "Created 3 users"
    echo ""
}

seed_tasks() {
    log_info "=== Seeding Tasks ==="

    # Calculate due dates
    local tomorrow=$(date -u -v+1d +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -d "+1 day" +"%Y-%m-%dT%H:%M:%SZ")
    local next_week=$(date -u -v+7d +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -d "+7 days" +"%Y-%m-%dT%H:%M:%SZ")
    local next_month=$(date -u -v+1m +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -d "+1 month" +"%Y-%m-%dT%H:%M:%SZ")

    # Tasks for User 1 (Admin)
    log_info "Creating tasks for Admin User..."

    create_task "$USER1_TOKEN" \
        "Review project architecture" \
        "Complete review of the Clean Architecture implementation and provide feedback" \
        "HIGH" \
        "$tomorrow"

    create_task "$USER1_TOKEN" \
        "Update documentation" \
        "Update README and API documentation with latest changes" \
        "MEDIUM" \
        "$next_week"

    create_task "$USER1_TOKEN" \
        "Security audit" \
        "Perform security audit of authentication and authorization mechanisms" \
        "URGENT" \
        "$tomorrow"

    # Tasks for User 2 (John Doe)
    log_info "Creating tasks for John Doe..."

    create_task "$USER2_TOKEN" \
        "Implement user profile page" \
        "Create user profile page with ability to update name and email" \
        "MEDIUM" \
        "$next_week"

    create_task "$USER2_TOKEN" \
        "Write unit tests for services" \
        "Add comprehensive unit tests for UserService and TaskService" \
        "HIGH" \
        "$next_week"

    create_task "$USER2_TOKEN" \
        "Fix CORS issue" \
        "Configure CORS middleware to allow frontend origin" \
        "HIGH"

    create_task "$USER2_TOKEN" \
        "Research caching strategy" \
        "Investigate Redis integration for caching frequently accessed data" \
        "LOW" \
        "$next_month"

    create_task "$USER2_TOKEN" \
        "Optimize database queries" \
        "Add indexes and optimize N+1 query problems" \
        "MEDIUM"

    # Tasks for User 3 (Jane Smith)
    log_info "Creating tasks for Jane Smith..."

    create_task "$USER3_TOKEN" \
        "Design new landing page" \
        "Create mockups for the new landing page design" \
        "MEDIUM" \
        "$next_week"

    create_task "$USER3_TOKEN" \
        "Implement dark mode" \
        "Add dark mode support to the application" \
        "LOW" \
        "$next_month"

    create_task "$USER3_TOKEN" \
        "Setup CI/CD pipeline" \
        "Configure GitHub Actions for automated testing and deployment" \
        "HIGH" \
        "$tomorrow"

    create_task "$USER3_TOKEN" \
        "Migrate to new API version" \
        "Update all endpoints to use /api/v2" \
        "URGENT" \
        "$tomorrow"

    create_task "$USER3_TOKEN" \
        "Create user guide" \
        "Write comprehensive user guide with screenshots" \
        "MEDIUM"

    create_task "$USER3_TOKEN" \
        "Performance testing" \
        "Run load tests and identify bottlenecks" \
        "LOW" \
        "$next_month"

    create_task "$USER3_TOKEN" \
        "Refactor authentication flow" \
        "Simplify the authentication flow and improve error handling" \
        "MEDIUM"

    log_success "Created 15 tasks across 3 users"
    echo ""
}

print_summary() {
    log_info "=== Seed Data Summary ==="
    echo ""
    echo "Database Type: $DB_TYPE"
    echo ""
    echo "Created Users:"
    echo "  1. admin@example.com (Admin User) - Password: Admin123!"
    echo "  2. john.doe@example.com (John Doe) - Password: JohnDoe123!"
    echo "  3. jane.smith@example.com (Jane Smith) - Password: JaneSmith123!"
    echo ""
    echo "Created Tasks:"
    echo "  - Total: 15 tasks"
    echo "  - Admin User: 3 tasks (1 URGENT, 1 HIGH, 1 MEDIUM)"
    echo "  - John Doe: 5 tasks (2 HIGH, 2 MEDIUM, 1 LOW)"
    echo "  - Jane Smith: 7 tasks (1 URGENT, 2 HIGH, 3 MEDIUM, 1 LOW)"
    echo ""
    echo "Task Priority Distribution:"
    echo "  - URGENT: 2 tasks"
    echo "  - HIGH: 5 tasks"
    echo "  - MEDIUM: 6 tasks"
    echo "  - LOW: 2 tasks"
    echo ""
    echo "Note: All tasks are created with PENDING status by default"
    echo ""
    log_success "Database seeded successfully!"
    echo ""
    echo "Next steps:"
    echo "  - Login with any of the above credentials"
    echo "  - Access REST API: ${API_V1}/tasks"
    echo "  - Access gRPC API: localhost:9090"
    echo "  - View health: ${API_BASE_URL}/health"
    echo ""
}

# ============================================================================
# Main Script
# ============================================================================

main() {
    echo ""
    log_info "=== Task Management System - Seed Data Script ==="
    echo ""

    # Validate database type
    case "$DB_TYPE" in
        postgres|postgresql)
            DB_TYPE="postgres"
            log_info "Target database: PostgreSQL"
            ;;
        mongodb|mongo)
            DB_TYPE="mongodb"
            log_info "Target database: MongoDB"
            ;;
        sqlite)
            DB_TYPE="sqlite"
            log_info "Target database: SQLite"
            ;;
        *)
            log_error "Invalid database type: $DB_TYPE"
            echo "Usage: $0 [postgres|mongodb|sqlite] [--clean]"
            exit 1
            ;;
    esac

    # Check for clean flag
    if [ "${2:-}" = "--clean" ]; then
        CLEAN_MODE=true
        log_warning "Clean mode enabled - existing data will be removed"
    fi

    echo ""

    # Check dependencies
    check_dependencies
    echo ""

    # Wait for API
    wait_for_api
    echo ""

    # Clean existing data if requested
    if [ "$CLEAN_MODE" = true ]; then
        cleanup_data
        echo ""
    fi

    # Seed data
    seed_users
    seed_tasks

    # Print summary
    print_summary
}

# Handle script arguments
if [ "${1:-}" = "-h" ] || [ "${1:-}" = "--help" ]; then
    echo "Seed Data Script for Task Management Application"
    echo ""
    echo "Usage: $0 [DATABASE_TYPE] [OPTIONS]"
    echo ""
    echo "DATABASE_TYPE:"
    echo "  postgres   Use PostgreSQL database (default)"
    echo "  mongodb    Use MongoDB database"
    echo "  sqlite     Use SQLite database"
    echo ""
    echo "OPTIONS:"
    echo "  --clean    Remove existing data before seeding"
    echo "  -h, --help Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 postgres          # Seed PostgreSQL (append to existing data)"
    echo "  $0 mongodb --clean   # Seed MongoDB (clean first)"
    echo "  $0 sqlite            # Seed SQLite"
    echo ""
    echo "Environment Variables:"
    echo "  API_BASE_URL   Base URL for API (default: http://localhost:8080)"
    echo ""
    exit 0
fi

# Run main function
main "$@"
