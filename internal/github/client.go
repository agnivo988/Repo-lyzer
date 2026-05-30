package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Client handles GitHub API requests
type Client struct {
	http  *http.Client
	token string
	ctx   context.Context
}

// User represents a GitHub user
type User struct {
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

// NewClient creates a new GitHub API client
func NewClient() *Client {
	return &Client{
		http:  &http.Client{Timeout: 30 * time.Second},
		token: os.Getenv("GITHUB_TOKEN"),
		ctx:   context.Background(),
	}
}

// SetContext sets the context used to cancel in-flight HTTP requests.
func (c *Client) SetContext(ctx context.Context) {
	if ctx == nil {
		c.ctx = context.Background()
		return
	}
	c.ctx = ctx
}

// HasToken returns true if a GitHub token is configured
func (c *Client) HasToken() bool {
	return c.token != ""
}

// SetToken sets the GitHub token for authentication
func (c *Client) SetToken(token string) {
	c.token = token
}

// get performs a GET request to the GitHub API and decodes the JSON response.
// It handles authentication and provides detailed error messages for rate limiting.
func (c *Client) get(url string, target interface{}) error {
	req, err := http.NewRequestWithContext(c.ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/vnd.github+json")

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	// Handle rate limiting and forbidden states securely
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == 429 {
		remaining := resp.Header.Get("X-RateLimit-Remaining")
		resetTime := resp.Header.Get("X-RateLimit-Reset")

		if remaining == "0" || resp.StatusCode == 429 {
			resetUnix, _ := strconv.ParseInt(resetTime, 10, 64)
			resetAt := time.Unix(resetUnix, 0)
			waitTime := time.Until(resetAt)

			if c.token == "" {
				return fmt.Errorf("🔴 Rate limit exceeded! Resets in %s\n"+
					"Tip: Set GITHUB_TOKEN env variable for 5000 requests/hour (vs 60 unauthenticated)",
					formatDuration(waitTime))
			}
			return fmt.Errorf("🔴 Rate limit exceeded! Resets in %s", formatDuration(waitTime))
		}
		
		// Fallback protective validation gate for other 403 scenarios
		return fmt.Errorf("access forbidden (Status 403): the request was rejected by GitHub API or requires extended permissions")
	}

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("repository not found or inaccessible — it may be private or you may not have permission")
	}

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("authentication failed (check your GITHUB_TOKEN)")
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub API error: %s", resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	if d < 0 {
		return "now"
	}
	if d < time.Minute {
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	}
	return fmt.Sprintf("%d min %d sec", int(d.Minutes()), int(d.Seconds())%60)
}

// GetUser fetches the authenticated user
func (c *Client) GetUser() (*User, error) {
	var u User
	err := c.get("https://api.github.com/user", &u)
	return &u, err
}

// GetUserByLogin fetches a user by their login/username
func (c *Client) GetUserByLogin(login string) (*User, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s", login)
	var u User
	err := c.get(url, &u)
	return &u, err
}

// GetFileContent fetches the content of a file from a repository
// Returns the base64 encoded content
func (c *Client) GetFileContent(owner, repo, path string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, repo, path)

	var result struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}

	if err := c.get(url, &result); err != nil {
		return "", err
	}

	// GitHub returns content with newlines, remove them for proper base64 decoding
	content := result.Content
	content = strings.ReplaceAll(content, "\n", "")

	return content, nil
}