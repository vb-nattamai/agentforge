package domain_test

import (
	"testing"
	"time"

	"github.com/agentforge/agentforge/internal/domain"
)

func TestProjectProfileCreation(t *testing.T) {
	profile := domain.ProjectProfile{
		ProjectName: "test-project",
		CreatedAt:   time.Now(),
		Architecture: domain.ArchitectureProfile{
			Style:    "microservices",
			RepoType: "monorepo",
		},
		Coding: domain.CodingProfile{
			LayeringStyle:   "hexagonal",
			TestingStrategy: "unit + integration",
		},
		AgentBehavior: domain.AgentBehavior{
			CanRunTests:    true,
			CanRefactor:    false,
			PRQualityBar:   "high",
			ForbiddenFiles: []string{".env", "secrets/"},
		},
	}

	if profile.ProjectName != "test-project" {
		t.Errorf("expected project name 'test-project', got %q", profile.ProjectName)
	}
	if profile.Architecture.Style != "microservices" {
		t.Errorf("expected architecture style 'microservices', got %q", profile.Architecture.Style)
	}
	if !profile.AgentBehavior.CanRunTests {
		t.Error("expected CanRunTests to be true")
	}
	if profile.AgentBehavior.CanRefactor {
		t.Error("expected CanRefactor to be false")
	}
}
