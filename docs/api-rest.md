# REST API Documentation

## Overview

The Task Management REST API provides a complete HTTP interface for managing users, tasks, and attachments. Built with Chi Router v5, the API follows RESTful design principles and includes JWT authentication, pagination, filtering, and comprehensive error handling.

**Base URL**: `http://localhost:8080/api/v1`

**API Version**: 1.0.0

**License**: MIT

---

## Table of Contents

- [Authentication](#authentication)
- [Common Patterns](#common-patterns)
- [Endpoints](#endpoints)
  - [Health & Readiness](#health--readiness)
  - [Authentication](#authentication-endpoints)
  - [Users](#users)
  - [Tasks](#tasks)
  - [Attachments](#attachments)
- [Error Handling](#error-handling)
- [Rate Limiting](#rate-limiting)
- [Examples](#examples)

---

## Authentication

### JWT Bearer Authentication

Most endpoints require authentication via JWT (JSON Web Token) sent in the `Authorization` header.

**Header Format**:
```
Authorization: Bearer <your_jwt_token>
```

**Obtaining a Token**:
1. Register a new user via `POST /auth/register`
2. Login with credentials via `POST /auth/login`
3. Use the returned `token` in subsequent requests

**Token Expiry**:
- Access tokens expire after 24 hours by default
- Refresh your token by logging in again

**Example**:
```bash
curl -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  http://localhost:8080/api/v1/users/me
```

---

## Common Patterns

### Pagination

List endpoints support pagination via query parameters:

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `offset` | integer | 0 | Number of items to skip |
| `limit` | integer | 20 | Maximum items to return (max: 100) |

**Example**:
```bash
GET /api/v1/tasks?offset=20&limit=10
```

**Response**:
```json
{
  "tasks": [...],
  "total": 45,
  "offset": 20,
  "limit": 10
}
```

### Filtering

Tasks can be filtered by status and priority:

| Parameter | Type | Values |
|-----------|------|--------|
| `status` | string | `PENDING`, `IN_PROGRESS`, `COMPLETED`, `CANCELLED` |
| `priority` | string | `LOW`, `MEDIUM`, `HIGH`, `URGENT` |

**Example**:
```bash
GET /api/v1/tasks?status=IN_PROGRESS&priority=HIGH
```

### Date/Time Format

All timestamps use **ISO 8601 format** with UTC timezone:

```
2025-10-30T14:30:00Z
```

---

## Endpoints

### Health & Readiness

#### Health Check

Check if the API server is running.

**Endpoint**: `GET /health`

**Authentication**: None

**Response**: `200 OK`
```json
{
  "status": "healthy",
  "timestamp": "2025-10-30T14:30:00Z"
}
```

---

#### Readiness Check

Check if the API is ready to accept requests (database + storage healthy).

**Endpoint**: `GET /ready`

**Authentication**: None

**Response**: `200 OK`
```json
{
  "status": "ready",
  "checks": {
    "database": "ok",
    "storage": "ok"
  }
}
```

---

### Authentication Endpoints

#### Register User

Create a new user account.

**Endpoint**: `POST /auth/register`

**Authentication**: None

**Request Body**:
```json
{
  "email": "user@example.com",
  "name": "John Doe",
  "password": "SecurePass123!"
}
```

**Validation**:
- `email`: Valid email format (required)
- `name`: 2-100 characters (required)
- `password`: Minimum 8 characters (required)

**Response**: `201 Created`
```json
{
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "name": "John Doe",
    "isActive": true,
    "createdAt": "2025-10-30T14:30:00Z",
    "updatedAt": "2025-10-30T14:30:00Z"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Error Responses**:
- `400 Bad Request`: Invalid input (email format, password too short, etc.)
- `409 Conflict`: Email already registered

**Example**:
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "name": "John Doe",
    "password": "SecurePass123!"
  }'
```

---

#### Login

Authenticate and receive JWT token.

**Endpoint**: `POST /auth/login`

**Authentication**: None

**Request Body**:
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response**: `200 OK`
```json
{
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "name": "John Doe",
    "isActive": true,
    "createdAt": "2025-10-30T14:30:00Z",
    "updatedAt": "2025-10-30T14:30:00Z"
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expiresAt": "2025-10-31T14:30:00Z"
}
```

**Error Responses**:
- `401 Unauthorized`: Invalid email or password

**Example**:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'
```

---

### Users

#### Get Current User

Retrieve the authenticated user's profile.

**Endpoint**: `GET /users/me`

**Authentication**: Required (Bearer token)

**Response**: `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "name": "John Doe",
  "isActive": true,
  "createdAt": "2025-10-30T14:30:00Z",
  "updatedAt": "2025-10-30T14:30:00Z"
}
```

**Error Responses**:
- `401 Unauthorized`: Missing or invalid token

**Example**:
```bash
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

#### Update Current User

Update the authenticated user's profile.

**Endpoint**: `PUT /users/me`

**Authentication**: Required (Bearer token)

**Request Body**:
```json
{
  "name": "Jane Doe",
  "email": "jane.doe@example.com"
}
```

**Validation**:
- `name`: 2-100 characters (optional)
- `email`: Valid email format (optional)

**Response**: `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "jane.doe@example.com",
  "name": "Jane Doe",
  "isActive": true,
  "createdAt": "2025-10-30T14:30:00Z",
  "updatedAt": "2025-10-30T15:00:00Z"
}
```

**Error Responses**:
- `400 Bad Request`: Invalid input
- `401 Unauthorized`: Missing or invalid token

**Example**:
```bash
curl -X PUT http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe"
  }'
```

---

### Tasks

#### List Tasks

List all tasks for the authenticated user with optional filtering and pagination.

**Endpoint**: `GET /tasks`

**Authentication**: Required (Bearer token)

**Query Parameters**:
| Parameter | Type | Values | Default |
|-----------|------|--------|---------|
| `status` | string | `PENDING`, `IN_PROGRESS`, `COMPLETED`, `CANCELLED` | - |
| `priority` | string | `LOW`, `MEDIUM`, `HIGH`, `URGENT` | - |
| `offset` | integer | 0+ | 0 |
| `limit` | integer | 1-100 | 20 |

**Response**: `200 OK`
```json
{
  "tasks": [
    {
      "id": "650e8400-e29b-41d4-a716-446655440000",
      "userId": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Complete project setup",
      "description": "Initialize the Go project template",
      "status": "IN_PROGRESS",
      "priority": "HIGH",
      "dueDate": "2025-11-01T00:00:00Z",
      "completedAt": null,
      "createdAt": "2025-10-30T14:30:00Z",
      "updatedAt": "2025-10-30T15:00:00Z"
    }
  ],
  "total": 15,
  "offset": 0,
  "limit": 20
}
```

**Example**:
```bash
# List all tasks
curl http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer YOUR_TOKEN"

# Filter by status and priority
curl "http://localhost:8080/api/v1/tasks?status=IN_PROGRESS&priority=HIGH" \
  -H "Authorization: Bearer YOUR_TOKEN"

# Pagination
curl "http://localhost:8080/api/v1/tasks?offset=10&limit=5" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

#### Create Task

Create a new task.

**Endpoint**: `POST /tasks`

**Authentication**: Required (Bearer token)

**Request Body**:
```json
{
  "title": "Complete project setup",
  "description": "Initialize the Go project template",
  "priority": "HIGH",
  "dueDate": "2025-11-01T00:00:00Z"
}
```

**Validation**:
- `title`: 1-200 characters (required)
- `description`: Max 5000 characters (optional)
- `priority`: `LOW`, `MEDIUM`, `HIGH`, `URGENT` (optional, default: `MEDIUM`)
- `dueDate`: ISO 8601 timestamp (optional)

**Response**: `201 Created`
```json
{
  "id": "650e8400-e29b-41d4-a716-446655440000",
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project setup",
  "description": "Initialize the Go project template",
  "status": "PENDING",
  "priority": "HIGH",
  "dueDate": "2025-11-01T00:00:00Z",
  "completedAt": null,
  "createdAt": "2025-10-30T14:30:00Z",
  "updatedAt": "2025-10-30T14:30:00Z"
}
```

**Error Responses**:
- `400 Bad Request`: Invalid input
- `401 Unauthorized`: Missing or invalid token

**Example**:
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project setup",
    "description": "Initialize the Go project template",
    "priority": "HIGH",
    "dueDate": "2025-11-01T00:00:00Z"
  }'
```

---

#### Get Task

Get a specific task by ID.

**Endpoint**: `GET /tasks/{id}`

**Authentication**: Required (Bearer token)

**Path Parameters**:
- `id`: Task UUID

**Response**: `200 OK`
```json
{
  "id": "650e8400-e29b-41d4-a716-446655440000",
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project setup",
  "description": "Initialize the Go project template",
  "status": "IN_PROGRESS",
  "priority": "HIGH",
  "dueDate": "2025-11-01T00:00:00Z",
  "completedAt": null,
  "createdAt": "2025-10-30T14:30:00Z",
  "updatedAt": "2025-10-30T15:00:00Z"
}
```

**Error Responses**:
- `401 Unauthorized`: Missing or invalid token
- `404 Not Found`: Task not found or doesn't belong to user

**Example**:
```bash
curl http://localhost:8080/api/v1/tasks/650e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

#### Update Task

Update an existing task (must be task owner).

**Endpoint**: `PUT /tasks/{id}`

**Authentication**: Required (Bearer token)

**Path Parameters**:
- `id`: Task UUID

**Request Body**:
```json
{
  "title": "Updated title",
  "description": "Updated description",
  "status": "COMPLETED",
  "priority": "MEDIUM",
  "dueDate": "2025-11-05T00:00:00Z"
}
```

**Validation**:
- `title`: 1-200 characters (optional)
- `description`: Max 5000 characters (optional)
- `status`: `PENDING`, `IN_PROGRESS`, `COMPLETED`, `CANCELLED` (optional)
- `priority`: `LOW`, `MEDIUM`, `HIGH`, `URGENT` (optional)
- `dueDate`: ISO 8601 timestamp or null (optional)

**Response**: `200 OK`
```json
{
  "id": "650e8400-e29b-41d4-a716-446655440000",
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Updated title",
  "description": "Updated description",
  "status": "COMPLETED",
  "priority": "MEDIUM",
  "dueDate": "2025-11-05T00:00:00Z",
  "completedAt": "2025-10-30T15:30:00Z",
  "createdAt": "2025-10-30T14:30:00Z",
  "updatedAt": "2025-10-30T15:30:00Z"
}
```

**Error Responses**:
- `400 Bad Request`: Invalid input
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: Not the task owner
- `404 Not Found`: Task not found

**Example**:
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/650e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "COMPLETED"
  }'
```

---

#### Delete Task

Delete a task (must be task owner).

**Endpoint**: `DELETE /tasks/{id}`

**Authentication**: Required (Bearer token)

**Path Parameters**:
- `id`: Task UUID

**Response**: `204 No Content`

**Error Responses**:
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: Not the task owner
- `404 Not Found`: Task not found

**Example**:
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/650e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

### Attachments

#### List Attachments

List all attachments for a specific task.

**Endpoint**: `GET /tasks/{id}/attachments`

**Authentication**: Required (Bearer token)

**Path Parameters**:
- `id`: Task UUID

**Response**: `200 OK`
```json
{
  "attachments": [
    {
      "id": "750e8400-e29b-41d4-a716-446655440000",
      "taskId": "650e8400-e29b-41d4-a716-446655440000",
      "fileName": "screenshot.png",
      "fileSize": 245789,
      "mimeType": "image/png",
      "uploadedBy": "550e8400-e29b-41d4-a716-446655440000",
      "createdAt": "2025-10-30T15:00:00Z"
    }
  ]
}
```

**Error Responses**:
- `401 Unauthorized`: Missing or invalid token
- `404 Not Found`: Task not found

**Example**:
```bash
curl http://localhost:8080/api/v1/tasks/650e8400-e29b-41d4-a716-446655440000/attachments \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

#### Upload Attachment

Upload a file attachment to a task.

**Endpoint**: `POST /tasks/{id}/attachments`

**Authentication**: Required (Bearer token)

**Path Parameters**:
- `id`: Task UUID

**Request**: `multipart/form-data`
- `file`: Binary file (required)

**Constraints**:
- Maximum file size: 10 MB
- Allowed types: Images (PNG, JPG, GIF), Documents (PDF, DOCX, TXT), Archives (ZIP)

**Response**: `201 Created`
```json
{
  "id": "750e8400-e29b-41d4-a716-446655440000",
  "taskId": "650e8400-e29b-41d4-a716-446655440000",
  "fileName": "screenshot.png",
  "fileSize": 245789,
  "mimeType": "image/png",
  "uploadedBy": "550e8400-e29b-41d4-a716-446655440000",
  "createdAt": "2025-10-30T15:00:00Z"
}
```

**Error Responses**:
- `400 Bad Request`: No file provided or invalid file type
- `401 Unauthorized`: Missing or invalid token
- `413 Payload Too Large`: File exceeds 10 MB limit

**Example**:
```bash
curl -X POST http://localhost:8080/api/v1/tasks/650e8400-e29b-41d4-a716-446655440000/attachments \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -F "file=@/path/to/screenshot.png"
```

---

#### Download Attachment

Get a presigned URL for downloading an attachment.

**Endpoint**: `GET /attachments/{id}`

**Authentication**: Required (Bearer token)

**Path Parameters**:
- `id`: Attachment UUID

**Response**: `200 OK`
```json
{
  "url": "https://storage.example.com/tasks/750e8400.../screenshot.png?signature=...",
  "expiresAt": "2025-10-30T16:00:00Z"
}
```

**Notes**:
- Presigned URL expires after 1 hour
- Use the `url` to download the file directly (no authentication required for presigned URL)

**Error Responses**:
- `401 Unauthorized`: Missing or invalid token
- `404 Not Found`: Attachment not found

**Example**:
```bash
# Get download URL
curl http://localhost:8080/api/v1/attachments/750e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_TOKEN"

# Download file using the presigned URL (no auth needed)
curl "https://storage.example.com/tasks/750e8400.../screenshot.png?signature=..." \
  -o screenshot.png
```

---

#### Delete Attachment

Delete an attachment (must be task owner or uploader).

**Endpoint**: `DELETE /attachments/{id}`

**Authentication**: Required (Bearer token)

**Path Parameters**:
- `id`: Attachment UUID

**Response**: `204 No Content`

**Error Responses**:
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: Not the task owner or uploader
- `404 Not Found`: Attachment not found

**Example**:
```bash
curl -X DELETE http://localhost:8080/api/v1/attachments/750e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## Error Handling

### Error Response Format

All error responses follow a consistent JSON structure:

```json
{
  "error": "Human-readable error message",
  "code": "ERROR_CODE",
  "details": {
    "field": "email",
    "message": "Invalid email format"
  }
}
```

### HTTP Status Codes

| Status Code | Meaning | Common Scenarios |
|-------------|---------|------------------|
| `200 OK` | Success | GET, PUT requests |
| `201 Created` | Resource created | POST requests |
| `204 No Content` | Success, no response body | DELETE requests |
| `400 Bad Request` | Invalid input | Validation errors |
| `401 Unauthorized` | Authentication required | Missing/invalid token |
| `403 Forbidden` | Insufficient permissions | Not resource owner |
| `404 Not Found` | Resource doesn't exist | Invalid ID |
| `409 Conflict` | Resource already exists | Duplicate email |
| `413 Payload Too Large` | Request too large | File upload exceeds limit |
| `500 Internal Server Error` | Server error | Unexpected failures |

### Error Codes

| Code | Description |
|------|-------------|
| `BAD_REQUEST` | Invalid input or malformed request |
| `UNAUTHORIZED` | Authentication required or token invalid |
| `FORBIDDEN` | Insufficient permissions |
| `NOT_FOUND` | Resource not found |
| `CONFLICT` | Resource already exists |
| `VALIDATION_ERROR` | Input validation failed |
| `INTERNAL_ERROR` | Unexpected server error |

---

## Rate Limiting

**Current Status**: Not implemented (planned for future release)

**Planned Limits**:
- **Authenticated Requests**: 100 requests per minute per user
- **Unauthenticated Requests**: 20 requests per minute per IP
- **File Uploads**: 10 uploads per minute per user

**Rate Limit Headers** (planned):
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1730304000
```

---

## Examples

### Complete User Journey

```bash
# 1. Register a new user
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@example.com",
    "name": "Demo User",
    "password": "DemoPass123!"
  }' | jq -r '.token')

echo "Registered and logged in! Token: $TOKEN"

# 2. Create a task
TASK_ID=$(curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Task",
    "description": "Testing the API",
    "priority": "HIGH"
  }' | jq -r '.id')

echo "Created task: $TASK_ID"

# 3. Upload an attachment
ATTACHMENT_ID=$(curl -s -X POST http://localhost:8080/api/v1/tasks/$TASK_ID/attachments \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@document.pdf" | jq -r '.id')

echo "Uploaded attachment: $ATTACHMENT_ID"

# 4. Update task status
curl -X PUT http://localhost:8080/api/v1/tasks/$TASK_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "COMPLETED"}'

echo "Task completed!"

# 5. List all tasks
curl http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer $TOKEN" | jq

# 6. Get download URL for attachment
curl http://localhost:8080/api/v1/attachments/$ATTACHMENT_ID \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## OpenAPI Specification

The complete OpenAPI 3.0 specification is available at:

**File**: `api/openapi/openapi.yaml`

**Swagger UI**: `http://localhost:8080/swagger/` (when server is running)

---

## Support

For issues, questions, or contributions:
- **Documentation**: See [README.md](../README.md)
- **Repository**: https://github.com/shdennlin/golang-basic-project-structure
- **Issues**: https://github.com/shdennlin/golang-basic-project-structure/issues

---

**Last Updated**: 2025-10-30 | **API Version**: 1.0.0
