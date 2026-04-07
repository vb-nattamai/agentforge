package domain

import "time"

// ArchitectureProfile captures answers about the user's software architecture.
type ArchitectureProfile struct {
	Style            string   `json:"style" yaml:"style"`
	RepoType         string   `json:"repo_type" yaml:"repo_type"`
	ModuleBoundaries []string `json:"module_boundaries" yaml:"module_boundaries"`
	ExternalSystems  []string `json:"external_systems" yaml:"external_systems"`
	Communication    string   `json:"communication" yaml:"communication"`
	CriticalPaths    []string `json:"critical_paths" yaml:"critical_paths"`
	RestrictedAreas  []string `json:"restricted_areas" yaml:"restricted_areas"`
}

// CodingProfile captures answers about coding patterns and conventions.
type CodingProfile struct {
	LayeringStyle    string `json:"layering_style" yaml:"layering_style"`
	NamingConvention string `json:"naming_convention" yaml:"naming_convention"`
	TestingStrategy  string `json:"testing_strategy" yaml:"testing_strategy"`
	ErrorHandling    string `json:"error_handling" yaml:"error_handling"`
	Observability    string `json:"observability" yaml:"observability"`
	DomainPatterns   string `json:"domain_patterns" yaml:"domain_patterns"`
}

// AgentBehavior captures rules about what AI agents may and must not do.
type AgentBehavior struct {
	EditableFiles        []string `json:"editable_files" yaml:"editable_files"`
	ForbiddenFiles       []string `json:"forbidden_files" yaml:"forbidden_files"`
	CanRunTests          bool     `json:"can_run_tests" yaml:"can_run_tests"`
	CanRefactor          bool     `json:"can_refactor" yaml:"can_refactor"`
	CanAddDependencies   bool     `json:"can_add_dependencies" yaml:"can_add_dependencies"`
	MustAskClarification []string `json:"must_ask_clarification" yaml:"must_ask_clarification"`
	PRQualityBar         string   `json:"pr_quality_bar" yaml:"pr_quality_bar"`
}

// ProjectProfile is the top-level aggregate of all questionnaire answers.
type ProjectProfile struct {
	ProjectName   string              `json:"project_name" yaml:"project_name"`
	CreatedAt     time.Time           `json:"created_at" yaml:"created_at"`
	Architecture  ArchitectureProfile `json:"architecture" yaml:"architecture"`
	Coding        CodingProfile       `json:"coding" yaml:"coding"`
	AgentBehavior AgentBehavior       `json:"agent_behavior" yaml:"agent_behavior"`
}
