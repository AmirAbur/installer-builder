package wxs

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/AmirAbur/installer-builder/internal/project"
)

// The wizard is a set of Windows Installer dialogs. The common ones
// (welcome, confirm, progress, finish, errors, repair/remove) come with the
// compiler's "ui" extension; the license and folder pages are defined here.
// Pages for a first install, in order:
//
//	WelcomeDlg -> [IbLicenseDlg] -> [IbInstallDirDlg] -> VerifyReadyDlg -> ProgressDlg -> ExitDialog

const dlgOpen = `<Dialog Id="%s" Width="370" Height="270" Title="[ProductName] Setup">`

// pageFrame is the banner, title and Back/Next/Cancel row shared by the
// pages defined here. The dialog's first control gets the focus: "first"
// when given (it must be enabled when the page opens), otherwise Next.
func pageFrame(title, description, nextAttrs, first string) string {
	return first + `
      <Control Id="Next" Type="PushButton" X="236" Y="243" Width="56" Height="17" Default="yes" Text="Next"` + nextAttrs + ` />
      <Control Id="Cancel" Type="PushButton" X="304" Y="243" Width="56" Height="17" Cancel="yes" Text="Cancel">
        <Publish Event="SpawnDialog" Value="CancelDlg" />
      </Control>
      <Control Id="Back" Type="PushButton" X="180" Y="243" Width="56" Height="17" Text="Back" />
      <Control Id="BannerBitmap" Type="Bitmap" X="0" Y="0" Width="370" Height="44" TabSkip="no" Text="WixUI_Bmp_Banner" />
      <Control Id="BannerLine" Type="Line" X="0" Y="44" Width="370" Height="0" />
      <Control Id="BottomLine" Type="Line" X="0" Y="234" Width="370" Height="0" />
      <Control Id="Title" Type="Text" X="15" Y="6" Width="300" Height="15" Transparent="yes" NoPrefix="yes" Text="{\WixUI_Font_Title}` + title + `" />
      <Control Id="Description" Type="Text" X="25" Y="23" Width="340" Height="15" Transparent="yes" NoPrefix="yes" Text="` + description + `" />`
}

const licenseCheckBox = `
      <Control Id="LicenseAcceptedCheckBox" Type="CheckBox" X="20" Y="207" Width="330" Height="18" CheckBoxValue="1" Property="LicenseAccepted" Text="I accept the terms in the License Agreement" />`

const licenseControls = `
      <Control Id="LicenseText" Type="ScrollableText" X="20" Y="60" Width="330" Height="140" Sunken="yes" TabSkip="no">
        <Text>%s</Text>
      </Control>`

const installDirControls = `
      <Control Id="FolderLabel" Type="Text" X="20" Y="60" Width="290" Height="15" NoPrefix="yes" Text="Install [ProductName] to:" />
      <Control Id="Folder" Type="PathEdit" X="20" Y="80" Width="320" Height="18" Property="INSTALLFOLDER" />
      <Control Id="ChangeFolder" Type="PushButton" X="20" Y="104" Width="56" Height="17" Text="Change...">
        <Publish Event="SpawnDialog" Value="IbBrowseDlg" />
      </Control>`

