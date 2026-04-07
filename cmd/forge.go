package cmd

import (
	"fmt"
	"os"

	"github.com/agentforge/agentforge/internal/config"
	"github.com/agentforge/agentforge/internal/orchestrator"
	"github.com/agentforge/agentforge/internal/questionnaire"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(forgeCmd)
}

var forgeCmd = &cobra.Command{
	Use:   "forge",
	Short: "Run the questionnaire and generate prompt artifacts",
	Long: `Forge runs the full interactive questionnaire, collects your answers
about architecture, coding patterns, and AI agent behavior, then generates:

  - Prompt files (system, task, reviewer) under prompts/
  - Benchmark scenarios under scenarios/
  - Architecture and prompt profiles under .agentforge/
  - A benchmark plan for evaluation`,
	RunE: runForge,
}

func runForge(cmd *cobra.Command, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	var projectName string
	if config.Exists(dir) {
		cfg, err := config.Load(dir)
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}
		projectName = cfg.ProjectName
	} else {
		projectName = "my-project"
		fmt.Println("No agentforge config found. Using default project name. Run 'agentforge init' first for better results.")
		fmt.Println()
	}

	fmt.Println("=== AgentForge: Architecture & Agent Behavior Questionnaire ===")
	fmt.Println()

	runner := questionnaire.NewRunner(projectName)
	profile, err := runner.Run()
	if err != nil {
		return fmt.Errorf("questionnaire: %w", err)
	}

	fmt.Println()
	fmt.Println("Generating artifacts...")

	result, err := orchestrator.Forge(profile, dir)
	if err != nil {
		return fmt.Errorf("forge: %w", err)
	}

	fmt.Println()
	fmt.Println("=== Forge Complete ===")
	fmt.Println()
	fmt.Printf("Profile:        %s\n", result.ProfilePath)
	fmt.Printf("Benchmark plan: %s\n", result.BenchmarkPlan)
	fmt.Println()
	fmt.Println("Prompt files:")
	for _, f := range result.PromptFiles {
		fmt.Printf("  - %s\n", f)
	}
	fmt.Println()
	fmt.Println("Scenario files:")
	for _, f := range result.ScenarioFiles {
		fmt.Printf("  - %s\n", f)
	}
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("  1. Review generated prompts in prompts/")
	fmt.Println("  2. Review scenarios in scenarios/")
	fmt.Println("  3. Run 'agentforge eval' to create an evaluation plan")
	fmt.Println("  4. Run 'agentforge bench' to compare prompt packs")

	return nil
}
