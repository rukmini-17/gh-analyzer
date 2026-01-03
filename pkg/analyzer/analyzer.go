package analyzer

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rukmini-17/gh-analyzer/pkg/github"
)

// AnalyzeRepositories takes a list of "owner/repo" strings and fetches them all in parallel
func AnalyzeRepositories(repos []string) []*github.RepoStats {
	start := time.Now()

	// 1. Create a channel to collect results safely from multiple threads
	resultChan := make(chan *github.RepoStats, len(repos))

	// 2. Use WaitGroup to track when all tasks are done
	var wg sync.WaitGroup

	fmt.Printf("Starting analysis of %d repositories...\n", len(repos))

	// 3. Loop through every repo and launch a "Goroutine" (background thread)
	for _, repoString := range repos {
		wg.Add(1) // Tell the group we are adding a task

		go func(name string) {
			defer wg.Done() // Tell the group we are done when this function exits

			parts := strings.Split(name, "/")
			if len(parts) != 2 {
				fmt.Printf("Invalid format: %s\n", name)
				return
			}

			// Fetch data
			stats, err := github.FetchRepoStatistics(parts[0], parts[1])
			if err != nil {
				fmt.Printf("Error fetching %s: %v\n", name, err)
				return
			}

			// Send success to the channel
			resultChan <- stats
		}(repoString)
	}

	// 4. Wait for all routines to finish, then close the channel
	wg.Wait()
	close(resultChan)

	// 5. Collect results into a slice
	var results []*github.RepoStats
	for stats := range resultChan {
		results = append(results, stats)
	}

	duration := time.Since(start)
	fmt.Printf("Analyzed %d repos in %v\n", len(results), duration)

	return results
}