const browseDlg = `
    <Dialog Id="IbBrowseDlg" Width="370" Height="270" Title="[ProductName] Setup">
      <Control Id="OK" Type="PushButton" X="240" Y="243" Width="56" Height="17" Default="yes" Text="OK">
        <Publish Event="SetTargetPath" Value="INSTALLFOLDER" Order="1" />
        <Publish Event="EndDialog" Value="Return" Order="2" />
      </Control>
      <Control Id="Cancel" Type="PushButton" X="304" Y="243" Width="56" Height="17" Cancel="yes" Text="Cancel">
        <Publish Event="Reset" Value="0" Order="1" />
        <Publish Event="EndDialog" Value="Return" Order="2" />
      </Control>
      <Control Id="ComboLabel" Type="Text" X="25" Y="58" Width="44" Height="10" TabSkip="no" Text="Look in:" />
      <Control Id="DirectoryCombo" Type="DirectoryCombo" X="70" Y="55" Width="170" Height="80" Property="INSTALLFOLDER" Fixed="yes" Remote="yes" />
      <Control Id="Up" Type="PushButton" X="246" Y="55" Width="34" Height="17" Text="Up">
        <Publish Event="DirectoryListUp" Value="0" />
      </Control>
      <Control Id="NewFolder" Type="PushButton" X="284" Y="55" Width="61" Height="17" Text="New Folder">
        <Publish Event="DirectoryListNew" Value="0" />
      </Control>
      <Control Id="DirectoryList" Type="DirectoryList" X="25" Y="83" Width="320" Height="98" Property="INSTALLFOLDER" Sunken="yes" TabSkip="no" />
      <Control Id="PathLabel" Type="Text" X="25" Y="190" Width="320" Height="10" TabSkip="no" Text="Folder name:" />
      <Control Id="PathEdit" Type="PathEdit" X="25" Y="202" Width="320" Height="18" Property="INSTALLFOLDER" />
      <Control Id="BannerBitmap" Type="Bitmap" X="0" Y="0" Width="370" Height="44" TabSkip="no" Text="WixUI_Bmp_Banner" />
      <Control Id="BannerLine" Type="Line" X="0" Y="44" Width="370" Height="0" />
      <Control Id="BottomLine" Type="Line" X="0" Y="234" Width="370" Height="0" />
      <Control Id="Title" Type="Text" X="15" Y="6" Width="300" Height="15" Transparent="yes" NoPrefix="yes" Text="{\WixUI_Font_Title}Change destination folder" />
      <Control Id="Description" Type="Text" X="25" Y="23" Width="340" Height="15" Transparent="yes" NoPrefix="yes" Text="Browse to the destination folder." />
    </Dialog>`

const requiredDlg = `
    <Dialog Id="IbRequiredDlg" Width="260" Height="85" Title="[ProductName] Setup">
      <Control Id="OK" Type="PushButton" X="102" Y="57" Width="56" Height="17" Default="yes" Cancel="yes" Text="OK">
        <Publish Event="EndDialog" Value="Return" />
      </Control>
      <Control Id="Text" Type="Text" X="20" Y="15" Width="220" Height="30" NoPrefix="yes" Text="Please fill in all the fields marked with *." />
    </Dialog>`

// fieldsPerPage is how many property fields fit on one settings page.
const fieldsPerPage = 4

// passwordAttribute is the control attribute that masks an edit field.
const passwordAttribute = 0x200000

// wizardUI is the wizard for a project: its XML, and the details the build
// sets in the MSI afterwards because the compiler cannot express them.
type wizardUI struct {
	fragment string
	// tabOrder lists, per dialog defined here, its controls in Tab order;
	// the first one has the focus when the dialog opens.
	tabOrder map[string][]string
	// passwords are the (dialog, control) pairs that mask their text.
	passwords [][2]string
}

