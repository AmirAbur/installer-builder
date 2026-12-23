// Package build compiles generated WiX source into an MSI.
package build

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ErrNoCompiler means no supported WiX compiler was found on PATH.
var ErrNoCompiler = errors.New("wixl and msibuild are needed on PATH; on Debian/Ubuntu install them with: apt-get install wixl msitools")

// Patch is what the build changes in the MSI after wixl has compiled it,
// for things wixl cannot express.
type Patch struct {
	// SecureProps becomes the SecureCustomProperties list.
	SecureProps []string
	// Files are extra files the source refers to by name, such as the
	// helper program; they are written next to the source.
	Files map[string][]byte
	// Rows are appended to tables, keyed by table name.
	Rows map[string][][]string
	// Controls changes dialog controls.
	Controls []ControlPatch
	// TabOrder lists, per dialog, its controls in the order the Tab key
	// visits them. The first one has the focus when the dialog opens.
	TabOrder map[string][]string
	// ProductName is written into the wizard's texts in place of
	// [ProductName] when it is not plain ASCII.
	ProductName string
	// Subject and Author go into the file's summary information.
	Subject, Author string
	// Language translates the wizard; nil leaves it in English.
	Language *Language
}

// Language is a translation of the wizard.
type Language struct {
	LCID int // Windows language number
	// Text maps an English text without its spaces (see Key) to the
	// translation.
	Text map[string]string
	// Keep names controls whose text comes from the project and is
	// therefore not translated.
	Keep        map[string]bool
	RightToLeft bool
}

// Key returns the key of an English text in Language.Text.
func Key(english string) string { return textKey(english) }

// ControlPatch changes one control of a dialog.
type ControlPatch struct {
	Dialog, Control string
	// AddAttributes are attribute bits to switch on.
	AddAttributes int
}

