package wxs

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AmirAbur/installer-builder/internal/build"
	"github.com/AmirAbur/installer-builder/internal/project"
)

func writeProject(t *testing.T, yaml string, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "installer.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const base = `
product:
  name: Test App
  manufacturer: Test Co
  version: 1.0.0
  upgradeCode: "6C0B7A52-3E0B-4C7D-9F4B-2D9A8E1F0A11"
`

var appFiles = map[string]string{
	"app/bin/App.exe":   "exe",
	"app/bin/Agent.exe": "agent",
	"app/readme.txt":    "readme",
	"license.txt":       "License {line} one\nLicense line two\n",
}

func TestCollectFiles(t *testing.T) {
	cases := []struct {
		name, files string
		want        []string
	}{
		{"glob keeps folder names", "files:\n  - source: app/*\n", []string{"bin/Agent.exe", "bin/App.exe", "readme.txt"}},
		{"folder installs its contents", "files:\n  - source: app\n    dest: sub\n", []string{"sub/bin/Agent.exe", "sub/bin/App.exe", "sub/readme.txt"}},
		{"single file", "files:\n  - source: app/readme.txt\n    dest: docs\n", []string{"docs/readme.txt"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := project.Load(writeProject(t, base+c.files, appFiles))
			if err != nil {
				t.Fatal(err)
			}
			files, err := CollectFiles(p)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range files {
				got = append(got, f.Dest)
			}
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestCollectFilesErrors(t *testing.T) {
	for name, files := range map[string]string{
		"no match":         "files:\n  - source: missing/*\n",
		"same destination": "files:\n  - source: app/readme.txt\n  - source: other/readme.txt\n",
	} {
		t.Run(name, func(t *testing.T) {
			all := map[string]string{"other/readme.txt": "x"}
			for k, v := range appFiles {
				all[k] = v
			}
			p, err := project.Load(writeProject(t, base+files, all))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := CollectFiles(p); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func generate(t *testing.T, yaml string) (string, error) {
	t.Helper()
	p, err := project.Load(writeProject(t, yaml, appFiles))
	if err != nil {
		t.Fatal(err)
	}
	files, err := CollectFiles(p)
	if err != nil {
		t.Fatal(err)
	}
	return Generate(p, files)
}

func TestGenerateIsStable(t *testing.T) {
	yaml := base + "files:\n  - source: app/*\n"
	a, err := generate(t, yaml)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := generate(t, yaml)
	// Source paths differ per temp dir; component GUIDs and ids must not.
	guids := func(s string) (out []string) {
		for _, line := range strings.Split(s, "\n") {
			if i := strings.Index(line, `Guid="`); i >= 0 {
				out = append(out, line[i:i+44])
			}
		}
		return
	}
	if strings.Join(guids(a), "") != strings.Join(guids(b), "") || len(guids(a)) != 4 { // 3 files + the settings component
		t.Errorf("component GUIDs changed between builds:\n%v\n%v", guids(a), guids(b))
	}
}

