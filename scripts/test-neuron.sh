#!/usr/bin/env bash
set -euo pipefail

test_name=TestNeuron404CompletesRefreshAndFlagsHealth
go test -count=1 -v -run "^${test_name}$" ./cmd/update-github-stars | tee "$RUNNER_TEMP/neuron.log"
# Go exits successfully even when the filter matches zero tests.
grep -q "^--- PASS: $test_name " "$RUNNER_TEMP/neuron.log"
