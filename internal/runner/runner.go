// Package runner holds the prebuilt helper program (cmd/ib-run) that
// installers embed to run commands during an installation.
// Rebuild it with scripts/build-helper.sh.
package runner

import _ "embed"

// Exe is ib-run.exe, built for 64-bit Windows.
//
//go:embed ib-run.exe
var Exe []byte
