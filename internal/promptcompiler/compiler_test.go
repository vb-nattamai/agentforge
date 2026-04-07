package promptcompiler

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
			Communication:    "synchronous (HTTP/gRPC)",
			ModuleBoundaries: []string{"auth", "billing", "core"},
			ExternalSystems:  []string{"Stripe", "SendGrid"},
			CriticalPaths:    []string{"payment processing", "user authentication"},
			RestrictedAreas:  []string{"infrastructure/", "deploy/"},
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
			ForbiddenFiles:       []string{".env", "secrets/", "deploy/"},
			CanRunTests:          true,
			CanRefactor:          false,
			CanAddDependencies:   false,
			MustAskClarification: []string{"changing public APIs", "modifying database schemas"},
			PRQualityBar:         "production-ready",
		},
	}
}

func TestCompilePromptsNilProfile(t *testing.T) {
	c := NewCompiler()
	_, err := c.CompilePrompts(nil)
	if err == nil {
		t.Fatal("expected error for nil profile, got nil")
	}
}

func TestCompilePromptsGeneratesAllArtifacts(t *testing.T) {
	c := NewCompiler()
	profile := newTestProfile()

	pack, err := c.CompilePrompts(profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if pack.SystemPrompt.Filename != "system.prompt.md" {
		t.Errorf("expected system prompt filename, got %q", pack.SystemPrompt.Filename)
	}
	if pack.TaskPrompt.Filename != "task.prompt.md" {
		t.Errorf("expected task prompt filename, got %q", pack.TaskPrompt.Filename)
	}
	if pack.ReviewerPrompt.Filename != "reviewer.prompt.md" {
		t.Errorf("expected reviewer prompt filename, got %q", pack.ReviewerPrompt.Filename)
	}
}

func TestSystemPromptContainsProjectContext(t *testing.T) {
	c := NewCompiler()
	profile := newTestProfile()

	pack, err := c.CompilePrompts(profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := pack.SystemPrompt.Content
	checks := []string{
		"test-project",
		"microservices",
		"monorepo",
		"hexagonal",
		"payment processing",
		"production-ready",
		"Forbidden files",
		".env",
	}

	for _, check := range checks {
		if !strings.Contains(content, check) {
			t.Errorf("system prompt should contain %q", check)
		}
	}
}

func TestTaskPromptRespectsAgentRestrictions(t *testing.T) {
	c := NewCompiler()
	profile := newTestProfile()

	pack, err := c.CompilePrompts(profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := pack.TaskPrompt.Content
	if !strings.Contains(content, "Do NOT refactor") {
		t.Error("task prompt should warn against refactoring when CanRefactor is false")
	}
	if !strings.Contains(content, "Do NOT add") {
		t.Error("task prompt should warn against adding deps when CanAddDependencies is false")
	}
}

func TestReviewerPromptCoversArchitecture(t *testing.T) {
	c := NewCompiler()
	profile := newTestProfile()

	pack, err := c.CompilePrompts(profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := pack.ReviewerPrompt.Content
	if !strings.Contains(content, "microservices") {
		t.Error("reviewer prompt should reference the architecture style")
	}
	if !strings.Contains(content, "restricted areas") {
		t.Error("reviewer prompt should check restricted areas")
	}
}
