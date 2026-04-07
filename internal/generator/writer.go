package generator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/agentforge/agentforge/internal/domain"
)

// Writer writes generated artifacts to disk under the specified output directory.
type Writer struct {
	baseDir string
}

// NewWriter creates a Writer anchored at the given base directory.
func NewWriter(baseDir string) *Writer {
	return &Writer{baseDir: baseDir}
}

// WriteProfile writes the architecture profile as JSON.
func (w *Writer) WriteProfile(profile *domain.ProjectProfile) error {
	dir := filepath.Join(w.baseDir, ".agentforge")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create .agentforge dir: %w", err)
	}
	path := filepath.Join(dir, "architecture-profile.json")
	return writeJSON(path, profile)
}

// WritePromptProfile writes the prompt profile metadata.
func (w *Writer) WritePromptProfile(pack *domain.PromptPack) error {
	dir := filepath.Join(w.baseDir, ".agentforge")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create .agentforge dir: %w", err)
	}

	meta := struct {
		SystemPrompt   string `json:"system_prompt"`
		TaskPrompt     string `json:"task_prompt"`
		ReviewerPrompt string `json:"reviewer_prompt"`
	}{
		SystemPrompt:   pack.SystemPrompt.Filename,
		TaskPrompt:     pack.TaskPrompt.Filename,
		ReviewerPrompt: pack.ReviewerPrompt.Filename,
	}

	path := filepath.Join(dir, "prompt-profile.json")
	return writeJSON(path, meta)
}

// WritePromptPack writes prompt files to the prompts/ directory.
func (w *Writer) WritePromptPack(pack *domain.PromptPack) error {
	dir := filepath.Join(w.baseDir, "prompts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create prompts dir: %w", err)
	}

	artifacts := []domain.PromptArtifact{
		pack.SystemPrompt,
		pack.TaskPrompt,
		pack.ReviewerPrompt,
	}

	for _, a := range artifacts {
		path := filepath.Join(dir, a.Filename)
		if err := os.WriteFile(path, []byte(a.Content), 0o644); err != nil {
			return fmt.Errorf("write prompt %s: %w", a.Filename, err)
		}
	}

	return nil
}

// WriteScenarios writes scenario artifacts to the scenarios/ directory.
func (w *Writer) WriteScenarios(scenarios []domain.ScenarioArtifact) error {
	dir := filepath.Join(w.baseDir, "scenarios")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create scenarios dir: %w", err)
	}

	for _, s := range scenarios {
		path := filepath.Join(dir, s.Filename)
		if err := os.WriteFile(path, []byte(s.Content), 0o644); err != nil {
			return fmt.Errorf("write scenario %s: %w", s.Filename, err)
		}
	}

	return nil
}

// WriteBenchmarkPlan writes the benchmark plan.
func (w *Writer) WriteBenchmarkPlan(plan *domain.BenchmarkPlan) error {
	dir := filepath.Join(w.baseDir, ".agentforge")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create .agentforge dir: %w", err)
	}
	path := filepath.Join(dir, "benchmark-plan.json")
	return writeJSON(path, plan)
}

// WriteEvaluationPlan writes the evaluation plan.
func (w *Writer) WriteEvaluationPlan(plan *domain.EvaluationPlan) error {
	dir := filepath.Join(w.baseDir, ".agentforge")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create .agentforge dir: %w", err)
	}
	path := filepath.Join(dir, "evaluation-plan.json")
	return writeJSON(path, plan)
}

func writeJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON for %s: %w", filepath.Base(path), err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write file %s: %w", path, err)
	}
	return nil
}
