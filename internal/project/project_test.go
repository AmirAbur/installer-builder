package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T, yaml string) (*Project, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "installer.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

const valid = `
product:
  name: App
  manufacturer: Co
  version: 1.2.3
  upgradeCode: "6C0B7A52-3E0B-4C7D-9F4B-2D9A8E1F0A11"
files:
  - source: app
`

func TestDefaults(t *testing.T) {
	p, err := load(t, valid)
	if err != nil {
		t.Fatal(err)
	}
	if p.Install.Scope != "perMachine" || p.Install.Arch != "x64" || p.Install.Folder != `Co\App` {
		t.Errorf("unexpected defaults: %+v", p.Install)
	}
}

func TestValidationErrors(t *testing.T) {
	cases := map[string]struct{ yaml, want string }{
		"bad version":        {strings.Replace(valid, "1.2.3", "1.2", 1), "product.version"},
		"version too big":    {strings.Replace(valid, "1.2.3", "300.0.0", 1), "product.version"},
		"bad upgrade code":   {strings.Replace(valid, "6C0B7A52-", "", 1), "upgradeCode"},
		"unknown field":      {valid + "extra: 1\n", "extra"},
		"lowercase prop":     {valid + "properties:\n  - name: serverUrl\n", "UPPERCASE"},
		"path escape":        {valid + "    dest: ../outside\n", ".."},
		"perUser service":    {valid + "install:\n  scope: perUser\nservices:\n  - name: S\n    exe: a.exe\n", "perMachine"},
		"hebrew name":        {strings.Replace(valid, "name: App", "name: אפליקציה", 1), "product.name: only English"},
		"hebrew shortcut":    {valid + "shortcuts:\n  - name: קיצור\n    target: a.exe\n", "shortcuts[0].name"},
		"action bad when":    {valid + "actions:\n  - name: a\n    when: later\n    run: x\n", "actions[0].when"},
		"action no run":      {valid + "actions:\n  - name: a\n", "actions[0].run"},
		"action bad name":    {valid + "actions:\n  - name: a b\n    run: x\n", "actions[0].name"},
		"action on x86":      {valid + "install:\n  arch: x86\nactions:\n  - name: a\n    run: x\n", "x64"},
		"undo on uninstall":  {valid + "actions:\n  - name: a\n    when: uninstall\n    run: x\n    undo: y\n", "undo"},
		"required no prompt": {valid + "properties:\n  - name: A\n    required: true\n", "prompt"},
		"reserved property":  {valid + "properties:\n  - name: INSTALLFOLDER\n", "reserved"},
		"no files":           {strings.Replace(valid, "files:\n  - source: app\n", "", 1), "files"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := load(t, c.yaml)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %v does not mention %q", err, c.want)
			}
		})
	}
}
