package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

var errRateLimit = errors.New("GitHub rate limit persisted after retries")

func doWithRateLimit(client *http.Client, req *http.Request, sleep func(time.Duration)) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		exhausted := resp.Header.Get("X-RateLimit-Remaining") == "0"
		retry := resp.Header.Get("Retry-After")
		if resp.StatusCode == http.StatusForbidden && !exhausted && retry == "" &&
			!bytes.Contains(bytes.ToLower(body), []byte("rate limit")) {
			resp.Body = io.NopCloser(bytes.NewReader(body))
			return resp, nil
		}
		if attempt >= 4 {
			return nil, errRateLimit
		}
		delay := time.Minute << attempt
		if seconds, err := strconv.ParseInt(retry, 10, 32); err == nil && seconds >= 0 {
			delay = time.Duration(seconds+1) * time.Second
		}
		if exhausted {
			if reset, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
				delay = max(delay, time.Until(time.Unix(reset+2, 0)))
			}
		}
		fmt.Fprintf(os.Stderr, "GitHub HTTP %d rate limit, retry %d in %s\n", resp.StatusCode, attempt+1, delay)
		sleep(delay)
	}
}
