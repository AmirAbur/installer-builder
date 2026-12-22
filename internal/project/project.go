// Package project defines the installer project file (installer.yaml):
// its schema, loading and validation.
package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Project is the root of an installer.yaml file.
type Project struct {
	Product    Product    `yaml:"product"`
	Install    Install    `yaml:"install"`
	Files      []FileSet  `yaml:"files"`
	Shortcuts  []Shortcut `yaml:"shortcuts"`
	Registry   []Registry `yaml:"registry"`
	Services   []Service  `yaml:"services"`
	Properties []Property `yaml:"properties"`
	Wizard     Wizard     `yaml:"wizard"`
	Actions    []Action   `yaml:"actions"`

	// Dir is the directory of the project file; relative paths resolve from it.
	Dir string `yaml:"-"`
}

type Product struct {
	Name         string `yaml:"name"`
	Manufacturer string `yaml:"manufacturer"`
	Version      string `yaml:"version"`
	// UpgradeCode identifies the product across versions. Generated once by
	// `ib init` and must never change, or upgrades stop replacing old versions.
	UpgradeCode string `yaml:"upgradeCode"`
	Description string `yaml:"description"`
	Icon        string `yaml:"icon"`
}

type Install struct {
	// Scope is perMachine (default, needs admin) or perUser.
	Scope string `yaml:"scope"`
	// Arch is x64 (default) or x86.
	Arch string `yaml:"arch"`
	// Folder name under Program Files. Defaults to Manufacturer\Name.
	Folder string `yaml:"folder"`
}

// FileSet copies files matching Source (a file, a directory or a glob,
// relative to the project file) into Dest (relative to the install folder).
type FileSet struct {
	Source string `yaml:"source"`
	Dest   string `yaml:"dest"`
}

type Shortcut struct {
	Name string `yaml:"name"`
	// Target is the installed file, relative to the install folder (e.g. bin/app.exe).
	Target    string `yaml:"target"`
	Arguments string `yaml:"arguments"`
	// Location is startMenu (default) or desktop.
	Location string `yaml:"location"`
}

type Registry struct {
	// Root is HKLM or HKCU. Defaults to HKLM for perMachine, HKCU for perUser.
	Root  string `yaml:"root"`
	Key   string `yaml:"key"`
	Name  string `yaml:"name"`
	Value string `yaml:"value"`
	// Type is string (default) or integer.
	Type string `yaml:"type"`
}

type Service struct {
	Name        string `yaml:"name"`
	DisplayName string `yaml:"displayName"`
	Description string `yaml:"description"`
	// Exe is the installed service executable, relative to the install folder.
	Exe       string `yaml:"exe"`
	Arguments string `yaml:"arguments"`
	// Start is auto (default), demand or disabled.
	Start string `yaml:"start"`
	// Account is LocalSystem (default), LocalService or NetworkService.
	Account string `yaml:"account"`
}

// Wizard configures the screens shown when the installer runs with a UI
// (a double-click). Silent installs (msiexec /qn) never show them.
type Wizard struct {
	// Enabled turns the wizard on; default true. When false the installer
	// shows only a small progress window.
	Enabled *bool `yaml:"enabled"`
	// License is an optional .rtf or .txt file. When set, the wizard has a
	// license page that must be accepted.
	License string `yaml:"license"`
	// ChooseFolder adds a page to pick the install folder; default true.
	ChooseFolder *bool `yaml:"chooseFolder"`
}

// On reports whether the wizard is enabled.
func (w Wizard) On() bool { return w.Enabled == nil || *w.Enabled }

// ChooseFolderOn reports whether the wizard has the folder page.
func (w Wizard) ChooseFolderOn() bool { return w.ChooseFolder == nil || *w.ChooseFolder }

// Property is a public installer property that can be set on the command
// line for silent installs (msiexec /i app.msi SERVER_URL=https://...).
// Its value is stored in the registry so the application can read it.
type Property struct {
	Name    string `yaml:"name"`
	Default string `yaml:"default"`
	// Prompt, when set, adds a field for this property to the wizard,
	// with this text as its label.
	Prompt string `yaml:"prompt"`
	// Required makes the wizard refuse to continue while the field is empty.
	Required bool `yaml:"required"`
	// Secret hides the value from the installer log, and it is not stored
	// in the registry (it is only available during the install).
	Secret bool `yaml:"secret"`
}

