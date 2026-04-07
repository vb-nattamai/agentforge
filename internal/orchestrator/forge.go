package orchestrator

import (
	"fmt"
	"time"

	"github.com/agentforge/agentforge/internal/domain"
	"github.com/agentforge/agentforge/internal/generator"
	"github.com/agentforge/agentforge/internal/promptcompiler"
	"github.com/agentforge/agentforge/internal/scenarios"
)

// ForgeResult contains the outputs of a forge operation.
type ForgeResult struct {
	ProfilePath   string
	PromptFiles   []string
	ScenarioFiles []string
	BenchmarkPlan string
}

// Forge orchestrates the full forge workflow:
// profile -> compile prompts -> build scenarios -> write artifacts.
func Forge(profile *domain.ProjectProfile, outputDir string) (*ForgeResult, error) {
	if profile == nil {
		return nil, fmt.Errorf("forge: profile must not be nil")
	}

	if profile.CreatedAt.IsZero() {
		profile.CreatedAt = time.Now().UTC()
	}

	compiler := promptcompiler.NewCompiler()
	pack, err := compiler.CompilePrompts(profile)
	if err != nil {
		return nil, fmt.Errorf("forge: compile prompts: %w", err)
	}

	scenarioBuilder := scenarios.NewBuilder()
	scenarioArtifacts, err := scenarioBuilder.Build(profile)
	if err != nil {
		return nil, fmt.Errorf("forge: build scenarios: %w", err)
	}

	benchmarkPlan := buildBenchmarkPlan(scenarioArtifacts)

	w := generator.NewWriter(outputDir)

	if err := w.WriteProfile(profile); err != nil {
		return nil, fmt.Errorf("forge: write profile: %w", err)
	}

	if err := w.WritePromptProfile(pack); err != nil {
		return nil, fmt.Errorf("forge: write prompt profile: %w", err)
	}

	if err := w.WritePromptPack(pack); err != nil {
		return nil, fmt.Errorf("forge: write prompt pack: %w", err)
	}

	if err := w.WriteScenarios(scenarioArtifacts); err != nil {
		return nil, fmt.Errorf("forge: write scenarios: %w", err)
	}

	if err := w.WriteBenchmarkPlan(benchmarkPlan); err != nil {
		return nil, fmt.Errorf("forge: write benchmark plan: %w", err)
	}

	result := &ForgeResult{
		ProfilePath:   ".agentforge/architecture-profile.json",
		BenchmarkPlan: ".agentforge/benchmark-plan.json",
	}

	result.PromptFiles = []string{
		"prompts/" + pack.SystemPrompt.Filename,
		"prompts/" + pack.TaskPrompt.Filename,
		"prompts/" + pack.ReviewerPrompt.Filename,
	}

	for _, s := range scenarioArtifacts {
		result.ScenarioFiles = append(result.ScenarioFiles, "scenarios/"+s.Filename)
	}

	return result, nil
}

func buildBenchmarkPlan(scenarioArtifacts []domain.ScenarioArtifact) *domain.BenchmarkPlan {
	var scenarioFiles []string
	for _, s := range scenarioArtifacts {
		scenarioFiles = append(scenarioFiles, "scenarios/"+s.Filename)
	}

	return &domain.BenchmarkPlan{
		BaselineDir:  "prompts/baseline/",
		CandidateDir: "prompts/",
		Scenarios:    scenarioFiles,
		Metrics: []string{
			"architecture-compliance",
			"safety-boundary-respect",
			"code-quality-adherence",
			"testing-expectations-met",
		},
	}
}
