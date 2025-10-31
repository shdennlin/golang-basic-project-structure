package integration

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/rest"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/config"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
	"github.com/shdennlin/golang-basic-project-structure/pkg/logger"
)

// TestOpenAPISpecExists verifies the OpenAPI spec file exists
func TestOpenAPISpecExists(t *testing.T) {
	projectRoot := findProjectRoot(t)

	specPath := filepath.Join(projectRoot, "api", "openapi", "openapi.yaml")
	info, err := os.Stat(specPath)
	require.NoError(t, err, "OpenAPI spec should exist at api/openapi/openapi.yaml")
	assert.False(t, info.IsDir())
	assert.Greater(t, info.Size(), int64(5000), "OpenAPI spec should have substantial content (>5KB)")
}

// TestOpenAPISpecValidStructure validates OpenAPI 3.0 structure
func TestOpenAPISpecValidStructure(t *testing.T) {
	projectRoot := findProjectRoot(t)

	specPath := filepath.Join(projectRoot, "api", "openapi", "openapi.yaml")
	content, err := os.ReadFile(specPath)
	require.NoError(t, err)

	var spec map[string]interface{}
	err = yaml.Unmarshal(content, &spec)
	require.NoError(t, err, "OpenAPI spec should be valid YAML")

	// Verify OpenAPI version
	openapi, ok := spec["openapi"].(string)
	require.True(t, ok, "openapi field should exist")
	assert.True(t, strings.HasPrefix(openapi, "3.0"), "Should be OpenAPI 3.0.x")

	// Verify info section
	info, ok := spec["info"].(map[string]interface{})
	require.True(t, ok, "info section should exist")
	assert.Contains(t, info, "title")
	assert.Contains(t, info, "version")
	assert.Contains(t, info, "description")

	// Verify paths section
	paths, ok := spec["paths"].(map[string]interface{})
	require.True(t, ok, "paths section should exist")
	assert.Greater(t, len(paths), 5, "Should have multiple API endpoints defined")

	// Verify components section
	components, ok := spec["components"].(map[string]interface{})
	require.True(t, ok, "components section should exist")
	assert.Contains(t, components, "schemas", "Should define response/request schemas")
}

// TestOpenAPISpecDefinesAllEndpoints validates all REST endpoints are documented
func TestOpenAPISpecDefinesAllEndpoints(t *testing.T) {
	projectRoot := findProjectRoot(t)

	specPath := filepath.Join(projectRoot, "api", "openapi", "openapi.yaml")
	content, err := os.ReadFile(specPath)
	require.NoError(t, err)

	var spec map[string]interface{}
	err = yaml.Unmarshal(content, &spec)
	require.NoError(t, err)

	paths, ok := spec["paths"].(map[string]interface{})
	require.True(t, ok)

	// Required endpoints per OpenAPI spec (SDD source of truth: api/openapi/openapi.yaml)
	requiredEndpoints := []string{
		"/health",
		"/ready",
		"/auth/register",
		"/auth/login",
		"/users/me",  // OpenAPI spec documents /users/me, not /users or /users/{id}
		"/tasks",
		"/tasks/{id}",
		"/tasks/{id}/attachments",  // OpenAPI uses {id} not {taskId}
		"/attachments/{id}",
	}

	for _, endpoint := range requiredEndpoints {
		assert.Contains(t, paths, endpoint,
			"OpenAPI spec should define endpoint: %s", endpoint)
	}
}

// TestOpenAPISpecDefinesSecuritySchemes validates authentication is documented
func TestOpenAPISpecDefinesSecuritySchemes(t *testing.T) {
	projectRoot := findProjectRoot(t)

	specPath := filepath.Join(projectRoot, "api", "openapi", "openapi.yaml")
	content, err := os.ReadFile(specPath)
	require.NoError(t, err)

	var spec map[string]interface{}
	err = yaml.Unmarshal(content, &spec)
	require.NoError(t, err)

	components, ok := spec["components"].(map[string]interface{})
	require.True(t, ok)

	securitySchemes, ok := components["securitySchemes"].(map[string]interface{})
	require.True(t, ok, "Should define security schemes")

	// Should have Bearer JWT authentication (OpenAPI spec uses lowercase "bearerAuth")
	assert.Contains(t, securitySchemes, "bearerAuth",
		"Should define bearerAuth security scheme")
}

// TestSwaggerUIEndpointAccessible validates /swagger/ endpoint serves UI
func TestSwaggerUIEndpointAccessible(t *testing.T) {
	// Skip in short mode as it requires server setup
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Setup test server
	appLogger := logger.New("error", "json")
	zerologLogger := appLogger.GetZerolog()
	zerologLoggerPtr := &zerologLogger

	cfg := &config.Config{
		Server: config.ServerConfig{
			REST: config.RESTConfig{Enabled: true},
		},
		Database: config.DatabaseConfig{
			Type: "sqlite",  // Use SQLite for testing (no external dependencies)
			SQLite: config.SQLiteConfig{
				Path: ":memory:",  // In-memory SQLite database
			},
		},
		Storage: config.StorageConfig{
			Type: "local",  // Use local storage for testing
			Local: config.LocalConfig{
				BasePath: t.TempDir(),  // Use test temp directory
			},
		},
	}

	container, err := di.NewContainer(cfg, zerologLoggerPtr, appLogger)
	require.NoError(t, err, "Should be able to create DI container")
	router := rest.NewRouter(container, zerologLoggerPtr)

	// Create test request
	req := httptest.NewRequest(http.MethodGet, "/swagger/", nil)
	w := httptest.NewRecorder()

	// Execute request
	router.ServeHTTP(w, req)

	// Verify response
	assert.Equal(t, http.StatusOK, w.Code, "Swagger UI should be accessible")
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html",
		"Swagger UI should return HTML")

	body := w.Body.String()
	assert.Contains(t, body, "Swagger UI", "Response should contain Swagger UI")
	assert.Contains(t, body, "SwaggerUIBundle", "Response should contain Swagger UI JavaScript")
	assert.Contains(t, body, "/swagger/openapi.yaml",
		"Swagger UI should load from OpenAPI spec endpoint")
}

