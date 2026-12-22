#!/bin/sh
# Builds the demo Windows programs and then the demo installer.
set -e
cd "$(dirname "$0")"
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui -s -w" -o app/bin/DemoApp.exe ./src/demoapp
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o app/bin/DemoAgent.exe ./src/demoagent
go run ../../cmd/ib build
