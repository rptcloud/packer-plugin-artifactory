package artifactUpdateProps

import "testing"

// Token and server may come from ARTIFACTORY_* environment variables, like every other component (test 1.N4).
func TestConfigureFallsBackToEnvironment(t *testing.T) {
	t.Setenv("ARTIFACTORY_TOKEN", "env-token")
	t.Setenv("ARTIFACTORY_SERVER", "https://artifactory.example/artifactory/api")

	var p PostProcessor
	err := p.Configure(map[string]interface{}{
		"artifact_uri": "https://artifactory.example/artifactory/api/storage/repo/image.ova",
		"properties":   map[string]string{"release": "stable"},
	})
	if err != nil {
		t.Fatalf("Configure with env-only credentials: %v", err)
	}
}

func TestConfigureRequiresTokenSomewhere(t *testing.T) {
	t.Setenv("ARTIFACTORY_TOKEN", "")
	t.Setenv("ARTIFACTORY_SERVER", "https://artifactory.example/artifactory/api")

	var p PostProcessor
	err := p.Configure(map[string]interface{}{
		"artifact_uri": "https://artifactory.example/artifactory/api/storage/repo/image.ova",
		"properties":   map[string]string{"release": "stable"},
	})
	if err == nil {
		t.Fatal("Configure succeeded with no token in config or environment")
	}
}