func TestGenerateUnknownTargets(t *testing.T) {
	for name, extra := range map[string]string{
		"shortcut": "shortcuts:\n  - name: X\n    target: bin/Missing.exe\n",
		"service":  "services:\n  - name: Svc\n    exe: Missing.exe\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := generate(t, base+"files:\n  - source: app/*\n"+extra); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestSecretPropertyIsNotStored(t *testing.T) {
	src, err := generate(t, base+"files:\n  - source: app/*\nproperties:\n  - name: URL\n    default: http://x\n  - name: KEY\n    secret: true\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(src, `Value="[URL]"`) {
		t.Error("URL should be stored in the registry")
	}
	if strings.Contains(src, `Value="[KEY]"`) {
		t.Error("secret KEY must not be stored in the registry")
	}
	if !strings.Contains(src, `Id="MsiHiddenProperties" Value="KEY"`) {
		t.Error("secret KEY must be hidden from the log")
	}
}

func msiTable(t *testing.T, msi, table string) string {
	t.Helper()
	out, err := exec.Command("msiinfo", "export", msi, table).Output()
	if err != nil {
		t.Fatalf("msiinfo %s: %v", table, err)
	}
	return string(out)
}

func TestBuildMSI(t *testing.T) {
	for _, tool := range []string{"wixl", "msibuild", "msiinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	cases := map[string]string{
		"perMachine": base + `
wizard:
  license: license.txt
files:
  - source: app/*
shortcuts:
  - name: Test App
    target: bin/App.exe
  - name: Test App
    target: bin/App.exe
    location: desktop
services:
  - name: TestAgent
    exe: bin/Agent.exe
properties:
  - name: SERVER_URL
    default: https://localhost
`,
		"perUser": base + `
install:
  scope: perUser
wizard:
  license: license.txt
files:
  - source: app/*
shortcuts:
  - name: Test App
    target: bin/App.exe
`,
	}
	for name, yaml := range cases {
		t.Run(name, func(t *testing.T) {
			p, err := project.Load(writeProject(t, yaml, appFiles))
			if err != nil {
				t.Fatal(err)
			}
			files, err := CollectFiles(p)
			if err != nil {
				t.Fatal(err)
			}
			src, err := Generate(p, files)
			if err != nil {
				t.Fatal(err)
			}
			msi := filepath.Join(t.TempDir(), "out.msi")
			if err := build.MSI(src, msi, p.Install.Arch, SecureProperties(p)); err != nil {
				t.Fatal(err)
			}
			props := msiTable(t, msi, "Property")
			// The wizard: pages in order, and the folder is remembered.
			events := msiTable(t, msi, "ControlEvent")
			for _, want := range []string{
				"WelcomeDlg\tNext\tNewDialog\tIbLicenseDlg",
				"IbLicenseDlg\tNext\tNewDialog\tIbInstallDirDlg",
				"IbInstallDirDlg\tNext\tSetTargetPath\tINSTALLFOLDER",
				"IbInstallDirDlg\tNext\tNewDialog\tVerifyReadyDlg",
				"VerifyReadyDlg\tBack\tNewDialog\tIbInstallDirDlg",
			} {
				if !strings.Contains(events, want) {
					t.Errorf("wizard event missing: %s", want)
				}
			}
			if !strings.Contains(msiTable(t, msi, "Control"), "License line two") {
				t.Error("license text missing from the license page")
			}
			if !strings.Contains(msiTable(t, msi, "InstallExecuteSequence"), "NOT INSTALLFOLDER AND INSTALLFOLDER_SAVED") {
				t.Error("saved install folder is not restored")
			}
			if !strings.Contains(props, "INSTALLFOLDER") {
				t.Error("INSTALLFOLDER is not a secure property")
			}
			if n := strings.Count(msiTable(t, msi, "File"), "FILE_"); n != 3 {
				t.Errorf("File table has %d files, want 3", n)
			}
			if !strings.Contains(props, "ProductName\t"+p.Product.Name) {
				t.Errorf("ProductName not %q in:\n%s", p.Product.Name, props)
			}
			if !strings.Contains(props, "WIX_UPGRADE_DETECTED") {
				t.Error("upgrade properties missing from SecureCustomProperties")
			}
			switch name {
			case "perMachine":
				if !strings.Contains(props, "WIX_UPGRADE_DETECTED;SERVER_URL") {
					t.Error("SERVER_URL is not a secure property")
				}
				// Settings survive an upgrade: saved value, then default.
				if !strings.Contains(msiTable(t, msi, "RegLocator"), "SERVER_URL") {
					t.Error("no registry search for the saved SERVER_URL")
				}
				seq := msiTable(t, msi, "InstallExecuteSequence")
				if !strings.Contains(seq, "NOT SERVER_URL AND SERVER_URL_SAVED") || !strings.Contains(seq, "\tNOT SERVER_URL\t") {
					t.Errorf("saved/default actions not scheduled:\n%s", seq)
				}
				if strings.Contains(props, "SERVER_URL\thttps://localhost") {
					t.Error("default must not be in the Property table, or a saved value could never win")
				}
				if !strings.Contains(msiTable(t, msi, "ServiceInstall"), "TestAgent") {
					t.Error("service missing")
				}
				if n := strings.Count(msiTable(t, msi, "Shortcut"), "SC_"); n != 2 {
					t.Errorf("%d shortcuts, want 2", n)
				}
			case "perUser":
				if strings.Contains(props, "ALLUSERS\t1") {
					t.Error("perUser install has ALLUSERS=1")
				}
				if !strings.Contains(msiTable(t, msi, "Directory"), "LocalAppDataFolder") {
					t.Error("perUser install is not under LocalAppData")
				}
			}
		})
	}
}

func TestWizardVariants(t *testing.T) {
	files := "files:\n  - source: app/*\n"
	off, err := generate(t, base+files+"wizard:\n  enabled: false\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(off, "IB_UI") {
		t.Error("wizard.enabled: false still adds the wizard")
	}
	plain, err := generate(t, base+files+"wizard:\n  chooseFolder: false\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain, "IbInstallDirDlg") || strings.Contains(plain, "IbLicenseDlg") {
		t.Error("pages that were not asked for are present")
	}
	if !strings.Contains(plain, `Dialog="WelcomeDlg" Control="Next" Event="NewDialog" Value="VerifyReadyDlg"`) {
		t.Error("welcome page does not lead to the confirm page")
	}
}

func TestLicenseRTF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "l.txt")
	os.WriteFile(path, []byte("a {b} c\\d\nnext"), 0o644)
	got, err := licenseRTF(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, `a \{b\} c\\d\par next}`) {
		t.Errorf("unexpected RTF: %s", got)
	}
}
