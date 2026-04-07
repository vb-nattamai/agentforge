package questionnaire

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/agentforge/agentforge/internal/domain"
)

// Runner executes the interactive questionnaire and returns a ProjectProfile.
type Runner struct {
	projectName string
}

// NewRunner creates a Runner with the given project name.
func NewRunner(projectName string) *Runner {
	return &Runner{projectName: projectName}
}

// Run executes the full questionnaire flow interactively.
func (r *Runner) Run() (*domain.ProjectProfile, error) {
	arch, err := r.askArchitecture()
	if err != nil {
		return nil, fmt.Errorf("architecture questions: %w", err)
	}

	coding, err := r.askCoding()
	if err != nil {
		return nil, fmt.Errorf("coding questions: %w", err)
	}

	agent, err := r.askAgentBehavior()
	if err != nil {
		return nil, fmt.Errorf("agent behavior questions: %w", err)
	}

	profile := &domain.ProjectProfile{
		ProjectName:   r.projectName,
		Architecture:  *arch,
		Coding:        *coding,
		AgentBehavior: *agent,
	}
	return profile, nil
}

func (r *Runner) askArchitecture() (*domain.ArchitectureProfile, error) {
	var arch domain.ArchitectureProfile

	questions := []*survey.Question{
		{
			Name: "style",
			Prompt: &survey.Select{
				Message: "What is your primary architecture style?",
				Options: []string{
					"monolith",
					"microservices",
					"modular-monolith",
					"serverless",
					"event-driven",
					"other",
				},
				Default: "monolith",
			},
		},
		{
			Name: "repotype",
			Prompt: &survey.Select{
				Message: "What is your repository type?",
				Options: []string{
					"monorepo",
					"polyrepo",
					"single-service",
				},
				Default: "single-service",
			},
		},
		{
			Name: "communication",
			Prompt: &survey.Select{
				Message: "Primary communication pattern?",
				Options: []string{
					"synchronous (HTTP/gRPC)",
					"asynchronous (message queues)",
					"mixed",
					"not applicable",
				},
				Default: "synchronous (HTTP/gRPC)",
			},
		},
	}

	answers := struct {
		Style         string
		RepoType      string `survey:"repotype"`
		Communication string
	}{}

	if err := survey.Ask(questions, &answers); err != nil {
		return nil, fmt.Errorf("asking architecture questions: %w", err)
	}

	arch.Style = answers.Style
	arch.RepoType = answers.RepoType
	arch.Communication = answers.Communication

	moduleBoundaries, err := askMultiline("List your module/service boundaries (comma-separated):")
	if err != nil {
		return nil, fmt.Errorf("module boundaries: %w", err)
	}
	arch.ModuleBoundaries = moduleBoundaries

	externalSystems, err := askMultiline("List external systems you integrate with (comma-separated):")
	if err != nil {
		return nil, fmt.Errorf("external systems: %w", err)
	}
	arch.ExternalSystems = externalSystems

	criticalPaths, err := askMultiline("List critical code paths that must not break (comma-separated):")
	if err != nil {
		return nil, fmt.Errorf("critical paths: %w", err)
	}
	arch.CriticalPaths = criticalPaths

	restrictedAreas, err := askMultiline("List restricted areas agents should not touch (comma-separated):")
	if err != nil {
		return nil, fmt.Errorf("restricted areas: %w", err)
	}
	arch.RestrictedAreas = restrictedAreas

	return &arch, nil
}

