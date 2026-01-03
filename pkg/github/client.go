package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// RepoStats represents the data we want from GitHub
type RepoStats struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	StargazersCount int    `json:"stargazers_count"`
	ForksCount      int    `json:"forks_count"`
	OpenIssuesCount int    `json:"open_issues_count"`
}

// FetchRepoStatistics makes a GET request to the GitHub API
func FetchRepoStatistics(owner, repo string) (*RepoStats, error) {
	// 1. Construct the URL
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)

	// 2. Create the Request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 3. Set a User-Agent (Required by GitHub API)
	req.Header.Set("User-Agent", "gh-analyzer-cli")

	// 4. Execute the Request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() // Close connection when done

	// 5. Check for errors (e.g., 404 Not Found)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	// 6. Decode JSON into our Struct
	var stats RepoStats
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, err
	}

	return &stats, nil
}

// RepoDetails helps us decode the list of user repos
type RepoDetails struct {
	FullName string `json:"full_name"` // e.g., "rukmini-17/gh-analyzer"
}

// FetchUserRepos gets a list of public repositories for a user
func FetchUserRepos(username string) ([]string, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/repos?per_page=100", username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gh-analyzer-cli")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	// Decode the list of repos
	var repos []RepoDetails
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}

	// Extract just the "full_name" strings
	var repoNames []string
	for _, r := range repos {
		repoNames = append(repoNames, r.FullName)
	}

	return repoNames, nil
}
