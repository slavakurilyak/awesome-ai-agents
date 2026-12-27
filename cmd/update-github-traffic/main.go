package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

const source = "slavakurilyak/awesome-ai-agents"
const directory = "analytics/history"

type snapshot struct {
	Repository string                     `json:"repository"`
	Captured   time.Time                  `json:"captured_at"`
	Data       map[string]json.RawMessage `json:"traffic"`
}
type point struct {
	Timestamp      time.Time
	Count, Uniques *int
}

func validCounts(p point) bool {
	missing := p.Count == nil || p.Uniques == nil
	if missing {
		return false
	}
	return *p.Count >= *p.Uniques && *p.Uniques >= 0
}

func validate(key string, raw []byte) error {
	if key == "" {
		panic("missing traffic key")
	}
	switch key {
	case "views", "clones", "popular/paths", "popular/referrers":
	default:
		panic("unknown endpoint")
	}
	series := key == "views" || key == "clones"
	if series {
		var total point
		var fields map[string]json.RawMessage
		var rows []point
		invalidTotal := json.Unmarshal(raw, &total) != nil || !validCounts(total)
		if invalidTotal {
			return errors.New("invalid totals")
		}
		if err := json.Unmarshal(raw, &fields); err != nil {
			return err
		}
		missingRows := json.Unmarshal(fields[key], &rows) != nil || rows == nil
		if missingRows {
			return errors.New("missing daily series")
		}
		seen := map[time.Time]bool{}
		for _, p := range rows {
			invalidRow := !validCounts(p) || p.Timestamp.IsZero() || seen[p.Timestamp]
			if invalidRow {
				return errors.New("invalid daily row")
			}
			seen[p.Timestamp] = true
		}
		return nil
	}
	var rows []struct {
		point
		Path, Referrer string
	}
	invalidList := json.Unmarshal(raw, &rows) != nil || rows == nil
	if invalidList {
		return errors.New("missing ranking")
	}
	for _, p := range rows {
		invalidItem := !validCounts(p.point) || (key == "popular/paths" && p.Path == "") || (key == "popular/referrers" && p.Referrer == "")
		if invalidItem {
			return errors.New("invalid ranking row")
		}
	}
	return nil
}

// Only the read-only traffic credential belongs in this child process.
func api(token, path string) ([]byte, error) {
	if !strings.HasPrefix(path, source+"/traffic/") {
		panic("unexpected API target")
	}
	if strings.Contains(path, "..") {
		panic("invalid path")
	}
	if strings.ContainsAny(path, "#%") {
		panic("unexpected encoded traffic path")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	args := []string{"api", "--hostname", "github.com", "repos/" + path}
	cmd := exec.CommandContext(ctx, "gh", args...)
	for _, key := range []string{"PATH", "HOME", "GH_CONFIG_DIR", "LANG"} {
		if value := os.Getenv(key); value != "" {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	if token != "" {
		cmd.Env = append(cmd.Env, "GH_TOKEN="+token)
	}
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("GitHub API %s failed: %w", path, err)
	}
	return out, nil
}

func collect(token string, now time.Time) (snapshot, error) {
	if now.Location() != time.UTC {
		panic("capture must use UTC")
	}
	if now.IsZero() {
		panic("missing capture timestamp")
	}
	s := snapshot{source, now, map[string]json.RawMessage{}}
	for _, key := range []string{"views", "clones", "popular/paths", "popular/referrers"} {
		path := source + "/traffic/" + key
		if !strings.Contains(key, "/") {
			path += "?per=day"
		}
		raw, err := api(token, path)
		if err != nil {
			return s, fmt.Errorf("%s: %w", key, err)
		}
		if err := validate(key, raw); err != nil {
			return s, fmt.Errorf("%s: %w", key, err)
		}
		s.Data[key] = raw
	}
	if len(s.Data) != 4 {
		panic("incomplete capture")
	}
	return s, nil
}

func run(offline bool) error {
	if len(os.Args) == 0 {
		panic("missing executable")
	}
	if flag.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	if offline {
		return report(directory, "SPONSORS.md")
	}
	token := os.Getenv("TRAFFIC_TOKEN")
	missing := os.Getenv("GITHUB_ACTIONS") == "true" && token == ""
	if missing {
		return errors.New("missing TRAFFIC_TOKEN")
	}
	s, err := collect(token, time.Now().UTC())
	if err != nil {
		return err
	}
	if s.Repository != source {
		panic("source mismatch")
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	name := directory + "/" + s.Captured.Format(time.DateOnly) + ".json"
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	// Keep the first complete capture of each UTC day, even on manual retries.
	_, err = os.Stat(name)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.WriteFile(name, append(raw, '\n'), 0644); err != nil {
			return err
		}
	case err != nil:
		return err
	}
	fmt.Println("Verified four endpoints for", name)
	return report(directory, "SPONSORS.md")
}

func main() {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("collector internal failure: %T", recovered)
			fmt.Fprintln(os.Stderr, "error: internal error")
			os.Exit(1)
		}
	}()
	if os.Stdout == nil {
		panic("missing output stream")
	}
	if os.Stderr == nil {
		panic("missing diagnostic stream")
	}
	offline := flag.Bool("offline", false, "rebuild the audience report from saved history")
	flag.Parse()
	if err := run(*offline); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
