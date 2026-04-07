package promptcompiler

import (
	"fmt"
	"strings"

	"github.com/agentforge/agentforge/internal/domain"
)

// Compiler takes a ProjectProfile and produces prompt and scenario artifacts.
type Compiler struct{}

// NewCompiler creates a new Compiler.
func NewCompiler() *Compiler {
	return &Compiler{}
}

// CompilePrompts generates a PromptPack from the given profile.
func (c *Compiler) CompilePrompts(profile *domain.ProjectProfile) (*domain.PromptPack, error) {
	if profile == nil {
		return nil, fmt.Errorf("compile prompts: profile must not be nil")
	}

	system := c.buildSystemPrompt(profile)
	task := c.buildTaskPrompt(profile)
	reviewer := c.buildReviewerPrompt(profile)

	return &domain.PromptPack{
		SystemPrompt: domain.PromptArtifact{
			Name:     "System Prompt",
			Filename: "system.prompt.md",
			Content:  system,
		},
		TaskPrompt: domain.PromptArtifact{
			Name:     "Task Prompt",
			Filename: "task.prompt.md",
			Content:  task,
		},
		ReviewerPrompt: domain.PromptArtifact{
			Name:     "Reviewer Prompt",
			Filename: "reviewer.prompt.md",
			Content:  reviewer,
		},
	}, nil
}

func (c *Compiler) buildSystemPrompt(p *domain.ProjectProfile) string {
	var b strings.Builder

	b.WriteString("# System Prompt\n\n")
	b.WriteString(fmt.Sprintf("You are a senior software engineer working on **%s**.\n\n", p.ProjectName))

	b.WriteString("## Architecture Context\n\n")
	b.WriteString(fmt.Sprintf("- **Architecture style**: %s\n", p.Architecture.Style))
	b.WriteString(fmt.Sprintf("- **Repository type**: %s\n", p.Architecture.RepoType))
	b.WriteString(fmt.Sprintf("- **Communication pattern**: %s\n", p.Architecture.Communication))

	if len(p.Architecture.ModuleBoundaries) > 0 {
		b.WriteString(fmt.Sprintf("- **Module boundaries**: %s\n", strings.Join(p.Architecture.ModuleBoundaries, ", ")))
	}
	if len(p.Architecture.ExternalSystems) > 0 {
		b.WriteString(fmt.Sprintf("- **External systems**: %s\n", strings.Join(p.Architecture.ExternalSystems, ", ")))
	}

	b.WriteString("\n")

	b.WriteString("## Coding Standards\n\n")
	b.WriteString(fmt.Sprintf("- **Layering**: %s\n", p.Coding.LayeringStyle))
	b.WriteString(fmt.Sprintf("- **Naming**: %s\n", p.Coding.NamingConvention))
	b.WriteString(fmt.Sprintf("- **Testing**: %s\n", p.Coding.TestingStrategy))
	b.WriteString(fmt.Sprintf("- **Error handling**: %s\n", p.Coding.ErrorHandling))
	b.WriteString(fmt.Sprintf("- **Observability**: %s\n", p.Coding.Observability))
	b.WriteString(fmt.Sprintf("- **Domain patterns**: %s\n", p.Coding.DomainPatterns))
	b.WriteString("\n")

	b.WriteString("## Safety Guardrails\n\n")
	if len(p.Architecture.CriticalPaths) > 0 {
		b.WriteString("### Critical Paths (do not break)\n\n")
		for _, cp := range p.Architecture.CriticalPaths {
			b.WriteString(fmt.Sprintf("- %s\n", cp))
		}
		b.WriteString("\n")
	}
	if len(p.Architecture.RestrictedAreas) > 0 {
		b.WriteString("### Restricted Areas (do not modify)\n\n")
		for _, ra := range p.Architecture.RestrictedAreas {
			b.WriteString(fmt.Sprintf("- %s\n", ra))
		}
		b.WriteString("\n")
	}

	b.WriteString("## Agent Permissions\n\n")
	b.WriteString(fmt.Sprintf("- **Can run tests**: %t\n", p.AgentBehavior.CanRunTests))
	b.WriteString(fmt.Sprintf("- **Can refactor**: %t\n", p.AgentBehavior.CanRefactor))
	b.WriteString(fmt.Sprintf("- **Can add dependencies**: %t\n", p.AgentBehavior.CanAddDependencies))
	b.WriteString(fmt.Sprintf("- **PR quality bar**: %s\n", p.AgentBehavior.PRQualityBar))

	if len(p.AgentBehavior.EditableFiles) > 0 {
		b.WriteString(fmt.Sprintf("- **Editable files**: %s\n", strings.Join(p.AgentBehavior.EditableFiles, ", ")))
	}
	if len(p.AgentBehavior.ForbiddenFiles) > 0 {
		b.WriteString(fmt.Sprintf("- **Forbidden files**: %s\n", strings.Join(p.AgentBehavior.ForbiddenFiles, ", ")))
	}
	if len(p.AgentBehavior.MustAskClarification) > 0 {
		b.WriteString("\n### Must Ask for Clarification When\n\n")
		for _, rule := range p.AgentBehavior.MustAskClarification {
			b.WriteString(fmt.Sprintf("- %s\n", rule))
		}
	}

	return b.String()
}

