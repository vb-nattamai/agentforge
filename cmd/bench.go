package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/agentforge/agentforge/internal/domain"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(benchCmd)
}

var benchCmd = &cobra.Command{
	Use:   "bench",
	Short: "Compare baseline and candidate prompt packs",
	Long: `Bench compares a baseline prompt pack against a candidate (generated) prompt pack
at a design level. It reads the benchmark plan and reports on differences.

This command provides the architectural foundation for future full benchmark
execution, including running scenarios against both prompt packs and scoring results.`,
	RunE: runBench,
}

func runBench(cmd *cobra.Command, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	planPath := filepath.Join(dir, ".agentforge", "benchmark-plan.json")
	data, err := os.ReadFile(planPath)
	if err != nil {
		return fmt.Errorf("read benchmark plan (run 'agentforge forge' first): %w", err)
	}

	var plan domain.BenchmarkPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return fmt.Errorf("parse benchmark plan: %w", err)
	}

	fmt.Println("=== Benchmark Comparison ===")
	fmt.Println()
	fmt.Printf("Baseline:  %s\n", plan.BaselineDir)
	fmt.Printf("Candidate: %s\n", plan.CandidateDir)
	fmt.Println()

	fmt.Println("Candidate prompt files:")
	candidateDir := filepath.Join(dir, plan.CandidateDir)
	entries, err := os.ReadDir(candidateDir)
	if err != nil {
		fmt.Printf("  (directory not found: %s)\n", plan.CandidateDir)
	} else {
		for _, e := range entries {
			if !e.IsDir() {
				fmt.Printf("  - %s\n", e.Name())
			}
		}
	}
	fmt.Println()

	fmt.Println("Baseline prompt files:")
	baselineDir := filepath.Join(dir, plan.BaselineDir)
	entries, err = os.ReadDir(baselineDir)
	if err != nil {
		fmt.Printf("  (not found - create a baseline in %s to enable comparison)\n", plan.BaselineDir)
	} else {
		for _, e := range entries {
			if !e.IsDir() {
				fmt.Printf("  - %s\n", e.Name())
			}
		}
	}
	fmt.Println()

	fmt.Println("Scenarios to benchmark:")
	for _, s := range plan.Scenarios {
		exists := "ok"
		if _, serr := os.Stat(filepath.Join(dir, s)); os.IsNotExist(serr) {
			exists = "missing"
		}
		fmt.Printf("  [%s] %s\n", exists, s)
	}
	fmt.Println()

	fmt.Println("Metrics:")
	for _, m := range plan.Metrics {
		fmt.Printf("  - %s\n", m)
	}
	fmt.Println()

	fmt.Println("Status: Design-level comparison complete.")
	fmt.Println()
	fmt.Println("To enable full benchmarking:")
	fmt.Println("  1. Create baseline prompts in prompts/baseline/")
	fmt.Println("  2. Implement a scoring function (see internal/evaluator/)")
	fmt.Println("  3. Run scenarios against both prompt packs")

	return nil
}
