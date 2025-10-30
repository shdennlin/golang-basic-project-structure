package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestKubernetesManifestsExist verifies all K8s manifests are present
func TestKubernetesManifestsExist(t *testing.T) {
	projectRoot := findProjectRoot(t)

	requiredManifests := map[string]string{
		"deployment.yaml": filepath.Join(projectRoot, "deployments", "kubernetes", "deployment.yaml"),
		"service.yaml":    filepath.Join(projectRoot, "deployments", "kubernetes", "service.yaml"),
		"configmap.yaml":  filepath.Join(projectRoot, "deployments", "kubernetes", "configmap.yaml"),
		"secret.yaml":     filepath.Join(projectRoot, "deployments", "kubernetes", "secret.yaml"),
	}

	for name, path := range requiredManifests {
		t.Run(name, func(t *testing.T) {
			info, err := os.Stat(path)
			require.NoError(t, err, "Kubernetes manifest should exist: %s", name)
			assert.False(t, info.IsDir())
			assert.Greater(t, info.Size(), int64(100), "%s should have content", name)
		})
	}
}

// TestKubernetesDeploymentValid validates deployment.yaml structure
func TestKubernetesDeploymentValid(t *testing.T) {
	projectRoot := findProjectRoot(t)

	deployPath := filepath.Join(projectRoot, "deployments", "kubernetes", "deployment.yaml")
	content, err := os.ReadFile(deployPath)
	require.NoError(t, err)

	var deployment map[string]interface{}
	err = yaml.Unmarshal(content, &deployment)
	require.NoError(t, err, "deployment.yaml should be valid YAML")

	// Verify basic Kubernetes structure
	assert.Equal(t, "apps/v1", deployment["apiVersion"])
	assert.Equal(t, "Deployment", deployment["kind"])

	// Verify metadata
	metadata, ok := deployment["metadata"].(map[string]interface{})
	require.True(t, ok, "metadata should exist")
	assert.Equal(t, "task-api", metadata["name"])

	// Verify spec exists
	spec, ok := deployment["spec"].(map[string]interface{})
	require.True(t, ok, "spec should exist")

	// Verify replicas
	replicas, ok := spec["replicas"].(int)
	require.True(t, ok, "replicas should be defined")
	assert.GreaterOrEqual(t, replicas, 1, "should have at least 1 replica")
}

// TestKubernetesServiceValid validates service.yaml structure
func TestKubernetesServiceValid(t *testing.T) {
	projectRoot := findProjectRoot(t)

	servicePath := filepath.Join(projectRoot, "deployments", "kubernetes", "service.yaml")
	content, err := os.ReadFile(servicePath)
	require.NoError(t, err)

	// Split multi-document YAML
	docs := strings.Split(string(content), "---")
	require.GreaterOrEqual(t, len(docs), 1, "service.yaml should have at least one service")

	for i, doc := range docs {
		doc = strings.TrimSpace(doc)
		if doc == "" {
			continue
		}

		t.Run(filepath.Join("service_document_", string(rune(i))), func(t *testing.T) {
			var service map[string]interface{}
			err := yaml.Unmarshal([]byte(doc), &service)
			require.NoError(t, err, "Service document %d should be valid YAML", i)

			if service["kind"] == "Service" {
				assert.Equal(t, "v1", service["apiVersion"])

				// Verify metadata
				metadata, ok := service["metadata"].(map[string]interface{})
				require.True(t, ok)
				assert.Contains(t, metadata["name"], "task-api")

				// Verify spec
				spec, ok := service["spec"].(map[string]interface{})
				require.True(t, ok)

				// Verify ports
				ports, ok := spec["ports"].([]interface{})
				require.True(t, ok, "Service should define ports")
				assert.GreaterOrEqual(t, len(ports), 1, "Service should have at least one port")
			}
		})
	}
}

// TestKubernetesConfigMapValid validates configmap.yaml
func TestKubernetesConfigMapValid(t *testing.T) {
	projectRoot := findProjectRoot(t)

	configMapPath := filepath.Join(projectRoot, "deployments", "kubernetes", "configmap.yaml")
	content, err := os.ReadFile(configMapPath)
	require.NoError(t, err)

	var configMap map[string]interface{}
	err = yaml.Unmarshal(content, &configMap)
	require.NoError(t, err, "configmap.yaml should be valid YAML")

	assert.Equal(t, "v1", configMap["apiVersion"])
	assert.Equal(t, "ConfigMap", configMap["kind"])

	// Verify data section exists
	data, ok := configMap["data"].(map[string]interface{})
	require.True(t, ok, "ConfigMap should have data section")
	assert.Greater(t, len(data), 0, "ConfigMap should have configuration data")

	// Verify no sensitive data in ConfigMap
	sensitiveKeys := []string{"password", "secret", "token", "key"}
	for key := range data {
		lowerKey := strings.ToLower(key)
		for _, sensitive := range sensitiveKeys {
			assert.NotContains(t, lowerKey, sensitive,
				"ConfigMap should not contain sensitive key: %s", key)
		}
	}
}