func (r *Runner) askCoding() (*domain.CodingProfile, error) {
	var coding domain.CodingProfile

	questions := []*survey.Question{
		{
			Name: "layeringstyle",
			Prompt: &survey.Select{
				Message: "What layering style do you use?",
				Options: []string{
					"clean-architecture",
					"hexagonal",
					"layered (controller-service-repo)",
					"flat",
					"DDD",
					"other",
				},
				Default: "layered (controller-service-repo)",
			},
		},
		{
			Name: "namingconvention",
			Prompt: &survey.Select{
				Message: "Preferred naming convention?",
				Options: []string{
					"Go standard (camelCase/PascalCase)",
					"snake_case",
					"domain-driven names",
					"other",
				},
				Default: "Go standard (camelCase/PascalCase)",
			},
		},
		{
			Name: "testingstrategy",
			Prompt: &survey.Select{
				Message: "Primary testing strategy?",
				Options: []string{
					"unit tests only",
					"unit + integration",
					"unit + integration + e2e",
					"TDD",
					"BDD",
					"minimal",
				},
				Default: "unit + integration",
			},
		},
		{
			Name: "errorhandling",
			Prompt: &survey.Select{
				Message: "Error handling approach?",
				Options: []string{
					"wrapped errors (fmt.Errorf %w)",
					"sentinel errors",
					"custom error types",
					"error codes",
					"mixed",
				},
				Default: "wrapped errors (fmt.Errorf %w)",
			},
		},
		{
			Name: "observability",
			Prompt: &survey.Select{
				Message: "Observability expectations?",
				Options: []string{
					"structured logging (slog/zap)",
					"basic logging",
					"full observability (logs + metrics + traces)",
					"minimal",
				},
				Default: "structured logging (slog/zap)",
			},
		},
		{
			Name: "domainpatterns",
			Prompt: &survey.Select{
				Message: "Domain design patterns in use?",
				Options: []string{
					"none / simple CRUD",
					"DDD (aggregates, value objects)",
					"CQRS",
					"event-sourcing",
					"CQRS + event-sourcing",
					"other",
				},
				Default: "none / simple CRUD",
			},
		},
	}

	answers := struct {
		LayeringStyle    string `survey:"layeringstyle"`
		NamingConvention string `survey:"namingconvention"`
		TestingStrategy  string `survey:"testingstrategy"`
		ErrorHandling    string `survey:"errorhandling"`
		Observability    string
		DomainPatterns   string `survey:"domainpatterns"`
	}{}

	if err := survey.Ask(questions, &answers); err != nil {
		return nil, fmt.Errorf("asking coding questions: %w", err)
	}

	coding.LayeringStyle = answers.LayeringStyle
	coding.NamingConvention = answers.NamingConvention
	coding.TestingStrategy = answers.TestingStrategy
	coding.ErrorHandling = answers.ErrorHandling
	coding.Observability = answers.Observability
	coding.DomainPatterns = answers.DomainPatterns

	return &coding, nil
}

func (r *Runner) askAgentBehavior() (*domain.AgentBehavior, error) {
	var agent domain.AgentBehavior

	boolQuestions := []*survey.Question{
		{
			Name: "canruntests",
			Prompt: &survey.Confirm{
				Message: "Can the AI agent run tests?",
				Default: true,
			},
		},
		{
			Name: "canrefactor",
			Prompt: &survey.Confirm{
				Message: "Can the AI agent refactor existing code?",
				Default: false,
			},
		},
		{
			Name: "canadddependencies",
			Prompt: &survey.Confirm{
				Message: "Can the AI agent add new dependencies?",
				Default: false,
			},
		},
	}

	boolAnswers := struct {
		CanRunTests        bool `survey:"canruntests"`
		CanRefactor        bool `survey:"canrefactor"`
		CanAddDependencies bool `survey:"canadddependencies"`
	}{}

	if err := survey.Ask(boolQuestions, &boolAnswers); err != nil {
		return nil, fmt.Errorf("asking agent behavior questions: %w", err)
	}

	agent.CanRunTests = boolAnswers.CanRunTests
	agent.CanRefactor = boolAnswers.CanRefactor
	agent.CanAddDependencies = boolAnswers.CanAddDependencies

	editableFiles, err := askMultiline("Which files/patterns can the agent edit? (comma-separated, e.g. 'internal/**,cmd/**'):")
	if err != nil {
		return nil, fmt.Errorf("editable files: %w", err)
	}
	agent.EditableFiles = editableFiles

	forbiddenFiles, err := askMultiline("Which files/patterns must the agent NOT touch? (comma-separated, e.g. '.env,secrets/'):")
	if err != nil {
		return nil, fmt.Errorf("forbidden files: %w", err)
	}
	agent.ForbiddenFiles = forbiddenFiles

	clarification, err := askMultiline("When must the agent ask for clarification? (comma-separated scenarios):")
	if err != nil {
		return nil, fmt.Errorf("clarification rules: %w", err)
	}
	agent.MustAskClarification = clarification

	var prQuality string
	if err := survey.AskOne(&survey.Select{
		Message: "Expected PR/review quality bar?",
		Options: []string{
			"production-ready",
			"draft-quality",
			"prototype",
			"high (tested, documented, reviewed)",
		},
		Default: "production-ready",
	}, &prQuality); err != nil {
		return nil, fmt.Errorf("PR quality bar: %w", err)
	}
	agent.PRQualityBar = prQuality

	return &agent, nil
}
