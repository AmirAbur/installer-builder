// Command ib builds Windows Installer (MSI) packages from a simple YAML
// project file.
package main

import (
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/AmirAbur/installer-builder/internal/build"
	"github.com/AmirAbur/installer-builder/internal/project"
	"github.com/AmirAbur/installer-builder/internal/wxs"
)

const usage = `ib - build Windows installers (MSI) from installer.yaml

Usage:
  ib init [dir]                      create a starter installer.yaml
  ib validate [-f installer.yaml]    check the project file
  ib generate [-f installer.yaml] [-o product.wxs]
                                     write the WiX source without building
  ib build [-f installer.yaml] [-o dist/<name>-<version>.msi]
                                     build the MSI
  ib guid                            print a new GUID
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = cmdInit(os.Args[2:])
	case "validate":
		err = cmdValidate(os.Args[2:])
	case "generate":
		err = cmdGenerate(os.Args[2:])
	case "build":
		err = cmdBuild(os.Args[2:])
	case "guid":
		fmt.Println(newGUID())
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", strings.ReplaceAll(err.Error(), "\n", "\nerror: "))
		os.Exit(1)
	}
}

func load(args []string, name string, out *string, outHelp string) (*project.Project, []wxs.InstalledFile, error) {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	file := fs.String("f", "installer.yaml", "project file")
	if out != nil {
		fs.StringVar(out, "o", "", outHelp)
	}
	fs.Parse(args)
	p, err := project.Load(*file)
	if err != nil {
		return nil, nil, err
	}
	files, err := wxs.CollectFiles(p)
	if err != nil {
		return nil, nil, err
	}
	return p, files, nil
}

func cmdValidate(args []string) error {
	p, files, err := load(args, "validate", nil, "")
	if err != nil {
		return err
	}
	if _, err := wxs.Generate(p, files); err != nil {
		return err
	}
	fmt.Printf("ok: %s %s, %d files\n", p.Product.Name, p.Product.Version, len(files))
	return nil
}

func cmdGenerate(args []string) error {
	var out string
	p, files, err := load(args, "generate", &out, "output .wxs file (default: stdout)")
	if err != nil {
		return err
	}
	src, err := wxs.Generate(p, files)
	if err != nil {
		return err
	}
	if out == "" {
		fmt.Print(src)
		return nil
	}
	return os.WriteFile(out, []byte(src), 0o644)
}

func cmdBuild(args []string) error {
	var out string
	p, files, err := load(args, "build", &out, "output .msi file")
	if err != nil {
		return err
	}
	src, err := wxs.Generate(p, files)
	if err != nil {
		return err
	}
	if out == "" {
		name := strings.Map(func(r rune) rune {
			if strings.ContainsRune(`<>:"/\|?* `, r) {
				return '-'
			}
			return r
		}, p.Product.Name)
		out = filepath.Join(p.Dir, "dist", fmt.Sprintf("%s-%s-%s.msi", name, p.Product.Version, p.Install.Arch))
	}
	patch, err := wxs.Patch(p)
	if err != nil {
		return err
	}
	if err := build.MSI(src, out, p.Install.Arch, patch); err != nil {
		return err
	}
	fmt.Printf("built %s (%d files)\n", out, len(files))
	return nil
}

const template = `# installer.yaml - describes the Windows installer to build.
product:
  name: My App
  manufacturer: My Company
  version: 1.0.0
  # Identifies this product across versions. Never change it.
  upgradeCode: "%s"
  description: My App installer
  # icon: assets/app.ico

install:
  scope: perMachine   # or perUser
  arch: x64           # or x86
  # folder: My Company\My App

files:
  - source: build/*         # a file, a folder or a glob
    dest: ""                # folder inside the install folder

shortcuts:
  - name: My App
    target: MyApp.exe
    location: startMenu     # or desktop

# services:
#   - name: MyAppAgent
#     displayName: My App Agent
#     exe: MyAppAgent.exe
#     start: auto

# Settable on the command line: msiexec /i MyApp.msi /qn SERVER_URL=https://...
# properties:
#   - name: SERVER_URL
#     default: https://localhost
`

func cmdInit(args []string) error {
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}
	path := filepath.Join(dir, "installer.yaml")
	if _, err := os.Stat(path); err == nil {
		return errors.New(path + " already exists")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(fmt.Sprintf(template, newGUID())), 0o644); err != nil {
		return err
	}
	fmt.Println("created", path)
	return nil
}

func newGUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]))
}
