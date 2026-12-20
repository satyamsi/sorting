#!/bin/sh
# Runs one experiment. Optional argument: which tests to run (default: all).
cd "$(dirname "$0")" || exit 1
bin=$(mktemp -d) || exit 1
trap 'rm -rf "$bin"' EXIT
if go vet -tags research ./... && go build -o "$bin/sort" ./cmd/sort &&
	go test -tags research -c -o "$bin/sorting.test" ./sorting &&
	"$bin/sorting.test" -test.timeout 60s -test.run "${1:-.}"
then
	echo "status:      pass"
else
	echo "status:      fail"
	exit 1
fi