// buildWizard returns the wizard for the project.
func buildWizard(p *project.Project) (*wizardUI, error) {
	ui := &wizardUI{tabOrder: map[string][]string{}}
	var b strings.Builder
	b.WriteString(`<Fragment>
  <UI Id="IB_UI">
    <TextStyle Id="WixUI_Font_Normal" FaceName="Tahoma" Size="8" />
    <TextStyle Id="WixUI_Font_Bigger" FaceName="Tahoma" Size="12" />
    <TextStyle Id="WixUI_Font_Title" FaceName="Tahoma" Size="9" Bold="yes" />
    <Property Id="DefaultUIFont" Value="WixUI_Font_Normal" />
    <Property Id="WixUI_Mode" Value="InstallDir" />
    <Property Id="ARPNOMODIFY" Value="1" />
`)
	for _, d := range []string{"ErrorDlg", "FatalError", "FilesInUse", "MsiRMFilesInUse", "PrepareDlg",
		"ProgressDlg", "ResumeDlg", "UserExit", "WelcomeDlg"} {
		b.WriteString(`    <DialogRef Id="` + d + `" />` + "\n")
	}

	pages := []string{"WelcomeDlg"}
	// required holds, per settings page, the properties that must be filled in.
	required := map[string][]string{}
	if p.Wizard.License != "" {
		rtf, err := licenseRTF(p.Abs(p.Wizard.License), p.Product.Language == "he")
		if err != nil {
			return nil, fmt.Errorf("wizard.license: %w", err)
		}
		var esc strings.Builder
		xml.EscapeText(&esc, []byte(rtf))
		b.WriteString("    " + fmt.Sprintf(dlgOpen, "IbLicenseDlg"))
		b.WriteString(pageFrame("License Agreement", "Please read the following license agreement carefully.",
			` DisableCondition="LicenseAccepted &lt;&gt; &quot;1&quot;" EnableCondition="LicenseAccepted = &quot;1&quot;"`,
			licenseCheckBox))
		b.WriteString(fmt.Sprintf(licenseControls, esc.String()))
		b.WriteString("\n    </Dialog>\n")
		pages = append(pages, "IbLicenseDlg")
		ui.tabOrder["IbLicenseDlg"] = []string{"LicenseAcceptedCheckBox", "Next", "Cancel", "Back"}
	}
	if p.Wizard.ChooseFolderOn() {
		b.WriteString("    " + fmt.Sprintf(dlgOpen, "IbInstallDirDlg"))
		b.WriteString(pageFrame("Destination Folder", "Click Next to install to this folder, or click Change to choose another.", "", ""))
		b.WriteString(installDirControls)
		b.WriteString("\n    </Dialog>")
		b.WriteString(browseDlg + "\n")
		pages = append(pages, "IbInstallDirDlg")
		ui.tabOrder["IbInstallDirDlg"] = []string{"Next", "Cancel", "Back", "Folder", "ChangeFolder"}
		ui.tabOrder["IbBrowseDlg"] = []string{"PathEdit", "OK", "Cancel", "DirectoryCombo", "Up", "NewFolder", "DirectoryList"}
	}

	// Settings pages: one field for each property that has a prompt.
	var prompted []project.Property
	for _, pr := range p.Properties {
		if pr.Prompt != "" {
			prompted = append(prompted, pr)
		}
	}
	for start := 0; start < len(prompted); start += fieldsPerPage {
		dialog := fmt.Sprintf("IbSettingsDlg%d", start/fieldsPerPage+1)
		end := min(start+fieldsPerPage, len(prompted))
		var fields strings.Builder
		var order []string
		for i, pr := range prompted[start:end] {
			label := pr.Prompt
			if pr.Required {
				label += " *"
				required[dialog] = append(required[dialog], pr.Name)
			}
			y := 58 + i*42
			control := "Field_" + pr.Name
			fmt.Fprintf(&fields, "\n      "+`<Control Id="Label_%s" Type="Text" X="20" Y="%d" Width="320" Height="12" NoPrefix="yes" Text="`, pr.Name, y)
			xml.EscapeText(&fields, []byte(label+":"))
			fmt.Fprintf(&fields, `" />`+"\n      "+`<Control Id="%s" Type="Edit" X="20" Y="%d" Width="320" Height="18" Property="%s" />`, control, y+13, pr.Name)
			order = append(order, control)
			if pr.Secret {
				ui.passwords = append(ui.passwords, [2]string{dialog, control})
			}
		}
		b.WriteString("    " + fmt.Sprintf(dlgOpen, dialog))
		// The first field comes first, so it has the focus.
		b.WriteString(pageFrame("Settings", "Enter the settings for [ProductName].", "", fields.String()))
		b.WriteString("\n    </Dialog>\n")
		pages = append(pages, dialog)
		ui.tabOrder[dialog] = append(order, "Next", "Cancel", "Back")
	}
	if len(required) > 0 {
		b.WriteString(requiredDlg + "\n")
	}
	pages = append(pages, "VerifyReadyDlg")

	publish := func(dialog, control, event, value, condition string, order int) {
		fmt.Fprintf(&b, `    <Publish Dialog="%s" Control="%s" Event="%s" Value="%s" Order="%d"`, dialog, control, event, value, order)
		if condition != "" {
			b.WriteString(` Condition="`)
			xml.EscapeText(&b, []byte(condition))
			b.WriteString(`"`)
		}
		b.WriteString(" />\n")
	}
	for i, page := range pages {
		if i+1 < len(pages) {
			order := 1
			cond := ""
			switch {
			case page == "WelcomeDlg":
				cond = "NOT Installed"
			case page == "IbLicenseDlg":
				cond = `LicenseAccepted = "1"`
			case page == "IbInstallDirDlg":
				// Checks the typed path and makes it the install folder.
				publish(page, "Next", "SetTargetPath", "INSTALLFOLDER", "", 1)
				order = 2
			case len(required[page]) > 0:
				cond = strings.Join(required[page], " AND ")
				publish(page, "Next", "SpawnDialog", "IbRequiredDlg", "NOT ("+cond+")", 1)
				order = 2
			}
			publish(page, "Next", "NewDialog", pages[i+1], cond, order)
		}
		if i > 0 {
			cond := ""
			if page == "VerifyReadyDlg" {
				cond = "NOT Installed"
			}
			publish(page, "Back", "NewDialog", pages[i-1], cond, 1)
		}
	}
	// Repair or remove, when the product is already installed.
	publish("VerifyReadyDlg", "Back", "NewDialog", "MaintenanceTypeDlg", "Installed", 2)
	publish("MaintenanceWelcomeDlg", "Next", "NewDialog", "MaintenanceTypeDlg", "", 1)
	publish("MaintenanceTypeDlg", "RepairButton", "NewDialog", "VerifyReadyDlg", "", 1)
	publish("MaintenanceTypeDlg", "RemoveButton", "NewDialog", "VerifyReadyDlg", "", 1)
	publish("MaintenanceTypeDlg", "Back", "NewDialog", "MaintenanceWelcomeDlg", "", 1)
	publish("ExitDialog", "Finish", "EndDialog", "Return", "", 999)

	b.WriteString("  </UI>\n  <UIRef Id=\"WixUI_Common\" />\n</Fragment>\n")
	ui.fragment = b.String()
	return ui, nil
}

