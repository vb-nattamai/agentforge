package cmd

import (
	"fmt"
	"os"

	"github.com/agentforge/agentforge/internal/config"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "Initialize a new agentforge project",
	Long: `Initialize agentforge in the current directory.

This creates the .agentforge/ configuration directory and sets up
the project metadata needed for the forge workflow.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	if config.Exists(dir) {
		fmt.Println("agentforge is already initialized in this directory.")
		return nil
	}

	projectName := "my-project"
	if len(args) > 0 {
		projectName = args[0]
	}

	cfg := config.DefaultConfig(projectName)
	if err := config.Save(dir, cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	dirs := []string{"prompts", "scenarios"}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return fmt.Errorf("create directory %s: %w", d, err)
		}
	}

	fmt.Printf("Initialized agentforge project %q in %s\n", projectName, dir)
	fmt.Println("  Created: .agentforge/agentforge.json")
	fmt.Println("  Created: prompts/")
	fmt.Println("  Created: scenarios/")
	fmt.Println()
	fmt.Println("Next step: run 'agentforge forge' to generate prompts and scenarios.")

	return nil
}
