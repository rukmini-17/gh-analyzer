package main

import (
	"fmt"
	"os"

	"github.com/rukmini-17/gh-analyzer/pkg/analyzer"
	"github.com/rukmini-17/gh-analyzer/pkg/github"
	"github.com/spf13/cobra"
)

// Variables to store flag values
var user string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gh-analyzer",
	Short: "Analyze GitHub repositories efficiently",
	Long:  `A fast, concurrent GitHub repository analyzer built in Go.`,
	Run: func(cmd *cobra.Command, args []string) {
		// If the user provided a --user flag
		// If the user provided a --user flag
		if user != "" {
			fmt.Printf("Fetching repos for user: %s...\n", user)

			// 1. Fetch the real list of repos
			repos, err := github.FetchUserRepos(user)
			if err != nil {
				fmt.Printf("Error finding user: %v\n", err)
				return
			}

			if len(repos) == 0 {
				fmt.Println("No public repositories found.")
				return
			}

			// 2. Analyze them concurrently
			results := analyzer.AnalyzeRepositories(repos)

			// 3. Print the report
			printResults(results)

		} else {
			// Default behavior if no flag provided
			repos := []string{
				"kubernetes/kubernetes",
				"docker/cli",
				"spf13/cobra",
			}
			results := analyzer.AnalyzeRepositories(repos)
			printResults(results)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	// Define the flags here
	rootCmd.Flags().StringVarP(&user, "user", "u", "", "GitHub username to analyze")
}

func printResults(results []*github.RepoStats) {
	fmt.Println("\n--- FINAL REPORT ---")
	// Print a header row
	fmt.Printf("%-30s | %-10s | %s\n", "REPOSITORY", "STARS", "FORKS")
	fmt.Println("------------------------------------------------------------")

	for _, stats := range results {
		if stats != nil {
			// %-30s adds padding to align columns perfectly
			fmt.Printf("%-30s | %-10d | %d\n", stats.Name, stats.StargazersCount, stats.ForksCount)
		}
	}
}