// TestOpenAPISpecEndpointAccessible validates /swagger/openapi.yaml endpoint
func TestOpenAPISpecEndpointAccessible(t *testing.T) {
	// Skip in short mode as it requires server setup
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Setup test server
	appLogger := logger.New("error", "json")
	zerologLogger := appLogger.GetZerolog()
	zerologLoggerPtr := &zerologLogger

	cfg := &config.Config{
		Server: config.ServerConfig{
			REST: config.RESTConfig{Enabled: true},
		},
		Database: config.DatabaseConfig{
			Type: "sqlite",  // Use SQLite for testing (no external dependencies)
			SQLite: config.SQLiteConfig{
				Path: ":memory:",  // In-memory SQLite database
			},
		},
		Storage: config.StorageConfig{
			Type: "local",  // Use local storage for testing
			Local: config.LocalConfig{
				BasePath: t.TempDir(),  // Use test temp directory
			},
		},
	}

	container, err := di.NewContainer(cfg, zerologLoggerPtr, appLogger)
	require.NoError(t, err, "Should be able to create DI container")
	router := rest.NewRouter(container, zerologLoggerPtr)

	// Create test request
	req := httptest.NewRequest(http.MethodGet, "/swagger/openapi.yaml", nil)
	w := httptest.NewRecorder()

	// Execute request
	router.ServeHTTP(w, req)

	// Verify response
	assert.Equal(t, http.StatusOK, w.Code, "OpenAPI spec endpoint should be accessible")
	assert.Contains(t, w.Header().Get("Content-Type"), "yaml",
		"OpenAPI spec should return YAML content type")

	body := w.Body.String()
	assert.Contains(t, body, "openapi: 3.0", "Response should be OpenAPI 3.0 spec")
	assert.Contains(t, body, "paths:", "Response should contain API paths")
	assert.Contains(t, body, "components:", "Response should contain components")
}

// TestOpenAPISpecCORSEnabled validates CORS headers for spec endpoint
func TestOpenAPISpecCORSEnabled(t *testing.T) {
	// Skip in short mode as it requires server setup
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Setup test server
	appLogger := logger.New("error", "json")
	zerologLogger := appLogger.GetZerolog()
	zerologLoggerPtr := &zerologLogger

	cfg := &config.Config{
		Server: config.ServerConfig{
			REST: config.RESTConfig{Enabled: true},
		},
		Database: config.DatabaseConfig{
			Type: "sqlite",  // Use SQLite for testing (no external dependencies)
			SQLite: config.SQLiteConfig{
				Path: ":memory:",  // In-memory SQLite database
			},
		},
		Storage: config.StorageConfig{
			Type: "local",  // Use local storage for testing
			Local: config.LocalConfig{
				BasePath: t.TempDir(),  // Use test temp directory
			},
		},
	}

	container, err := di.NewContainer(cfg, zerologLoggerPtr, appLogger)
	require.NoError(t, err, "Should be able to create DI container")
	router := rest.NewRouter(container, zerologLoggerPtr)

	// Create test request with Origin header
	req := httptest.NewRequest(http.MethodGet, "/swagger/openapi.yaml", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()

	// Execute request
	router.ServeHTTP(w, req)

	// Verify CORS header is present
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Origin"), "*",
		"OpenAPI spec endpoint should have CORS enabled for Swagger UI access")
}

// TestSDDWorkflowAlignment validates Spec-Driven Development alignment
func TestSDDWorkflowAlignment(t *testing.T) {
	projectRoot := findProjectRoot(t)

	// Verify OpenAPI spec exists (source of truth)
	specPath := filepath.Join(projectRoot, "api", "openapi", "openapi.yaml")
	_, err := os.Stat(specPath)
	require.NoError(t, err, "OpenAPI spec should exist as source of truth")

	// Verify NO swaggo generated files exist
	swaggoFiles := []string{
		filepath.Join(projectRoot, "docs", "docs.go"),
		filepath.Join(projectRoot, "docs", "swagger.json"),
		filepath.Join(projectRoot, "docs", "swagger.yaml"),
	}

	for _, file := range swaggoFiles {
		_, err := os.Stat(file)
		assert.True(t, os.IsNotExist(err),
			"Swaggo generated file should NOT exist (SDD workflow): %s", file)
	}

	// Verify main.go has NO swaggo annotations
	mainGoPath := filepath.Join(projectRoot, "cmd", "api", "main.go")
	content, err := os.ReadFile(mainGoPath)
	require.NoError(t, err)

	contentStr := string(content)
	swaggoAnnotations := []string{"@title", "@version", "@description", "@host", "@BasePath"}
	for _, annotation := range swaggoAnnotations {
		assert.NotContains(t, contentStr, annotation,
			"main.go should NOT contain swaggo annotation (SDD workflow): %s", annotation)
	}

	// Verify router.go uses static file serving
	routerPath := filepath.Join(projectRoot, "internal", "adapter", "api", "rest", "router.go")
	routerContent, err := os.ReadFile(routerPath)
	require.NoError(t, err)

	routerStr := string(routerContent)
	assert.Contains(t, routerStr, "serveOpenAPISpec",
		"Router should use static OpenAPI spec serving function")
	assert.Contains(t, routerStr, "serveSwaggerUI",
		"Router should use custom Swagger UI serving function")
	assert.Contains(t, routerStr, "SDD",
		"Router should document Spec-Driven Development approach")
}