// licenseRTF returns the license as RTF, the only format the license box
// shows. A .rtf file is used as it is; a .txt file is converted.
func licenseRTF(path string, rtl bool) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	if strings.EqualFold(filepath.Ext(path), ".rtf") {
		if !project.IsASCII(text) {
			return "", fmt.Errorf("%s: not a standard RTF file; save it again from Word or WordPad", filepath.Base(path))
		}
		// Line breaks mean nothing in RTF, and the build cannot edit a
		// table that has them.
		return strings.NewReplacer("\r", "", "\n", "", "\t", " ").Replace(strings.TrimSpace(text)), nil
	}
	if !utf8.ValidString(text) {
		return "", fmt.Errorf("%s: must be saved as UTF-8", filepath.Base(path))
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	r := strings.NewReplacer(`\`, `\\`, "{", `\{`, "}", `\}`, "\n", `\par `, "\t", `\tab `)
	var body strings.Builder
	for _, c := range utf16.Encode([]rune(r.Replace(strings.TrimSpace(text)))) {
		if c < 128 {
			body.WriteByte(byte(c))
		} else {
			fmt.Fprintf(&body, `\u%d?`, int16(c))
		}
	}
	paragraph := ""
	if rtl {
		paragraph = `\rtlpar\qr\rtlch`
	}
	return `{\rtf1\ansi\deff0{\fonttbl{\f0 Tahoma;}}` + paragraph + `\fs18 ` + body.String() + `}`, nil
}
