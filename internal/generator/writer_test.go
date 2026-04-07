package generator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/agentforge/agentforge/internal/domain"
)

func TestWriteProfile(t *testing.T) {
	dir := t.TempDir()
	w := NewWriter(dir)

	profile := &domain.ProjectProfile{
		ProjectName: "test-write",
		Architecture: domain.ArchitectureProfile{
			Style: "monolith",
		},
	}

	if err := w.WriteProfile(profile); err != nil {
		t.Fatalf("WriteProfile failed: %v", err)
	}

	path := filepath.Join(dir, ".agentforge", "architecture-profile.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read written file: %v", err)
	}

	var loaded domain.ProjectProfile
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("failed to unmarshal profile: %v", err)
	}

	if loaded.ProjectName != "test-write" {
		t.Errorf("expected project name, got %q", loaded.ProjectName)
	}
}

func TestWritePromptPack(t *testing.T) {
	dir := t.TempDir()
	w := NewWriter(dir)

	pack := &domain.PromptPack{
		SystemPrompt: domain.PromptArtifact{
			Filename: "system.prompt.md",
			Content:  "# System Prompt\nTest content",
		},
		TaskPrompt: domain.PromptArtifact{
			Filename: "task.prompt.md",
			Content:  "# Task Prompt\nTest content",
		},
		ReviewerPrompt: domain.PromptArtifact{
			Filename: "reviewer.prompt.md",
			Content:  "# Reviewer Prompt\nTest content",
		},
	}

	if err := w.WritePromptPack(pack); err != nil {
		t.Fatalf("WritePromptPack failed: %v", err)
	}

	files := []string{"system.prompt.md", "task.prompt.md", "reviewer.prompt.md"}
	for _, f := range files {
		path := filepath.Join(dir, "prompts", f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}
}

func TestWriteScenarios(t *testing.T) {
	dir := t.TempDir()
	w := NewWriter(dir)

	scenarios := []domain.ScenarioArtifact{
		{Filename: "test-scenario.yaml", Content: "scenarios:\n  - id: test\n", Format: "yaml"},
	}

	if err := w.WriteScenarios(scenarios); err != nil {
		t.Fatalf("WriteScenarios failed: %v", err)
	}

	path := filepath.Join(dir, "scenarios", "test-scenario.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read scenario: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty scenario file")
	}
}

func TestWriteBenchmarkPlan(t *testing.T) {
	dir := t.TempDir()
	w := NewWriter(dir)

	plan := &domain.BenchmarkPlan{
		BaselineDir:  "baseline/",
		CandidateDir: "candidate/",
		Scenarios:    []string{"s1.yaml", "s2.yaml"},
		Metrics:      []string{"correctness", "safety"},
	}

	if err := w.WriteBenchmarkPlan(plan); err != nil {
		t.Fatalf("WriteBenchmarkPlan failed: %v", err)
	}

	path := filepath.Join(dir, ".agentforge", "benchmark-plan.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("expected benchmark-plan.json to exist")
	}
}
