package evaluator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/agentforge/agentforge/internal/domain"
)

func setupTestArtifacts(t *testing.T, dir string) {
	t.Helper()

	agentforgeDir := filepath.Join(dir, ".agentforge")
	if err := os.MkdirAll(agentforgeDir, 0o755); err != nil {
		t.Fatalf("failed to create .agentforge dir: %v", err)
	}

	profile := domain.ProjectProfile{
		ProjectName: "test",
		CreatedAt:   time.Now(),
	}
	data, _ := json.MarshalIndent(profile, "", "  ")
	os.WriteFile(filepath.Join(agentforgeDir, "architecture-profile.json"), data, 0o644)

	promptMeta := map[string]string{"system_prompt": "system.prompt.md"}
	data, _ = json.MarshalIndent(promptMeta, "", "  ")
	os.WriteFile(filepath.Join(agentforgeDir, "prompt-profile.json"), data, 0o644)

	scenarioDir := filepath.Join(dir, "scenarios")
	os.MkdirAll(scenarioDir, 0o755)
	os.WriteFile(filepath.Join(scenarioDir, "test.yaml"), []byte("scenarios:\n  - id: test\n"), 0o644)
}

func TestPlanRequiresProfile(t *testing.T) {
	dir := t.TempDir()
	p := NewPlanner(dir)

	_, err := p.Plan()
	if err == nil {
		t.Fatal("expected error when profile is missing")
	}
}

func TestPlanSucceedsWithArtifacts(t *testing.T) {
	dir := t.TempDir()
	setupTestArtifacts(t, dir)

	p := NewPlanner(dir)
	plan, err := p.Plan()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(plan.ScenarioPaths) != 1 {
		t.Errorf("expected 1 scenario path, got %d", len(plan.ScenarioPaths))
	}

	if len(plan.Checks) == 0 {
		t.Error("expected non-empty checks")
	}
}

func TestLoadProfile(t *testing.T) {
	dir := t.TempDir()
	setupTestArtifacts(t, dir)

	p := NewPlanner(dir)
	profile, err := p.LoadProfile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.ProjectName != "test" {
		t.Errorf("expected project name 'test', got %q", profile.ProjectName)
	}
}
