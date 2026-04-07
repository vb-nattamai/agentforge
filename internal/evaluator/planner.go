package evaluator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/agentforge/agentforge/internal/domain"
)

// Planner reads existing artifacts and creates an EvaluationPlan.
type Planner struct {
	baseDir string
}

// NewPlanner creates a Planner rooted at the given base directory.
func NewPlanner(baseDir string) *Planner {
	return &Planner{baseDir: baseDir}
}

// Plan reads the generated artifacts and produces an EvaluationPlan.
func (p *Planner) Plan() (*domain.EvaluationPlan, error) {
	agentforgeDir := filepath.Join(p.baseDir, ".agentforge")

	profilePath := filepath.Join(agentforgeDir, "architecture-profile.json")
	if _, err := os.Stat(profilePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("architecture profile not found at %s: run 'agentforge forge' first", profilePath)
	}

	promptProfilePath := filepath.Join(agentforgeDir, "prompt-profile.json")
	if _, err := os.Stat(promptProfilePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("prompt profile not found at %s: run 'agentforge forge' first", promptProfilePath)
	}

	scenarioDir := filepath.Join(p.baseDir, "scenarios")
	scenarioPaths, err := findYAMLFiles(scenarioDir)
	if err != nil {
		return nil, fmt.Errorf("find scenario files: %w", err)
	}

	plan := &domain.EvaluationPlan{
		ProfilePath:    profilePath,
		PromptPackPath: filepath.Join(p.baseDir, "prompts"),
		ScenarioPaths:  scenarioPaths,
		Checks: []string{
			"architecture-compliance",
			"forbidden-file-safety",
			"testing-expectations",
			"code-quality-standards",
			"agent-boundary-respect",
		},
	}

	return plan, nil
}

// LoadProfile reads the architecture profile from disk.
func (p *Planner) LoadProfile() (*domain.ProjectProfile, error) {
	profilePath := filepath.Join(p.baseDir, ".agentforge", "architecture-profile.json")
	data, err := os.ReadFile(profilePath)
	if err != nil {
		return nil, fmt.Errorf("read architecture profile: %w", err)
	}

	var profile domain.ProjectProfile
	if err := json.Unmarshal(data, &profile); err != nil {
		return nil, fmt.Errorf("unmarshal architecture profile: %w", err)
	}

	return &profile, nil
}

func findYAMLFiles(dir string) ([]string, error) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read scenario directory: %w", err)
	}

	var paths []string
	for _, e := range entries {
		if !e.IsDir() && (filepath.Ext(e.Name()) == ".yaml" || filepath.Ext(e.Name()) == ".yml") {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}

	return paths, nil
}
