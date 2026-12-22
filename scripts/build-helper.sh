#!/bin/sh
# Rebuilds the helper program that installers embed to run "actions".
# Run after changing cmd/ib-run, and commit the result.
set -e
cd "$(dirname "$0")/.."
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w -buildid=" -o internal/runner/ib-run.exe ./cmd/ib-run
ls -l internal/runner/ib-run.exe
