package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPhase8DocumentationExists verifies all Phase 8 documentation files exist
func TestPhase8DocumentationExists(t *testing.T) {
	projectRoot := findProjectRoot(t)

	requiredDocs := map[string]string{
		"architecture.md":  filepath.Join(projectRoot, "docs", "architecture.md"),
		"api-rest.md":      filepath.Join(projectRoot, "docs", "api-rest.md"),
		"api-grpc.md":      filepath.Join(projectRoot, "docs", "api-grpc.md"),
		"development.md":   filepath.Join(projectRoot, "docs", "development.md"),
		"observability.md": filepath.Join(projectRoot, "docs", "observability.md"),
	}

	for name, path := range requiredDocs {
		t.Run(name, func(t *testing.T) {
			info, err := os.Stat(path)
			require.NoError(t, err, "Documentation file should exist: %s", name)
			assert.False(t, info.IsDir(), "%s should be a file, not a directory", name)
			assert.Greater(t, info.Size(), int64(1000), "%s should have substantial content (>1KB)", name)
		})
	}
}

// TestArchitectureDocumentationStructure validates architecture.md structure
func TestArchitectureDocumentationStructure(t *testing.T) {
	projectRoot := findProjectRoot(t)

	archDocPath := filepath.Join(projectRoot, "docs", "architecture.md")
	content, err := os.ReadFile(archDocPath)
	require.NoError(t, err, "Should be able to read architecture.md")

	contentStr := string(content)

	// Required sections in architecture documentation
	requiredSections := []string{
		"Clean Architecture",
		"Domain Layer",
		"Application Layer",
		"Adapter Layer",
		"Infrastructure Layer",
		"Dependency Flow",
	}

	for _, section := range requiredSections {
		assert.Contains(t, contentStr, section,
			"architecture.md should document %s", section)
	}
}

// TestAPIRestDocumentationCompleteness validates REST API documentation
func TestAPIRestDocumentationCompleteness(t *testing.T) {
	projectRoot := findProjectRoot(t)

	restDocPath := filepath.Join(projectRoot, "docs", "api-rest.md")
	content, err := os.ReadFile(restDocPath)
	require.NoError(t, err, "Should be able to read api-rest.md")

	contentStr := string(content)

	// Required REST endpoints
	requiredEndpoints := []string{
		"POST /auth/register",
		"POST /auth/login",
		"GET /users",
		"POST /tasks",
		"GET /tasks",
		"PUT /tasks",  // Documentation uses PUT for updates
		"DELETE /tasks",
		"POST /tasks/{id}/attachments",  // Attachment upload is under tasks
	}

	for _, endpoint := range requiredEndpoints {
		assert.Contains(t, contentStr, endpoint,
			"api-rest.md should document endpoint: %s", endpoint)
	}

	// Should include example requests
	assert.Contains(t, contentStr, "curl",
		"REST API docs should include curl examples")
	assert.Contains(t, contentStr, "Authorization",
		"REST API docs should explain authentication")
}

// TestGRPCDocumentationCompleteness validates gRPC API documentation
func TestGRPCDocumentationCompleteness(t *testing.T) {
	projectRoot := findProjectRoot(t)

	grpcDocPath := filepath.Join(projectRoot, "docs", "api-grpc.md")
	content, err := os.ReadFile(grpcDocPath)
	require.NoError(t, err, "Should be able to read api-grpc.md")

	contentStr := string(content)

	// Required gRPC services
	requiredServices := []string{
		"TaskService",
		"UserService",
		"HealthService",
	}

	for _, service := range requiredServices {
		assert.Contains(t, contentStr, service,
			"api-grpc.md should document service: %s", service)
	}

	// Should include grpcurl examples
	assert.Contains(t, contentStr, "grpcurl",
		"gRPC API docs should include grpcurl examples")
	assert.Contains(t, contentStr, "proto",
		"gRPC API docs should reference Protocol Buffers")
}

// TestDevelopmentDocumentationCompleteness validates development guide
func TestDevelopmentDocumentationCompleteness(t *testing.T) {
	projectRoot := findProjectRoot(t)

	devDocPath := filepath.Join(projectRoot, "docs", "development.md")
	content, err := os.ReadFile(devDocPath)
	require.NoError(t, err, "Should be able to read development.md")

	contentStr := string(content)

	// Required development topics (case-insensitive)
	requiredTopics := []string{
		"Setup",
		"Running",
		"Testing",
		"Docker",
		"make",  // Look for "make" commands, not necessarily "Makefile" heading
	}

	contentLower := strings.ToLower(contentStr)
	for _, topic := range requiredTopics {
		assert.True(t,
			strings.Contains(contentLower, strings.ToLower(topic)),
			"development.md should cover topic: %s", topic)
	}
}

// TestObservabilityDocumentationCompleteness validates observability documentation
func TestObservabilityDocumentationCompleteness(t *testing.T) {
	projectRoot := findProjectRoot(t)

	obsDocPath := filepath.Join(projectRoot, "docs", "observability.md")
	content, err := os.ReadFile(obsDocPath)
	require.NoError(t, err, "Should be able to read observability.md")

	contentStr := string(content)

	// Required observability topics
	requiredTopics := []string{
		"Logging",
		"Metrics",
		"Tracing",
		"Prometheus",
		"OpenTelemetry",
	}

	for _, topic := range requiredTopics {
		assert.Contains(t, contentStr, topic,
			"observability.md should document: %s", topic)
	}
}

// TestDocumentationNoPlaceholders ensures no TODO or placeholder text remains
func TestDocumentationNoPlaceholders(t *testing.T) {
	projectRoot := findProjectRoot(t)

	docsDir := filepath.Join(projectRoot, "docs")
	docs, err := os.ReadDir(docsDir)
	require.NoError(t, err, "Should be able to read docs directory")

	placeholders := []string{"TODO", "FIXME", "XXX", "PLACEHOLDER", "TBD"}

	for _, doc := range docs {
		if !strings.HasSuffix(doc.Name(), ".md") {
			continue // Skip non-markdown files
		}

		t.Run(doc.Name(), func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(docsDir, doc.Name()))
			require.NoError(t, err)

			contentStr := string(content)
			for _, placeholder := range placeholders {
				assert.NotContains(t, contentStr, placeholder,
					"%s should not contain placeholder: %s", doc.Name(), placeholder)
			}
		})
	}
}
