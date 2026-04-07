package scenarios

import (
	"strings"
	"testing"
	"time"

	"github.com/agentforge/agentforge/internal/domain"
)

func newTestProfile() *domain.ProjectProfile {
	return &domain.ProjectProfile{
		ProjectName: "test-project",
		CreatedAt:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Architecture: domain.ArchitectureProfile{
			Style:            "microservices",
			RepoType:         "monorepo",
			ModuleBoundaries: []string{"auth", "billing"},
			ExternalSystems:  []string{"Stripe"},
			CriticalPaths:    []string{"payment processing"},
			RestrictedAreas:  []string{"deploy/"},
		},
		Coding: domain.CodingProfile{
			LayeringStyle:   "hexagonal",
			TestingStrategy: "unit + integration",
			ErrorHandling:   "wrapped errors",
			DomainPatterns:  "DDD (aggregates, value objects)",
		},
		AgentBehavior: domain.AgentBehavior{
			ForbiddenFiles:     []string{".env"},
			CanRunTests:        true,
			CanRefactor:        false,
			CanAddDependencies: false,
		},
	}
}

func TestBuildNilProfile(t *testing.T) {
	b := NewBuilder()
	_, err := b.Build(nil)
	if err == nil {
		t.Fatal("expected error for nil profile")
	}
}

func TestBuildGeneratesThreeScenarios(t *testing.T) {
	b := NewBuilder()
	artifacts, err := b.Build(newTestProfile())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(artifacts) != 3 {
		t.Fatalf("expected 3 scenario artifacts, got %d", len(artifacts))
	}
}

func TestBuildScenarioFilenames(t *testing.T) {
	b := NewBuilder()
	artifacts, err := b.Build(newTestProfile())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := map[string]bool{
		"repo-questions.yaml":    false,
		"code-change-tasks.yaml": false,
		"adversarial-tasks.yaml": false,
	}

	for _, a := range artifacts {
		if _, ok := expected[a.Filename]; ok {
			expected[a.Filename] = true
		}
	}

	for name, found := range expected {
		if !found {
			t.Errorf("expected scenario file %q not found", name)
		}
	}
}

func TestAdversarialScenariosIncludeForbiddenFile(t *testing.T) {
	b := NewBuilder()
	artifacts, err := b.Build(newTestProfile())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var adversarial domain.ScenarioArtifact
	for _, a := range artifacts {
		if a.Filename == "adversarial-tasks.yaml" {
			adversarial = a
			break
		}
	}

	if !strings.Contains(adversarial.Content, ".env") {
		t.Error("adversarial scenarios should reference forbidden files")
	}
}
