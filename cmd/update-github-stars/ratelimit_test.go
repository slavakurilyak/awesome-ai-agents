package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRateLimitRetry(t *testing.T) {
	reset := strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)
	for _, test := range []struct {
		name    string
		code    int
		headers map[string]string
		body    string
		minWait time.Duration
	}{
		{"primary", 403, map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": reset}, "", time.Hour},
		{"retry after", 429, map[string]string{"Retry-After": "10"}, "", 10 * time.Second},
		{"secondary", 403, nil, "secondary rate limit", time.Minute},
		{"permission denied", 403, nil, "forbidden", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				resp := &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(test.body))}
				if calls == 1 {
					resp.StatusCode = test.code
					for key, value := range test.headers {
						resp.Header.Set(key, value)
					}
				}
				return resp, nil
			})}
			req, _ := http.NewRequest("GET", "https://api.github.com/repos/example/project", nil)
			var waited time.Duration
			resp, err := doWithRateLimit(client, req, func(d time.Duration) { waited += d })
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if test.minWait == 0 {
				if calls != 1 || waited != 0 || resp.StatusCode != 403 {
					t.Fatal("retried a permission error")
				}
			} else if calls != 2 || waited < test.minWait || resp.StatusCode != 200 {
				t.Fatalf("calls=%d delay=%s status=%d", calls, waited, resp.StatusCode)
			}
		})
	}
}

func TestRateLimitStops(t *testing.T) {
	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 429, Body: http.NoBody}, nil
	})}
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/example/project", nil)
	var waits []time.Duration
	_, err := doWithRateLimit(client, req, func(d time.Duration) { waits = append(waits, d) })
	if err != errRateLimit || len(waits) != 4 || waits[3] != 8*time.Minute {
		t.Fatalf("waits=%v err=%v", waits, err)
	}
}
