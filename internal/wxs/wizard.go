package wxs

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

// wizardFragment returns the <Fragment> that defines the wizard, as raw XML.
func wizardFragment(p *project.Project) (string, error) {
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
	if p.Wizard.License != "" {
		rtf, err := licenseRTF(p.Abs(p.Wizard.License))
		if err != nil {
			return "", fmt.Errorf("wizard.license: %w", err)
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
	}
	if p.Wizard.ChooseFolderOn() {
		b.WriteString("    " + fmt.Sprintf(dlgOpen, "IbInstallDirDlg"))
		b.WriteString(pageFrame("Destination Folder", "Click Next to install to this folder, or click Change to choose another.", "", ""))
		b.WriteString(installDirControls)
		b.WriteString("\n    </Dialog>")
		b.WriteString(browseDlg + "\n")
		pages = append(pages, "IbInstallDirDlg")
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
			switch page {
			case "WelcomeDlg":
				cond = "NOT Installed"
			case "IbLicenseDlg":
				cond = `LicenseAccepted = "1"`
			case "IbInstallDirDlg":
				// Checks the typed path and makes it the install folder.
				publish(page, "Next", "SetTargetPath", "INSTALLFOLDER", "", 1)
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
	return b.String(), nil
}

// licenseRTF returns the license as RTF, the only format the license box
// shows. A .rtf file is used as it is; a .txt file is converted.
func licenseRTF(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	text := string(data)
	if !project.IsASCII(text) {
		return "", fmt.Errorf("%s: only English text is supported for now", filepath.Base(path))
	}
	if strings.EqualFold(filepath.Ext(path), ".rtf") {
		return strings.TrimSpace(text), nil
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	r := strings.NewReplacer(`\`, `\\`, "{", `\{`, "}", `\}`, "\n", `\par `, "\t", `\tab `)
	return `{\rtf1\ansi\deff0{\fonttbl{\f0 Tahoma;}}\fs18 ` + r.Replace(strings.TrimSpace(text)) + `}`, nil
}
