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
	// Exporting the Binary table also writes its files to the current
	// directory, so run in a scratch one.
	cmd := exec.Command("msiinfo", "export", msi, table)
	cmd.Dir = t.TempDir()
	out, err := cmd.Output()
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
			patch, err := Patch(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := build.MSI(src, msi, p.Install.Arch, patch); err != nil {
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
	got, err := licenseRTF(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, `a \{b\} c\\d\par next}`) {
		t.Errorf("unexpected RTF: %s", got)
	}
}

// buildProject builds an MSI for a project file and returns its path.
func buildProject(t *testing.T, yaml string, files map[string]string) string {
	t.Helper()
	for _, tool := range []string{"wixl", "msibuild", "msiinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	p, err := project.Load(writeProject(t, yaml, files))
	if err != nil {
		t.Fatal(err)
	}
	installed, err := CollectFiles(p)
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(p, installed)
	if err != nil {
		t.Fatal(err)
	}
	patch, err := Patch(p)
	if err != nil {
		t.Fatal(err)
	}
	msi := filepath.Join(t.TempDir(), "out.msi")
	if err := build.MSI(src, msi, p.Install.Arch, patch); err != nil {
		t.Fatal(err)
	}
	return msi
}

func hasRow(table string, cells ...string) bool {
	return strings.Contains(table, strings.Join(cells, "\t"))
}

func TestActions(t *testing.T) {
	msi := buildProject(t, base+`
files:
  - source: app/*
properties:
  - name: URL
  - name: KEY
    secret: true
actions:
  - name: setup
    run: cmd.exe /c "[INSTALLFOLDER]setup.cmd" "[URL]"
    undo: cmd.exe /c echo undo
  - name: enroll
    when: afterStart
    run: cmd.exe /c enroll "[KEY]"
    ignoreErrors: true
  - name: cleanup
    when: uninstall
    run: cmd.exe /c echo bye
`, appFiles)

	ca := msiTable(t, msi, "CustomAction")
	log := `--log "[CommonAppDataFolder]Test Co\Test App\install.log"`
	for _, want := range [][]string{
		// exe from Binary, deferred, as administrator
		{"IbAct_setup", "3074", "IbRun", log + ` --name setup -- cmd.exe /c "[INSTALLFOLDER]setup.cmd" "[URL]"`},
		// rollback, errors ignored
		{"IbUndo_setup", "3394", "IbRun", log + ` --name setup-undo -- cmd.exe /c echo undo`},
		// errors ignored, and hidden from the log because it uses a secret
		{"IbAct_enroll", "11330", "IbRun", log + ` --name enroll --no-echo -- cmd.exe /c enroll "[KEY]"`},
		{"IbAct_cleanup", "3074", "IbRun", log + ` --name cleanup -- cmd.exe /c echo bye`},
	} {
		if !hasRow(ca, want...) {
			t.Errorf("CustomAction row missing: %v\n%s", want, ca)
		}
	}

	seq := msiTable(t, msi, "InstallExecuteSequence")
	install, remove := `NOT (REMOVE="ALL")`, `REMOVE="ALL" AND NOT UPGRADINGPRODUCTCODE`
	for _, want := range [][]string{
		{"IbUndo_setup", install, "5099"}, // just before the action it undoes
		{"IbAct_setup", install, "5100"},  // after WriteRegistryValues, before InstallServices
		{"IbAct_enroll", install, "5910"}, // after StartServices
		{"IbAct_cleanup", remove, "2100"}, // after DeleteServices, before RemoveFiles
	} {
		if !hasRow(seq, want...) {
			t.Errorf("sequence row missing: %v\n%s", want, seq)
		}
	}
	if !strings.Contains(msiTable(t, msi, "Binary"), "IbRun") {
		t.Error("helper program is not embedded")
	}
}

func TestSettingsPages(t *testing.T) {
	msi := buildProject(t, base+`
files:
  - source: app/*
properties:
  - name: URL
    default: http://x
    prompt: Server address
    required: true
  - name: KEY
    secret: true
    prompt: Key
  - name: P3
    prompt: Three
  - name: P4
    prompt: Four
  - name: P5
    prompt: Five
    required: true
  - name: QUIET
`, appFiles)

	controls := msiTable(t, msi, "Control")
	for _, want := range [][]string{
		{"IbSettingsDlg1", "Field_URL", "Edit"},
		{"IbSettingsDlg1", "Field_P4", "Edit"},
		{"IbSettingsDlg2", "Field_P5", "Edit"}, // the fifth field starts a new page
	} {
		if !hasRow(controls, want...) {
			t.Errorf("control missing: %v", want)
		}
	}
	if strings.Contains(controls, "Field_QUIET") {
		t.Error("a property without a prompt has a field")
	}
	// Edit + visible + enabled + password
	if !strings.Contains(controls, "\t2097155\tKEY\t") {
		t.Errorf("the secret field is not masked:\n%s", controls)
	}
	if !strings.Contains(controls, "Server address *:") {
		t.Error("required field is not marked")
	}
	// Tab order: fields, then the buttons, and back to the first field.
	for _, want := range [][2]string{{"Field_URL", "Field_KEY"}, {"Field_P4", "Next"}, {"Back", "Field_URL"}} {
		found := false
		for _, line := range strings.Split(controls, "\r\n") {
			cells := strings.Split(line, "\t")
			if len(cells) > 10 && cells[0] == "IbSettingsDlg1" && cells[1] == want[0] && cells[10] == want[1] {
				found = true
			}
		}
		if !found {
			t.Errorf("Tab does not go from %s to %s", want[0], want[1])
		}
	}
	if !hasRow(msiTable(t, msi, "Dialog"), "[ProductName] Setup", "Field_URL", "Next", "Cancel") {
		t.Error("the first field does not have the focus")
	}

	events := msiTable(t, msi, "ControlEvent")
	for _, want := range [][]string{
		{"IbInstallDirDlg", "Next", "NewDialog", "IbSettingsDlg1"},
		{"IbSettingsDlg1", "Next", "SpawnDialog", "IbRequiredDlg", "NOT (URL)"},
		{"IbSettingsDlg1", "Next", "NewDialog", "IbSettingsDlg2", "URL"},
		{"IbSettingsDlg2", "Next", "NewDialog", "VerifyReadyDlg", "P5"},
		{"VerifyReadyDlg", "Back", "NewDialog", "IbSettingsDlg2"},
	} {
		if !hasRow(events, want...) {
			t.Errorf("event missing: %v", want)
		}
	}
}

func TestRequiredFieldsAreWatched(t *testing.T) {
	const field = "\nfiles:\n  - source: app/*\nproperties:\n  - name: URL\n    prompt: Address\n"
	msi := buildProject(t, base+field+"    required: true\n", appFiles)
	if !hasRow(msiTable(t, msi, "CustomAction"), "IbWatchFields", "194", "IbRun", `--watch "Next"`) {
		t.Error("the helper is not started")
	}
	if !hasRow(msiTable(t, msi, "InstallUISequence"), "IbWatchFields", "NOT Installed", "1290") {
		t.Error("the helper is not in the wizard's sequence")
	}
	if !strings.Contains(msiTable(t, msi, "Binary"), "IbRun") {
		t.Error("helper program is not embedded")
	}
	msi = buildProject(t, base+field, appFiles)
	if strings.Contains(msiTable(t, msi, "_Tables"), "Binary\r") && strings.Contains(msiTable(t, msi, "Binary"), "IbRun") {
		t.Error("helper embedded without a required field")
	}
}

func TestHebrew(t *testing.T) {
	yaml := strings.Replace(base, "name: Test App", "name: אפליקציית בדיקה\n  language: he", 1)
	if yaml == base {
		t.Fatal("base project has no name to replace")
	}
	files := map[string]string{}
	for k, v := range appFiles {
		files[k] = v
	}
	files["license.txt"] = "הסכם\nLicense"
	files["app/מדריך.txt"] = "x"
	msi := buildProject(t, yaml+`
files:
  - source: app/*
wizard:
  license: license.txt
properties:
  - name: URL
    prompt: כתובת השרת
    required: true
  - name: KEY
    prompt: API key
actions:
  - name: setup
    run: cmd.exe /c echo שלום
`, files)

	if v := msiTable(t, msi, "Property"); !hasRow(v, "ProductName", "אפליקציית בדיקה") || !hasRow(v, "ProductLanguage", "1037") {
		t.Errorf("product name or language is wrong:\n%s", v)
	}
	if v := msiTable(t, msi, "File"); !strings.Contains(v, "\tמדריך.txt\t") {
		t.Errorf("file name is wrong:\n%s", v)
	}
	if v := msiTable(t, msi, "CustomAction"); !strings.Contains(v, "echo שלום") {
		t.Errorf("command is wrong:\n%s", v)
	}
	controls := msiTable(t, msi, "Control")
	for _, want := range []string{"כתובת השרת *:", "API key:", "ברוכים הבאים", `\u1492?`} {
		if !strings.Contains(controls, want) {
			t.Errorf("wizard has no %q", want)
		}
	}
	// Windows drops the text after a property with a Hebrew value.
	if strings.Contains(controls, "[ProductName]") {
		t.Error("wizard texts still refer to [ProductName]")
	}
	// Next was at 236 of 370, 56 wide; mirrored it is at 78.
	if !hasRow(controls, "WelcomeDlg", "Next", "PushButton", "78", "243", "56") {
		t.Error("layout is not mirrored")
	}
	out, err := exec.Command("msiinfo", "tables", msi).Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range strings.Fields(string(out)) {
		if strings.HasPrefix(table, "_") || table == "Binary" {
			continue
		}
		if strings.Contains(msiTable(t, msi, table), "~U0") {
			t.Errorf("table %s still has encoded text", table)
		}
	}
}

func TestSystemShortcut(t *testing.T) {
	msi := buildProject(t, base+`
files:
  - source: app/*
shortcuts:
  - name: Tool
    target: '[System64Folder]cmd.exe'
    arguments: /c "[INSTALLFOLDER]tool.cmd"
`, appFiles)
	v := msiTable(t, msi, "Shortcut")
	if !strings.Contains(v, "\t[System64Folder]cmd.exe\t/c \"[INSTALLFOLDER]tool.cmd\"\t") {
		t.Errorf("shortcut is wrong:\n%s", v)
	}
}

func TestLongCommand(t *testing.T) {
	long := "cmd.exe /c echo " + strings.Repeat("שלום ", 150) + "end"
	msi := buildProject(t, base+`
files:
  - source: app/*
actions:
  - name: setup
    run: `+long+`
    undo: cmd.exe /c exit 0
  - name: remove
    when: uninstall
    run: cmd.exe /c exit 0
`, appFiles)
	if v := msiTable(t, msi, "CustomAction"); !strings.Contains(v, long+"\t") {
		t.Errorf("the command was cut:\n%s", v)
	}
}