// Action is a command the installer runs, hidden and with administrator
// rights (for a perMachine install). Its output goes to install.log under
// ProgramData\<manufacturer>\<product>. The command may use installer
// values such as [INSTALLFOLDER] and the project's properties.
type Action struct {
	Name string `yaml:"name"`
	// When is install (default: after the files are copied and before the
	// services start; also on upgrade and repair), afterStart (after the
	// services have started) or uninstall (on removal, not on upgrade,
	// after the services stop and before the files are deleted).
	When string `yaml:"when"`
	Run  string `yaml:"run"`
	// Undo is an optional command that runs if the installation fails
	// after Run has finished, to take back what Run did.
	Undo string `yaml:"undo"`
	// IgnoreErrors lets the installation continue when Run fails.
	IgnoreErrors bool `yaml:"ignoreErrors"`
}

// Load reads and validates a project file.
func Load(path string) (*Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Project
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	p.Dir = filepath.Dir(abs)
	p.applyDefaults()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &p, nil
}

func (p *Project) applyDefaults() {
	if p.Install.Scope == "" {
		p.Install.Scope = "perMachine"
	}
	if p.Install.Arch == "" {
		p.Install.Arch = "x64"
	}
	if p.Install.Folder == "" {
		p.Install.Folder = strings.TrimSpace(p.Product.Manufacturer) + `\` + strings.TrimSpace(p.Product.Name)
	}
	for i := range p.Shortcuts {
		if p.Shortcuts[i].Location == "" {
			p.Shortcuts[i].Location = "startMenu"
		}
	}
	for i := range p.Registry {
		if p.Registry[i].Root == "" {
			p.Registry[i].Root = p.DefaultRegistryRoot()
		}
		if p.Registry[i].Type == "" {
			p.Registry[i].Type = "string"
		}
	}
	for i := range p.Actions {
		if p.Actions[i].When == "" {
			p.Actions[i].When = "install"
		}
	}
	for i := range p.Services {
		s := &p.Services[i]
		if s.Start == "" {
			s.Start = "auto"
		}
		if s.Account == "" {
			s.Account = "LocalSystem"
		}
		if s.DisplayName == "" {
			s.DisplayName = s.Name
		}
	}
}

// MaxActions is how many actions a project may have; they share a fixed
// range of positions in the install sequence.
const MaxActions = 10

// DefaultRegistryRoot is the hive that matches the install scope.
func (p *Project) DefaultRegistryRoot() string {
	if p.Install.Scope == "perUser" {
		return "HKCU"
	}
	return "HKLM"
}

var (
	guidRe       = regexp.MustCompile(`^\{?[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}?$`)
	propNameRe   = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	actionNameRe = regexp.MustCompile(`^[A-Za-z0-9_]{1,40}$`)
	svcNameRe    = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
)

// Validate checks the project and returns every problem found, not just the first.
func (p *Project) Validate() error {
	var errs []error
	add := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	if strings.TrimSpace(p.Product.Name) == "" {
		add("product.name is required")
	}
	if strings.TrimSpace(p.Product.Manufacturer) == "" {
		add("product.manufacturer is required")
	}
	if err := ValidateVersion(p.Product.Version); err != nil {
		add("product.version: %v", err)
	}
	if !guidRe.MatchString(p.Product.UpgradeCode) {
		add("product.upgradeCode must be a GUID (run `ib guid` to make one); keep it the same for every version")
	}
	if p.Product.Icon != "" {
		if _, err := os.Stat(p.Abs(p.Product.Icon)); err != nil {
			add("product.icon: %v", err)
		}
	}

	if p.Install.Scope != "perMachine" && p.Install.Scope != "perUser" {
		add("install.scope must be perMachine or perUser, not %q", p.Install.Scope)
	}
	if p.Install.Arch != "x64" && p.Install.Arch != "x86" {
		add("install.arch must be x64 or x86, not %q", p.Install.Arch)
	}
	if err := checkRelPath(p.Install.Folder); err != nil {
		add("install.folder: %v", err)
	}

	if len(p.Files) == 0 {
		add("files: at least one file set is required")
	}
	for i, f := range p.Files {
		if f.Source == "" {
			add("files[%d].source is required", i)
		}
		if f.Dest != "" {
			if err := checkRelPath(f.Dest); err != nil {
				add("files[%d].dest: %v", i, err)
			}
		}
	}

	for i, s := range p.Shortcuts {
		if s.Name == "" {
			add("shortcuts[%d].name is required", i)
		}
		if s.Target == "" {
			add("shortcuts[%d].target is required", i)
		}
		if s.Location != "startMenu" && s.Location != "desktop" {
			add("shortcuts[%d].location must be startMenu or desktop", i)
		}
	}

	for i, r := range p.Registry {
		if r.Root != "HKLM" && r.Root != "HKCU" {
			add("registry[%d].root must be HKLM or HKCU", i)
		}
		if p.Install.Scope == "perUser" && r.Root == "HKLM" {
			add("registry[%d]: a perUser install cannot write HKLM", i)
		}
		if r.Key == "" {
			add("registry[%d].key is required", i)
		}
		switch r.Type {
		case "string":
		case "integer":
			if _, err := strconv.ParseInt(r.Value, 10, 32); err != nil && !strings.HasPrefix(r.Value, "[") {
				add("registry[%d].value must be an integer", i)
			}
		default:
			add("registry[%d].type must be string or integer", i)
		}
	}

	seenSvc := map[string]bool{}
	for i, s := range p.Services {
		if !svcNameRe.MatchString(s.Name) {
			add("services[%d].name must be letters, digits, '.', '-' or '_'", i)
		}
		if seenSvc[strings.ToLower(s.Name)] {
			add("services[%d]: duplicate service name %q", i, s.Name)
		}
		seenSvc[strings.ToLower(s.Name)] = true
		if s.Exe == "" {
			add("services[%d].exe is required", i)
		}
		switch s.Start {
		case "auto", "demand", "disabled":
		default:
			add("services[%d].start must be auto, demand or disabled", i)
		}
		switch s.Account {
		case "LocalSystem", "LocalService", "NetworkService":
		default:
			add("services[%d].account must be LocalSystem, LocalService or NetworkService", i)
		}
	}
	if len(p.Services) > 0 && p.Install.Scope == "perUser" {
		add("services need a perMachine install")
	}

	seenProp := map[string]bool{}
	for i, pr := range p.Properties {
		if !propNameRe.MatchString(pr.Name) {
			add("properties[%d].name %q must be UPPERCASE letters, digits and '_' (public MSI property)", i, pr.Name)
		}
		if seenProp[pr.Name] {
			add("properties[%d]: duplicate property %q", i, pr.Name)
		}
		seenProp[pr.Name] = true
	}

	if p.Wizard.License != "" {
		switch strings.ToLower(filepath.Ext(p.Wizard.License)) {
		case ".rtf", ".txt":
			if _, err := os.Stat(p.Abs(p.Wizard.License)); err != nil {
				add("wizard.license: %v", err)
			}
		default:
			add("wizard.license must be a .rtf or .txt file")
		}
		if !p.Wizard.On() {
			add("wizard.license is set but wizard.enabled is false")
		}
	}
	for i, pr := range p.Properties {
		if pr.Name == "INSTALLFOLDER" || strings.HasSuffix(pr.Name, "_SAVED") {
			add("properties[%d].name %q is reserved by the installer", i, pr.Name)
		}
	}

	seenAction := map[string]bool{}
	for i, a := range p.Actions {
		if !actionNameRe.MatchString(a.Name) {
			add("actions[%d].name must be letters, digits or '_', at most 40 characters", i)
		}
		if seenAction[strings.ToLower(a.Name)] {
			add("actions[%d]: duplicate name %q", i, a.Name)
		}
		seenAction[strings.ToLower(a.Name)] = true
		switch a.When {
		case "install", "afterStart", "uninstall":
		default:
			add("actions[%d].when must be install, afterStart or uninstall", i)
		}
		if strings.TrimSpace(a.Run) == "" {
			add("actions[%d].run is required", i)
		}
		if a.Undo != "" && a.When == "uninstall" {
			add("actions[%d].undo is not supported for an uninstall action", i)
		}
		for field, v := range map[string]string{"run": a.Run, "undo": a.Undo} {
			if strings.ContainsAny(v, "\t\r\n") {
				add("actions[%d].%s must be a single line without tabs", i, field)
			}
			if strings.Contains(v, " -- ") {
				add("actions[%d].%s must not contain \" -- \"", i, field)
			}
		}
	}
	if len(p.Actions) > MaxActions {
		add("actions: at most %d are supported", MaxActions)
	}
	if len(p.Actions) > 0 && p.Install.Arch == "x86" {
		add("actions need install.arch x64 (the helper that runs them is a 64-bit program)")
	}
	for i, pr := range p.Properties {
		if pr.Required && pr.Prompt == "" {
			add("properties[%d]: required needs a prompt, so the wizard can ask for the value", i)
		}
		if pr.Prompt != "" && !p.Wizard.On() {
			add("properties[%d].prompt is set but wizard.enabled is false", i)
		}
		if len(pr.Prompt) > 80 {
			add("properties[%d].prompt is longer than 80 characters", i)
		}
	}

	// The Linux MSI compiler (wixl) silently drops non-Latin text, so reject
	// it here instead of building an installer with empty names.
	text := map[string]string{
		"product.name": p.Product.Name, "product.manufacturer": p.Product.Manufacturer,
		"product.description": p.Product.Description, "install.folder": p.Install.Folder,
	}
	for i, s := range p.Shortcuts {
		text[fmt.Sprintf("shortcuts[%d].name", i)] = s.Name
		text[fmt.Sprintf("shortcuts[%d].arguments", i)] = s.Arguments
	}
	for i, r := range p.Registry {
		text[fmt.Sprintf("registry[%d]", i)] = r.Key + r.Name + r.Value
	}
	for i, s := range p.Services {
		text[fmt.Sprintf("services[%d]", i)] = s.DisplayName + s.Description + s.Arguments
	}
	for i, pr := range p.Properties {
		text[fmt.Sprintf("properties[%d]", i)] = pr.Default + pr.Prompt
	}
	for i, a := range p.Actions {
		text[fmt.Sprintf("actions[%d]", i)] = a.Run + a.Undo
	}
	var bad []string
	for field, v := range text {
		if !IsASCII(v) {
			bad = append(bad, field)
		}
	}
	sort.Strings(bad)
	for _, field := range bad {
		add("%s: only English letters, digits and symbols are supported for now (no Hebrew or other non-Latin text)", field)
	}

	return errors.Join(errs...)
}

// ValidateVersion checks an MSI ProductVersion: major.minor.build with
// major,minor <= 255 and build <= 65535. A 4th field is allowed but ignored
// by Windows Installer when it compares versions.
func ValidateVersion(v string) error {
	parts := strings.Split(v, ".")
	if len(parts) < 3 || len(parts) > 4 {
		return fmt.Errorf("%q must look like 1.2.3", v)
	}
	limits := []int{255, 255, 65535, 65535}
	for i, s := range parts {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > limits[i] {
			return fmt.Errorf("%q: field %d must be a number from 0 to %d", v, i+1, limits[i])
		}
	}
	return nil
}

// Abs resolves a path relative to the project file.
func (p *Project) Abs(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(p.Dir, rel)
}

func checkRelPath(s string) error {
	n := strings.ReplaceAll(s, `\`, "/")
	if strings.HasPrefix(n, "/") || strings.Contains(n, ":") {
		return fmt.Errorf("%q must be a relative path", s)
	}
	for _, part := range strings.Split(n, "/") {
		if part == ".." {
			return fmt.Errorf("%q must not contain '..'", s)
		}
		if strings.ContainsAny(part, `<>"|?*`) {
			return fmt.Errorf("%q has characters Windows does not allow", s)
		}
	}
	return nil
}

// IsASCII reports whether s has only ASCII characters.
func IsASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return false
		}
	}
	return true
}
