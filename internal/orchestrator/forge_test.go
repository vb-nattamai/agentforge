package orchestrator

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/agentforge/agentforge/internal/domain"
)

func newTestProfile() *domain.ProjectProfile {
	return &domain.ProjectProfile{
		ProjectName: "test-forge",
		CreatedAt:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Architecture: domain.ArchitectureProfile{
			Style:            "microservices",
			RepoType:         "monorepo",
			Communication:    "synchronous (HTTP/gRPC)",
			ModuleBoundaries: []string{"auth", "billing"},
			ExternalSystems:  []string{"Stripe"},
			CriticalPaths:    []string{"payment processing"},
			RestrictedAreas:  []string{"deploy/"},
		},
		Coding: domain.CodingProfile{
			LayeringStyle:    "hexagonal",
			NamingConvention: "Go standard (camelCase/PascalCase)",
			TestingStrategy:  "unit + integration",
			ErrorHandling:    "wrapped errors (fmt.Errorf %w)",
			Observability:    "structured logging (slog/zap)",
			DomainPatterns:   "DDD (aggregates, value objects)",
		},
		AgentBehavior: domain.AgentBehavior{
			EditableFiles:        []string{"internal/**", "cmd/**"},
			ForbiddenFiles:       []string{".env", "secrets/"},
			CanRunTests:          true,
			CanRefactor:          false,
			CanAddDependencies:   false,
			MustAskClarification: []string{"changing public APIs"},
			PRQualityBar:         "production-ready",
		},
	}
}

func TestForgeNilProfile(t *testing.T) {
	_, err := Forge(nil, t.TempDir())
	if err == nil {
		t.Fatal("expected error for nil profile")
	}
}

func TestForgeEndToEnd(t *testing.T) {
	dir := t.TempDir()
	profile := newTestProfile()

	result, err := Forge(profile, dir)
	if err != nil {
		t.Fatalf("Forge failed: %v", err)
	}

	if len(result.PromptFiles) != 3 {
		t.Errorf("expected 3 prompt files, got %d", len(result.PromptFiles))
	}

	if len(result.ScenarioFiles) != 3 {
		t.Errorf("expected 3 scenario files, got %d", len(result.ScenarioFiles))
	}

	expectedFiles := []string{
		".agentforge/architecture-profile.json",
		".agentforge/prompt-profile.json",
		".agentforge/benchmark-plan.json",
		"prompts/system.prompt.md",
		"prompts/task.prompt.md",
		"prompts/reviewer.prompt.md",
		"scenarios/repo-questions.yaml",
		"scenarios/code-change-tasks.yaml",
		"scenarios/adversarial-tasks.yaml",
	}

	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", f)
		}
	}
}

func TestForgeStampsCreationTime(t *testing.T) {
	dir := t.TempDir()
	profile := newTestProfile()
	profile.CreatedAt = time.Time{}

	_, err := Forge(profile, dir)
	if err != nil {
		t.Fatalf("Forge failed: %v", err)
	}

	if profile.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}
