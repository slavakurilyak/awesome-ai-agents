// Command triage supports maintainer review of open GitHub issues and pull
// requests. It never writes to GitHub.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"awesome-ai-agents/internal/projectdata"
)

var repoID = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

type candidate struct {
	Kind       string                `json:"kind"`
	Number     int                   `json:"number"`
	Title      string                `json:"title"`
	URL        string                `json:"url"`
	CreatedAt  string                `json:"created_at"`
	UpdatedAt  string                `json:"updated_at"`
	Author     string                `json:"author"`
	AuthorID   int64                 `json:"author_id"`
	Labels     []string              `json:"labels"`
	Body       string                `json:"body"`
	Disclosure *submissionDisclosure `json:"ai_disclosure,omitempty"`
}

type triageState struct {
	LastProcessedAt string `json:"last_processed_at"`
}

func main() {
	var err error
	root := projectdata.Root()
	if len(os.Args) < 2 {
		err = errors.New("usage: go run ./cmd/triage {activity|fetch|disclosure|ack RFC3339-cursor}")
	} else {
		switch os.Args[1] {
		case "activity":
			err = activityReport(root, os.Stdin, time.Now().UTC())
		case "fetch":
			err = fetch(root)
		case "disclosure":
			err = disclosure(root, os.Args[2:])
		case "ack":
			if len(os.Args) != 3 {
				err = errors.New("ack requires the next_cursor returned by fetch")
			} else {
				err = acknowledge(root, os.Args[2])
			}
		default:
			err = fmt.Errorf("unknown command %q; expected activity, fetch, disclosure, or ack", os.Args[1])
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

func fetch(root string) error {
	repository := os.Getenv("GITHUB_REPOSITORY")
	if repository == "" {
		repository = "slavakurilyak/awesome-ai-agents"
	}
	if !repoID.MatchString(repository) {
		return errors.New("GITHUB_REPOSITORY must be owner/repo")
	}
	return fetchRepository(root, repository, &http.Client{Timeout: 30 * time.Second}, os.Stdout)
}

func fetchRepository(root, repository string, client *http.Client, output io.Writer) error {
	statePath := filepath.Join(root, ".curation-triage-state.json")
	state := triageState{}
	if bytes, err := os.ReadFile(statePath); err == nil {
		if err := json.Unmarshal(bytes, &state); err != nil {
			return fmt.Errorf("decode triage state: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	query := url.Values{"state": {"open"}, "per_page": {"100"}, "sort": {"updated"}, "direction": {"asc"}}
	if state.LastProcessedAt != "" {
		cursor, err := time.Parse(time.RFC3339, state.LastProcessedAt)
		if err != nil {
			return fmt.Errorf("invalid stored triage cursor: %w", err)
		}
		state.LastProcessedAt = cursor.UTC().Format(time.RFC3339)
		query.Set("state", "all")
		// GitHub's since filter is exclusive. Read the cursor second again
		// for disclosure capture in case the submission was edited within it.
		query.Set("since", cursor.Add(-time.Second).UTC().Format(time.RFC3339))
	}

	var submissions []candidate
	nextCursor := state.LastProcessedAt
	token := projectdata.GitHubToken(root)
	items := make([]candidate, 0)
	for page := 1; ; page++ {
		query.Set("page", fmt.Sprint(page))
		endpoint := fmt.Sprintf("https://api.github.com/repos/%s/issues?%s", repository, query.Encode())
		request, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		request.Header.Set("Accept", "application/vnd.github+json")
		request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		if response.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
			response.Body.Close()
			return fmt.Errorf("GitHub issues API HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(body)))
		}
		var pageItems []struct {
			Number    int    `json:"number"`
			Title     string `json:"title"`
			HTMLURL   string `json:"html_url"`
			CreatedAt string `json:"created_at"`
			UpdatedAt string `json:"updated_at"`
			State     string `json:"state"`
			Body      string `json:"body"`
			Pull      *any   `json:"pull_request"`
			User      struct {
				ID    int64  `json:"id"`
				Login string `json:"login"`
			} `json:"user"`
			Labels []struct {
				Name string `json:"name"`
			} `json:"labels"`
		}
		err = json.NewDecoder(response.Body).Decode(&pageItems)
		response.Body.Close()
		if err != nil {
			return err
		}
		for _, item := range pageItems {
			if state.LastProcessedAt != "" && item.UpdatedAt < state.LastProcessedAt {
				continue
			}
			if item.UpdatedAt > nextCursor {
				nextCursor = item.UpdatedAt
			}
			kind := "issue"
			if item.Pull != nil {
				kind = "pull_request"
			}
			labels := make([]string, 0, len(item.Labels))
			for _, label := range item.Labels {
				labels = append(labels, label.Name)
			}
			submission := candidate{
				Kind: kind, Number: item.Number, Title: item.Title, URL: item.HTMLURL,
				CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
				Author: item.User.Login, AuthorID: item.User.ID, Labels: labels, Body: item.Body,
			}
			assessment := assessSubmissionDisclosure(item.Body)
			submission.Disclosure = &assessment
			submissions = append(submissions, submission)
			if item.State == "open" && item.UpdatedAt > state.LastProcessedAt {
				items = append(items, submission)
			}
		}
		if len(pageItems) < 100 {
			break
		}
	}
	if err := mergeDisclosureLedger(filepath.Join(root, disclosureLedgerFile), repository, submissions); err != nil {
		return fmt.Errorf("update disclosure ledger: %w", err)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt == items[j].UpdatedAt {
			return items[i].Number < items[j].Number
		}
		return items[i].UpdatedAt < items[j].UpdatedAt
	})
	return json.NewEncoder(output).Encode(map[string]any{
		"repository": repository, "previous_cursor": state.LastProcessedAt,
		"next_cursor": nextCursor, "open_items": items,
	})
}

func acknowledge(root, cursor string) error {
	if _, err := time.Parse(time.RFC3339, cursor); err != nil {
		return fmt.Errorf("invalid triage cursor: %w", err)
	}
	return writeJSON(filepath.Join(root, ".curation-triage-state.json"), triageState{LastProcessedAt: cursor})
}

func writeJSON(path string, value any) error {
	bytes, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(bytes, '\n'), 0644)
}
