package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "agentforge",
	Short: "Generate better AI-agent prompts through structured architecture questionnaires",
	Long: `agentforge helps teams create stronger, safer prompts for AI coding agents.

It guides you through structured questions about your software architecture,
coding patterns, domain boundaries, safety guardrails, and testing expectations.

The output is a set of prompt files, benchmark scenarios, and evaluation plans
that make AI agents more effective and predictable in your codebase.`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