// MSI compiles wxsSource to outPath with wixl, the WiX-compatible compiler
// from msitools, then applies patch. arch is x64 or x86.
func MSI(wxsSource, outPath, arch string, patch Patch) error {
	wixl, err := exec.LookPath("wixl")
	if err != nil {
		return ErrNoCompiler
	}
	for _, tool := range []string{"msibuild", "msiinfo"} {
		if _, err := exec.LookPath(tool); err != nil {
			return ErrNoCompiler
		}
	}
	tmp, err := os.MkdirTemp("", "ib-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	src := filepath.Join(tmp, "product.wxs")
	if err := os.WriteFile(src, []byte(wxsSource), 0o644); err != nil {
		return err
	}
	for name, data := range patch.Files {
		if err := os.WriteFile(filepath.Join(tmp, filepath.Base(name)), data, 0o644); err != nil {
			return err
		}
	}
	outPath, err = filepath.Abs(outPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	// Build to a temporary file, so a failed build never leaves a broken MSI.
	msi := filepath.Join(tmp, "out.msi")
	cmd := exec.Command(wixl, "-a", arch, "--ext", "ui", "-o", msi, src)
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("wixl failed: %v\n%s", err, out)
	}

	// Put back the text wixl cannot carry. UTF-8 is set only when needed.
	utf8 := patch.Language != nil || !isASCII(patch.Subject+patch.Author) || tokenRe.MatchString(wxsSource)
	for _, rows := range patch.Rows {
		for _, row := range rows {
			utf8 = utf8 || !isASCII(strings.Join(row, ""))
		}
	}
	if utf8 {
		idt := filepath.Join(tmp, "_ForceCodepage.idt")
		if err := os.WriteFile(idt, []byte("\r\n\r\n65001\t_ForceCodepage\r\n"), 0o644); err != nil {
			return err
		}
		if out, err := exec.Command("msibuild", msi, "-i", idt).CombinedOutput(); err != nil {
			return fmt.Errorf("set codepage: %v\n%s", err, out)
		}
	}
	if tokenRe.MatchString(wxsSource) {
		if err := decodeTables(tmp, msi); err != nil {
			return err
		}
	}

	// Property names are validated as [A-Z0-9_], so they are safe in the query.
	query := fmt.Sprintf("UPDATE `Property` SET `Value` = '%s' WHERE `Property` = 'SecureCustomProperties'",
		strings.Join(patch.SecureProps, ";"))
	if out, err := exec.Command("msibuild", msi, "-q", query).CombinedOutput(); err != nil {
		return fmt.Errorf("msibuild failed: %v\n%s", err, out)
	}

	tables := make([]string, 0, len(patch.Rows))
	for name := range patch.Rows {
		tables = append(tables, name)
	}
	sort.Strings(tables)
	for _, name := range tables {
		rows := patch.Rows[name]
		err := editTable(tmp, msi, name, func(t *table) error {
			for _, row := range rows {
				if len(row) > len(t.columns) {
					return fmt.Errorf("row has %d values, table has %d columns", len(row), len(t.columns))
				}
				full := make([]string, len(t.columns))
				copy(full, row)
				t.rows = append(t.rows, full)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if len(patch.Controls) > 0 || len(patch.TabOrder) > 0 {
		err := editTable(tmp, msi, "Control", func(t *table) error {
			next, text := t.col("Control_Next"), t.col("Text")
			for _, row := range t.rows {
				row[text] = strayRe.ReplaceAllString(row[text], "")
				if _, ok := patch.TabOrder[row[0]]; ok {
					row[next] = "" // the compiler's own order is replaced whole
				}
			}
			for dialog, order := range patch.TabOrder {
				for i, control := range order {
					row := t.find(dialog, control)
					if row == nil {
						return fmt.Errorf("control %s.%s not found", dialog, control)
					}
					row[next] = order[(i+1)%len(order)]
				}
			}
			for _, c := range patch.Controls {
				row := t.find(c.Dialog, c.Control)
				if row == nil {
					return fmt.Errorf("control %s.%s not found", c.Dialog, c.Control)
				}
				if c.AddAttributes != 0 {
					attrs, err := strconv.Atoi(row[t.col("Attributes")])
					if err != nil {
						return err
					}
					row[t.col("Attributes")] = strconv.Itoa(attrs | c.AddAttributes)
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if len(patch.TabOrder) > 0 {
		err := editTable(tmp, msi, "Dialog", func(t *table) error {
			for dialog, order := range patch.TabOrder {
				row := t.find(dialog)
				if row == nil {
					return fmt.Errorf("dialog %s not found", dialog)
				}
				row[t.col("Control_First")] = order[0]
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	if patch.Language != nil {
		if err := localize(tmp, msi, patch.Language); err != nil {
			return err
		}
	}

	if !isASCII(patch.ProductName) {
		if err := inlineProductName(tmp, msi, patch.ProductName); err != nil {
			return err
		}
	}

	if utf8 {
		platform, lcid := "x64", 1033
		if arch == "x86" {
			platform = "Intel"
		}
		if patch.Language != nil {
			lcid = patch.Language.LCID
		}
		template := fmt.Sprintf("%s;%d", platform, lcid)
		if out, err := exec.Command("msibuild", msi, "-s", patch.Subject, patch.Author, template).CombinedOutput(); err != nil {
			return fmt.Errorf("set summary information: %v\n%s", err, out)
		}
	}
	data, err := os.ReadFile(msi)
	if err != nil {
		return err
	}
	if utf8 {
		if err := setSummaryUTF8(data); err != nil {
			return err
		}
	}
	return os.WriteFile(outPath, data, 0o644)
}

// decodeTables puts back the encoded text in every table.
func decodeTables(dir, msi string) error {
	out, err := exec.Command("msiinfo", "tables", msi).Output()
	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}
	for _, name := range strings.Fields(string(out)) {
		// Tables that start with _ are not real ones, and those that hold
		// files have no text.
		if strings.HasPrefix(name, "_") || name == "Binary" || name == "Icon" {
			continue
		}
		cmd := exec.Command("msiinfo", "export", msi, name)
		cmd.Dir = dir
		data, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("export table %s: %w", name, err)
		}
		if !tokenRe.Match(data) {
			continue
		}
		if err := editTable(dir, msi, name, func(t *table) error { decodeTable(t); return nil }); err != nil {
			return err
		}
	}
	return nil
}

// table is an MSI table in its text form (.idt): three header lines, then
// one tab-separated row per line.
type table struct {
	header  [3]string
	columns []string
	rows    [][]string
}

func (t *table) col(name string) int {
	for i, c := range t.columns {
		if c == name {
			return i
		}
	}
	panic("no column " + name)
}

// find returns the row whose first columns equal key.
func (t *table) find(key ...string) []string {
rows:
	for _, row := range t.rows {
		for i, k := range key {
			if row[i] != k {
				continue rows
			}
		}
		return row
	}
	return nil
}

// editTable exports a table from the MSI, lets edit change it, and
// imports it back, checking that nothing else was lost on the way.
func editTable(dir, msi, name string, edit func(*table) error) error {
	export := func() ([]byte, error) {
		cmd := exec.Command("msiinfo", "export", msi, name)
		cmd.Dir = dir // some tables also write files where they are exported
		return cmd.Output()
	}
	out, err := export()
	if err != nil {
		return fmt.Errorf("export table %s: %w", name, err)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\r\n"), "\r\n")
	if len(lines) < 3 {
		return fmt.Errorf("table %s: unexpected export", name)
	}
	t := &table{columns: strings.Split(lines[0], "\t")}
	copy(t.header[:], lines[:3])
	for _, line := range lines[3:] {
		row := strings.Split(line, "\t")
		if len(row) != len(t.columns) {
			return fmt.Errorf("table %s: a value contains a line break or tab, which cannot be edited: %.60q", name, line)
		}
		t.rows = append(t.rows, row)
	}
	if err := edit(t); err != nil {
		return fmt.Errorf("table %s: %w", name, err)
	}
	var b strings.Builder
	for _, h := range t.header {
		b.WriteString(h + "\r\n")
	}
	for _, row := range t.rows {
		for _, v := range row {
			if strings.ContainsAny(v, "\t\r\n") {
				return fmt.Errorf("table %s: value %.40q has a tab or line break", name, v)
			}
		}
		b.WriteString(strings.Join(row, "\t") + "\r\n")
	}
	idt := filepath.Join(dir, name+".idt")
	if err := os.WriteFile(idt, []byte(b.String()), 0o644); err != nil {
		return err
	}
	if out, err := exec.Command("msibuild", msi, "-i", idt).CombinedOutput(); err != nil {
		return fmt.Errorf("import table %s: %v\n%s", name, err, out)
	}
	back, err := export()
	if err != nil {
		return fmt.Errorf("re-export table %s: %w", name, err)
	}
	if got, want := sortedLines(string(back)), sortedLines(b.String()); got != want {
		return fmt.Errorf("table %s did not survive the edit unchanged", name)
	}
	return nil
}

func sortedLines(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\r\n"), "\r\n")
	sort.Strings(lines[min(3, len(lines)):])
	return strings.Join(lines, "\n")
}
