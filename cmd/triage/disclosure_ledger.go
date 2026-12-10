package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

const disclosureLedgerFile = "submission-disclosures.json"

type disclosureLedger struct {
	Submissions map[string]disclosureRecord `json:"submissions"`
}

type disclosureRecord struct {
	Repository string               `json:"repository"`
	Kind       string               `json:"kind"`
	Number     int                  `json:"number"`
	URL        string               `json:"url"`
	UpdatedAt  string               `json:"updated_at"`
	Author     string               `json:"author"`
	AuthorID   int64                `json:"author_id"`
	Disclosure submissionDisclosure `json:"ai_disclosure"`
}

func disclosureKey(repository string, number int) string {
	return strings.ToLower(repository) + "#" + strconv.Itoa(number)
}

func readDisclosureLedger(path string) (disclosureLedger, error) {
	ledger := disclosureLedger{Submissions: make(map[string]disclosureRecord)}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ledger, nil
	}
	if err != nil {
		return ledger, err
	}
	if err := json.Unmarshal(data, &ledger); err != nil {
		return ledger, fmt.Errorf("decode disclosure ledger: %w", err)
	}
	if ledger.Submissions == nil {
		return ledger, fmt.Errorf("disclosure ledger is missing its submissions map")
	}
	return ledger, nil
}

func (ledger disclosureLedger) record(repository string, item candidate) bool {
	key := disclosureKey(repository, item.Number)
	existing := ledger.Submissions[key]
	if existing.UpdatedAt > item.UpdatedAt {
		return false
	}
	record := disclosureRecord{
		Repository: strings.ToLower(repository), Kind: item.Kind, Number: item.Number, URL: item.URL,
		UpdatedAt: item.UpdatedAt, Author: item.Author, AuthorID: item.AuthorID, Disclosure: *item.Disclosure,
	}
	if reflect.DeepEqual(record, existing) {
		return false
	}
	ledger.Submissions[key] = record
	return true
}

func mergeDisclosureLedger(path, repository string, submissions []candidate) error {
	if len(submissions) == 0 {
		return nil
	}
	// The separate lock file stays in place across atomic ledger replacement.
	lock := flock.New(path + ".lock")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	locked, err := lock.TryLockContext(ctx, 25*time.Millisecond)
	if err != nil {
		return fmt.Errorf("lock disclosure ledger: %w", err)
	}
	if !locked {
		return fmt.Errorf("could not lock disclosure ledger")
	}
	defer lock.Unlock()

	ledger, err := readDisclosureLedger(path)
	if err != nil {
		return err
	}
	changed := false
	for _, item := range submissions {
		if ledger.record(repository, item) {
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return writeDisclosureLedger(path, ledger)
}

// Write the complete snapshot before replacing the ledger so a failed poll
// cannot truncate earlier observations.
func writeDisclosureLedger(path string, ledger disclosureLedger) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".submission-disclosures-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(ledger); err != nil {
		file.Close()
		return err
	}
	if err := file.Chmod(0644); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
