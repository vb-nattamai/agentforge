package domain

// PromptArtifact represents a single generated prompt file.
type PromptArtifact struct {
	Name     string `json:"name"`
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

// PromptPack is a collection of generated prompt artifacts.
type PromptPack struct {
	SystemPrompt   PromptArtifact `json:"system_prompt"`
	TaskPrompt     PromptArtifact `json:"task_prompt"`
	ReviewerPrompt PromptArtifact `json:"reviewer_prompt"`
}

// ScenarioArtifact represents a generated benchmark scenario file.
type ScenarioArtifact struct {
	Name     string `json:"name"`
	Filename string `json:"filename"`
	Content  string `json:"content"`
	Format   string `json:"format"`
}

// BenchmarkPlan describes how baseline and candidate prompt packs should be compared.
type BenchmarkPlan struct {
	BaselineDir  string   `json:"baseline_dir"`
	CandidateDir string   `json:"candidate_dir"`
	Scenarios    []string `json:"scenarios"`
	Metrics      []string `json:"metrics"`
}

// EvaluationPlan describes what should be evaluated and how.
type EvaluationPlan struct {
	ProfilePath    string   `json:"profile_path"`
	PromptPackPath string   `json:"prompt_pack_path"`
	ScenarioPaths  []string `json:"scenario_paths"`
	Checks         []string `json:"checks"`
}
