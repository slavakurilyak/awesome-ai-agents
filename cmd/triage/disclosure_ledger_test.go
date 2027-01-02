package main

import (
	"path/filepath"
	"testing"
)

func TestDisclosureLedgerReplacesEditedDeclarations(t *testing.T) {
	path := filepath.Join(t.TempDir(), disclosureLedgerFile)
	ledger, err := readDisclosureLedger(path)
	if err != nil {
		t.Fatal(err)
	}
	first := assessSubmissionDisclosure("## AI disclosure\nAI was used\nCursor | model not shown")
	issue := candidate{Kind: "issue", Number: 1, URL: "https://github.com/Test/Repo/issues/1",
		Author: "example-user", AuthorID: 456, UpdatedAt: "2026-12-10T09:00:00Z", Disclosure: &first}
	ledger.record("Test/Repo", issue)
	ledger.record("test/repo", issue)

	pr := issue
	pr.Kind, pr.Number = "pull_request", 2
	pr.URL = "https://github.com/Test/Repo/pull/2"
	ledger.record("Test/Repo", pr)

	edited := issue
	pending := assessSubmissionDisclosure("## AI disclosure\nAI was used\nCursor")
	edited.Disclosure = &pending
	edited.UpdatedAt = "2026-12-10T09:01:00Z"
	ledger.record("Test/Repo", edited)
	ledger.record("Test/Repo", issue)

	if err := writeDisclosureLedger(path, ledger); err != nil {
		t.Fatal(err)
	}
	got, err := readDisclosureLedger(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Submissions) != 2 {
		t.Fatalf("expected one record per submission, got %d", len(got.Submissions))
	}
	issueRecord := got.Submissions["test/repo#1"]
	if issueRecord.AuthorID != issue.AuthorID || issueRecord.Author != issue.Author || issueRecord.URL != issue.URL {
		t.Fatalf("unexpected provenance: %+v", issueRecord)
	}
	if issueRecord.Disclosure.Status != disclosureIncomplete || len(issueRecord.Disclosure.Tools) != 0 {
		t.Fatalf("incomplete edit left stale attribution: %+v", issueRecord.Disclosure)
	}
	if prRecord := got.Submissions["test/repo#2"]; prRecord.Disclosure.Status != disclosureComplete || len(prRecord.Disclosure.Tools) != 1 {
		t.Fatalf("issue edit affected independent PR disclosure: %+v", prRecord)
	}
}

func TestConcurrentDisclosureLedgerMergesPreserveBothSubmissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), disclosureLedgerFile)
	declared := assessSubmissionDisclosure("## AI disclosure\nAI was not used")
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, number := range []int{1, 2} {
		go func() {
			<-start
			item := candidate{Number: number, UpdatedAt: "2026-12-10T09:00:00Z", Disclosure: &declared}
			done <- mergeDisclosureLedger(path, "example/repo", []candidate{item})
		}()
	}
	close(start)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	ledger, err := readDisclosureLedger(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(ledger.Submissions) != 2 {
		t.Fatalf("concurrent update lost a submission: %+v", ledger.Submissions)
	}
}