// TestKubernetesSecretTemplateValid validates secret.yaml template
func TestKubernetesSecretTemplateValid(t *testing.T) {
	projectRoot := findProjectRoot(t)

	secretPath := filepath.Join(projectRoot, "deployments", "kubernetes", "secret.yaml")
	content, err := os.ReadFile(secretPath)
	require.NoError(t, err)

	contentStr := string(content)

	// Should contain security warnings
	assert.Contains(t, contentStr, "IMPORTANT",
		"Secret template should have security warnings")
	assert.Contains(t, contentStr, "DO NOT commit",
		"Secret template should warn against committing secrets")

	// Should contain placeholder guidance
	assert.Contains(t, contentStr, "BASE64",
		"Secret template should explain base64 encoding")
	assert.Contains(t, contentStr, "Example",
		"Secret template should provide examples")
}

// TestGitHubActionsWorkflowExists verifies CI/CD workflow exists
func TestGitHubActionsWorkflowExists(t *testing.T) {
	projectRoot := findProjectRoot(t)

	ciPath := filepath.Join(projectRoot, ".github", "workflows", "ci.yml")
	info, err := os.Stat(ciPath)
	require.NoError(t, err, "GitHub Actions CI workflow should exist")
	assert.False(t, info.IsDir())
	assert.Greater(t, info.Size(), int64(1000), "CI workflow should have substantial content")
}

// TestGitHubActionsWorkflowValid validates CI workflow structure
func TestGitHubActionsWorkflowValid(t *testing.T) {
	projectRoot := findProjectRoot(t)

	ciPath := filepath.Join(projectRoot, ".github", "workflows", "ci.yml")
	content, err := os.ReadFile(ciPath)
	require.NoError(t, err)

	var workflow map[string]interface{}
	err = yaml.Unmarshal(content, &workflow)
	require.NoError(t, err, "ci.yml should be valid YAML")

	// Verify workflow name
	assert.Contains(t, workflow, "name")

	// Verify triggers
	assert.Contains(t, workflow, "on", "Workflow should define triggers")

	// Verify jobs
	jobs, ok := workflow["jobs"].(map[string]interface{})
	require.True(t, ok, "Workflow should define jobs")

	requiredJobs := []string{"lint", "test", "security"}
	for _, jobName := range requiredJobs {
		assert.Contains(t, jobs, jobName,
			"CI workflow should have job: %s", jobName)
	}
}

// TestGitHubActionsSecurityScanning validates security scanning in CI
func TestGitHubActionsSecurityScanning(t *testing.T) {
	projectRoot := findProjectRoot(t)

	ciPath := filepath.Join(projectRoot, ".github", "workflows", "ci.yml")
	content, err := os.ReadFile(ciPath)
	require.NoError(t, err)

	contentStr := string(content)

	// Should include security tools
	securityTools := []string{"govulncheck", "gosec", "trivy"}
	for _, tool := range securityTools {
		assert.Contains(t, contentStr, tool,
			"CI workflow should include security tool: %s", tool)
	}
}

// TestGitHubActionsDockerBuild validates Docker build in CI
func TestGitHubActionsDockerBuild(t *testing.T) {
	projectRoot := findProjectRoot(t)

	ciPath := filepath.Join(projectRoot, ".github", "workflows", "ci.yml")
	content, err := os.ReadFile(ciPath)
	require.NoError(t, err)

	contentStr := string(content)

	// Should include Docker build steps
	assert.Contains(t, contentStr, "docker",
		"CI workflow should include Docker build")
	assert.Contains(t, contentStr, "build-push-action",
		"CI workflow should use docker/build-push-action")

	// Should support multi-arch
	assert.Contains(t, contentStr, "linux/amd64",
		"CI workflow should build for amd64")
	assert.Contains(t, contentStr, "linux/arm64",
		"CI workflow should build for arm64")
}
