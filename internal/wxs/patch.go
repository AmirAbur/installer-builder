package wxs

import (
	"fmt"
	"strings"

	"github.com/AmirAbur/installer-builder/internal/build"
	"github.com/AmirAbur/installer-builder/internal/project"
	"github.com/AmirAbur/installer-builder/internal/runner"
)

const (
	helperBinary = "IbRun"
	helperFile   = "ib-run.exe"
)

// Custom action type bits (Windows Installer "CustomAction" table).
const (
	caExeInBinary   = 2    // run an .exe stored in the Binary table
	caContinue      = 64   // ignore the exit code
	caAsync         = 128  // do not wait for the program to end
	caRollback      = 256  // with caInScript: run only when rolling back
	caInScript      = 1024 // deferred: run while the system is being changed
	caNoImpersonate = 2048 // run with the installer's (administrator) rights
	caHideTarget    = 8192 // keep the command line out of the log
)

// Where actions run in the install sequence. Fixed positions in the
// standard sequence: DeleteServices 2000, RemoveRegistryValues 2600,
// WriteRegistryValues 5000, InstallServices 5800, StartServices 5900,
// RegisterUser 6000.
var actionSlots = map[string]struct {
	first, step int
	condition   string
}{
	"uninstall":  {2100, 10, `REMOVE="ALL" AND NOT UPGRADINGPRODUCTCODE`},
	"install":    {5100, 10, `NOT (REMOVE="ALL")`},
	"afterStart": {5910, 8, `NOT (REMOVE="ALL")`},
}

// SecureProperties lists the properties that must reach the elevated part
// of the install: the project's own plus the two the upgrade logic uses.
// The build writes it into the MSI after compiling, because wixl always
// writes that row itself and rejects a second one in the source.
func SecureProperties(p *project.Project) []string {
	secure := []string{"WIX_DOWNGRADE_DETECTED", "WIX_UPGRADE_DETECTED"}
	for _, pr := range p.Properties {
		secure = append(secure, pr.Name)
	}
	return append(secure, "INSTALLFOLDER")
}

// Patch returns what the build must change in the compiled MSI: things
// the compiler cannot express, such as the actions and the Tab order.
func Patch(p *project.Project) (build.Patch, error) {
	patch := build.Patch{
		SecureProps: SecureProperties(p),
		ProductName: p.Product.Name,
		Subject:     firstNonEmpty(p.Product.Description, p.Product.Name),
		Author:      p.Product.Manufacturer,
		Rows:        map[string][][]string{},
	}

	if needsHelper(p) {
		patch.Files = map[string][]byte{helperFile: runner.Exe}
	}
	if watchesFields(p) {
		// Just before the wizard opens (WelcomeDlg is at 1297).
		next := "Next"
		if p.Product.Language == "he" {
			next = hebrewText[next]
		}
		patch.Rows["CustomAction"] = [][]string{{"IbWatchFields",
			fmt.Sprint(caExeInBinary | caContinue | caAsync), helperBinary, fmt.Sprintf(`--watch "%s"`, next)}}
		patch.Rows["InstallUISequence"] = [][]string{{"IbWatchFields", "NOT Installed", "1290"}}
	}
	if len(p.Actions) > 0 {
		logDir := "[CommonAppDataFolder]"
		rights := caNoImpersonate
		if p.Install.Scope == "perUser" {
			logDir, rights = "[LocalAppDataFolder]", 0
		}
		logPath := logDir + p.Product.Manufacturer + `\` + p.Product.Name + `\install.log`
		used := map[string]int{}
		for _, a := range p.Actions {
			slot := actionSlots[a.When]
			seq := slot.first + used[a.When]*slot.step
			used[a.When]++
			add := func(id, label, command string, typ, at int) {
				target := fmt.Sprintf(`--log "%s" --name %s`, logPath, label)
				if usesSecret(p, command) {
					// Keep the secret out of the installer log and ours.
					typ |= caHideTarget
					target += " --no-echo"
				}
				patch.Rows["CustomAction"] = append(patch.Rows["CustomAction"],
					[]string{id, fmt.Sprint(typ), helperBinary, target + " -- " + command})
				patch.Rows["InstallExecuteSequence"] = append(patch.Rows["InstallExecuteSequence"],
					[]string{id, slot.condition, fmt.Sprint(at)})
			}
			if a.Undo != "" {
				// A rollback action must come before the action it undoes.
				add("IbUndo_"+a.Name, a.Name+"-undo", a.Undo,
					caExeInBinary|caInScript|caRollback|caContinue|rights, seq-1)
			}
			typ := caExeInBinary | caInScript | rights
			if a.IgnoreErrors {
				typ |= caContinue
			}
			add("IbAct_"+a.Name, a.Name, a.Run, typ, seq)
		}
	}

	if p.Wizard.On() {
		ui, err := buildWizard(p)
		if err != nil {
			return patch, err
		}
		patch.TabOrder = ui.tabOrder
		if p.Product.Language == "he" {
			lang := &build.Language{LCID: 1037, Text: map[string]string{}, Keep: map[string]bool{}, RightToLeft: true}
			for english, hebrew := range hebrewText {
				lang.Text[build.Key(english)] = hebrew
			}
			for _, pr := range p.Properties {
				lang.Keep["Label_"+pr.Name] = true
			}
			patch.Language = lang
			patch.Rows["ActionText"] = append(patch.Rows["ActionText"], hebrewActions...)
			for _, a := range p.Actions {
				patch.Rows["ActionText"] = append(patch.Rows["ActionText"], []string{"IbAct_" + a.Name, "מריץ פעולת הגדרה"})
			}
		}
		for _, pw := range ui.passwords {
			patch.Controls = append(patch.Controls, build.ControlPatch{
				Dialog: pw[0], Control: pw[1], AddAttributes: passwordAttribute,
			})
		}
	}
	return patch, nil
}

// needsHelper reports whether the installer must carry the helper program.
func needsHelper(p *project.Project) bool {
	return len(p.Actions) > 0 || watchesFields(p)
}

// watchesFields reports whether the helper keeps the wizard's Next button
// disabled while a required field is empty. It is a 64-bit program; in a
// 32-bit installer clicking Next shows a message instead.
func watchesFields(p *project.Project) bool {
	if !p.Wizard.On() || p.Install.Arch == "x86" {
		return false
	}
	for _, pr := range p.Properties {
		if pr.Prompt != "" && pr.Required {
			return true
		}
	}
	return false
}

// usesSecret reports whether a command refers to a secret property.
func usesSecret(p *project.Project, command string) bool {
	for _, pr := range p.Properties {
		if pr.Secret && strings.Contains(command, "["+pr.Name+"]") {
			return true
		}
	}
	return false
}
