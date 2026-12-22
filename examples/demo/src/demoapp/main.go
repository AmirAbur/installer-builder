//go:build windows

// Demo App: shows the settings the installer wrote to the registry.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

func main() {
	text := "Demo App is installed.\n\n"
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `Software\Demo Co\Demo App`, registry.QUERY_VALUE)
	if err != nil {
		text += "Could not read settings: " + err.Error()
	} else {
		defer k.Close()
		for _, name := range []string{"Version", "InstallFolder", "SERVER_URL", "Edition"} {
			v, _, _ := k.GetStringValue(name)
			text += fmt.Sprintf("%s = %s\n", name, v)
		}
	}
	// config.json is written by scripts\configure.ps1 during installation.
	config, err := os.ReadFile(filepath.Join(os.Getenv("ProgramData"), `Demo Co\Demo App\config.json`))
	if err != nil {
		text += "\nconfig.json: not found (the install script did not run)"
	} else {
		text += "\nconfig.json written by the install script:\n" + strings.TrimPrefix(string(config), "\ufeff")
	}
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("Demo App")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40)
}
