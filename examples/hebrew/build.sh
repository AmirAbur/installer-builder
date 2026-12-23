#!/bin/sh
# Builds the Hebrew example. It installs the files of examples/demo, so
# that one is built first.
set -e
cd "$(dirname "$0")"
../demo/build.sh
go run ../../cmd/ib build
