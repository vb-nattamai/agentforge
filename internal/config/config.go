package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = "agentforge.json"

// Config holds project-level configuration for agentforge.
type Config struct {
	ProjectName string `json:"project_name"`
	OutputDir   string `json:"output_dir"`
	Version     string `json:"version"`
}

// DefaultConfig returns sensible defaults for a new project.
func DefaultConfig(projectName string) *Config {
	return &Config{
		ProjectName: projectName,
		OutputDir:   ".",
		Version:     "0.1.0",
	}
}

// Load reads config from the given directory.
func Load(dir string) (*Config, error) {
	path := filepath.Join(dir, ".agentforge", configFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config from %s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return &cfg, nil
}

// Save writes config to the given directory under .agentforge/.
func Save(dir string, cfg *Config) error {
	agentforgeDir := filepath.Join(dir, ".agentforge")
	if err := os.MkdirAll(agentforgeDir, 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	data = append(data, '\n')
	path := filepath.Join(agentforgeDir, configFileName)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write config to %s: %w", path, err)
	}

	return nil
}

// Exists checks whether config has been initialized in the given directory.
func Exists(dir string) bool {
	path := filepath.Join(dir, ".agentforge", configFileName)
	_, err := os.Stat(path)
	return err == nil
}
