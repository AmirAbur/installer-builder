//go:build windows

// Command ib-run runs one command during an installation, without showing
// a console window, and appends its output to a log file. The installer
// embeds it and starts it for each entry under "actions" in installer.yaml.
//
//	ib-run.exe [--log FILE] [--name NAME] [--no-echo] -- COMMAND LINE
//
// It exits with the command's exit code, which tells Windows Installer
// whether the action succeeded.
//
// "ib-run.exe --watch NEXT" is something else: see watch.go.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/windows"
)

const createNoWindow = 0x08000000

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) == 3 && os.Args[1] == "--watch" {
		return watch(os.Args[2])
	}
	var logPath, name string
	echo := true
	args := os.Args[1:]
	for len(args) > 0 && args[0] != "--" {
		switch args[0] {
		case "--log":
			if len(args) > 1 {
				logPath, args = args[1], args[1:]
			}
		case "--name":
			if len(args) > 1 {
				name, args = args[1], args[1:]
			}
		case "--no-echo":
			echo = false
		}
		args = args[1:]
	}

	// The command is taken from the raw command line, after " -- ", so its
	// own quoting reaches the program untouched.
	raw := windows.UTF16PtrToString(windows.GetCommandLine())
	_, command, found := strings.Cut(raw, " -- ")
	command = strings.TrimSpace(command)

	var out io.Writer = io.Discard
	if logPath != "" {
		os.MkdirAll(filepath.Dir(logPath), 0o755)
		if f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			defer f.Close()
			if info, err := f.Stat(); err == nil && info.Size() == 0 {
				f.WriteString("\ufeff") // tells Notepad and others it is UTF-8
			}
			out = f
		}
	}
	logf := func(format string, a ...any) {
		fmt.Fprintf(out, "[%s] %s: %s\r\n", time.Now().Format("2006-01-02 15:04:05"), name, fmt.Sprintf(format, a...))
	}

	if !found || command == "" {
		logf("no command given")
		return 2
	}
	if echo {
		logf("running: %s", command)
	} else {
		logf("running (command hidden because it holds a secret)")
	}

	program := firstToken(command)
	path, err := exec.LookPath(program)
	if err != nil {
		logf("cannot find %q: %v", program, err)
		return 1
	}
	output := &oemWriter{out}
	cmd := &exec.Cmd{
		Path:   path,
		Stdout: output,
		Stderr: output,
		SysProcAttr: &syscall.SysProcAttr{
			CmdLine:       command,
			HideWindow:    true,
			CreationFlags: createNoWindow,
		},
	}
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		logf("finished")
		return 0
	case errors.As(err, &exit):
		logf("failed with exit code %d", exit.ExitCode())
		return exit.ExitCode()
	default:
		logf("could not run: %v", err)
		return 1
	}
}

// oemWriter turns a program's output into UTF-8. Console programs write in
// the system's OEM codepage; output that is already UTF-8 is kept.
type oemWriter struct{ w io.Writer }

func (o *oemWriter) Write(p []byte) (int, error) {
	const cpOEM = 1
	if len(p) == 0 || utf8.Valid(p) {
		return o.w.Write(p)
	}
	wide := make([]uint16, len(p))
	n, err := windows.MultiByteToWideChar(cpOEM, 0, &p[0], int32(len(p)), &wide[0], int32(len(wide)))
	if err != nil {
		return o.w.Write(p)
	}
	if _, err := io.WriteString(o.w, windows.UTF16ToString(wide[:n])); err != nil {
		return 0, err
	}
	return len(p), nil
}

// firstToken returns the program name at the start of a command line,
// without its quotes.
func firstToken(command string) string {
	if strings.HasPrefix(command, `"`) {
		if end := strings.Index(command[1:], `"`); end >= 0 {
			return command[1 : 1+end]
		}
		return command[1:]
	}
	if i := strings.IndexAny(command, " \t"); i >= 0 {
		return command[:i]
	}
	return command
}