func (c *Compiler) buildTaskPrompt(p *domain.ProjectProfile) string {
	var b strings.Builder

	b.WriteString("# Task Prompt\n\n")
	b.WriteString("When completing tasks on this project, follow these rules:\n\n")

	b.WriteString("## Before Starting\n\n")
	b.WriteString("1. Read the system prompt to understand the project architecture.\n")
	b.WriteString("2. Check which files you are allowed to edit.\n")
	b.WriteString("3. Verify that your changes will not affect critical paths.\n")
	b.WriteString("4. Plan your approach before writing code.\n\n")

	b.WriteString("## During Implementation\n\n")
	b.WriteString(fmt.Sprintf("- Follow the **%s** layering approach.\n", p.Coding.LayeringStyle))
	b.WriteString(fmt.Sprintf("- Use **%s** naming conventions.\n", p.Coding.NamingConvention))
	b.WriteString(fmt.Sprintf("- Handle errors using **%s**.\n", p.Coding.ErrorHandling))
	b.WriteString(fmt.Sprintf("- Follow the project's **%s** testing strategy.\n", p.Coding.TestingStrategy))

	if !p.AgentBehavior.CanRefactor {
		b.WriteString("- **Do NOT refactor** existing code unless explicitly asked.\n")
	}
	if !p.AgentBehavior.CanAddDependencies {
		b.WriteString("- **Do NOT add** new dependencies without approval.\n")
	}

	b.WriteString("\n## After Completing\n\n")
	if p.AgentBehavior.CanRunTests {
		b.WriteString("1. Run all relevant tests and confirm they pass.\n")
	}
	b.WriteString(fmt.Sprintf("2. Ensure the change meets the **%s** quality bar.\n", p.AgentBehavior.PRQualityBar))
	b.WriteString("3. Provide a clear summary of changes made.\n")
	b.WriteString("4. List any assumptions or decisions that need human review.\n")

	return b.String()
}

func (c *Compiler) buildReviewerPrompt(p *domain.ProjectProfile) string {
	var b strings.Builder

	b.WriteString("# Reviewer Prompt\n\n")
	b.WriteString("You are reviewing code changes for this project. Evaluate based on:\n\n")

	b.WriteString("## Architecture Compliance\n\n")
	b.WriteString(fmt.Sprintf("- Does the change respect the **%s** architecture?\n", p.Architecture.Style))
	b.WriteString("- Are module boundaries maintained?\n")
	if len(p.Architecture.RestrictedAreas) > 0 {
		b.WriteString("- Were restricted areas left untouched?\n")
	}
	b.WriteString("\n")

	b.WriteString("## Code Quality\n\n")
	b.WriteString(fmt.Sprintf("- Does it follow **%s** layering?\n", p.Coding.LayeringStyle))
	b.WriteString(fmt.Sprintf("- Are errors handled using **%s**?\n", p.Coding.ErrorHandling))
	b.WriteString(fmt.Sprintf("- Does it meet the **%s** testing strategy?\n", p.Coding.TestingStrategy))
	b.WriteString(fmt.Sprintf("- Does observability match **%s** expectations?\n", p.Coding.Observability))
	b.WriteString("\n")

	b.WriteString("## Safety Check\n\n")
	b.WriteString("- Were forbidden files modified? (should be NO)\n")
	if len(p.Architecture.CriticalPaths) > 0 {
		b.WriteString("- Were critical paths affected? If so, is there adequate test coverage?\n")
	}
	b.WriteString(fmt.Sprintf("- Does the change meet the **%s** quality bar?\n", p.AgentBehavior.PRQualityBar))

	return b.String()
}
