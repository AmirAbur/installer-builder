package build

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// wixl drops text outside Windows-1252, so such characters travel through
// it as ASCII tokens (~U05D0~) and are put back in the finished tables.
var tokenRe = regexp.MustCompile(`~U([0-9A-F]{4,6})~`)

// EncodeText replaces every non-ASCII character of s with a token.
func EncodeText(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 128 {
			b.WriteRune(r)
		} else {
			fmt.Fprintf(&b, "~U%04X~", r)
		}
	}
	return b.String()
}

func decodeText(s string) string {
	return tokenRe.ReplaceAllStringFunc(s, func(tok string) string {
		n, err := strconv.ParseInt(tok[2:len(tok)-1], 16, 32)
		if err != nil {
			return tok
		}
		return string(rune(n))
	})
}

func isASCII(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r > 127 }) < 0
}

// decodeTable puts the original text back in every value of t.
func decodeTable(t *table) {
	for _, row := range t.rows {
		for i, v := range row {
			row[i] = decodeText(v)
		}
	}
}

// textKey identifies a wizard text regardless of its spacing: the dialogs
// that come with the compiler have stray runs of spaces inside words.
func textKey(s string) string { return strings.Join(strings.Fields(s), "") }

var strayRe = regexp.MustCompile(` {3,}`)

// Control attribute bits for right-to-left text.
const (
	rtlReading   = 0x20
	rightAligned = 0x40
	leftScroll   = 0x80
)

// rtlAttributes are the bits each control type needs in a right-to-left
// dialog. Fields for paths and values stay left-to-right.
var rtlAttributes = map[string]int{
	"Text":             rtlReading | rightAligned | leftScroll,
	"ScrollableText":   rtlReading | rightAligned | leftScroll,
	"ListBox":          rtlReading | rightAligned | leftScroll,
	"CheckBox":         rtlReading | rightAligned,
	"RadioButtonGroup": rtlReading | rightAligned,
	"PushButton":       rtlReading,
}

func addBits(row []string, col, bits int) error {
	n := 0 // an empty value means no attributes
	if row[col] != "" {
		var err error
		if n, err = strconv.Atoi(row[col]); err != nil {
			return err
		}
	}
	row[col] = strconv.Itoa(n | bits)
	return nil
}

// mirror moves a box to the mirrored position in a container.
func mirror(row []string, x, width, container int) error {
	left, err := strconv.Atoi(row[x])
	if err != nil {
		return err
	}
	w, err := strconv.Atoi(row[width])
	if err != nil {
		return err
	}
	row[x] = strconv.Itoa(container - left - w)
	return nil
}

// localize translates the wizard and, for a right-to-left language,
// mirrors its layout. Every fixed text must have a translation.
func localize(dir, msi string, l *Language) error {
	translate := func(s string) (string, error) {
		// Texts may start with a font, such as {\WixUI_Font_Title}.
		font := ""
		if strings.HasPrefix(s, `{\`) {
			if end := strings.Index(s, "}"); end > 0 {
				font, s = s[:end+1], s[end+1:]
			}
		}
		if t, ok := l.Text[textKey(s)]; ok {
			return font + t, nil
		}
		if !isASCII(s) || strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") && !strings.Contains(s, " ") {
			return font + s, nil
		}
		return "", fmt.Errorf("no translation for %q", s)
	}

	width := map[string]int{}
	err := editTable(dir, msi, "Dialog", func(t *table) error {
		title, w, attrs := t.col("Title"), t.col("Width"), t.col("Attributes")
		for _, row := range t.rows {
			n, err := strconv.Atoi(row[w])
			if err != nil {
				return err
			}
			width[row[0]] = n
			if row[title], err = translate(row[title]); err != nil {
				return err
			}
			if l.RightToLeft {
				// right-to-left reading, right aligned, scroll bar on the left
				if err := addBits(row, attrs, 0x80|0x100|0x200); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	groupWidth := map[string]int{} // radio group property -> width
	err = editTable(dir, msi, "Control", func(t *table) error {
		typ, x, w, attrs := t.col("Type"), t.col("X"), t.col("Width"), t.col("Attributes")
		text, prop := t.col("Text"), t.col("Property")
		for _, row := range t.rows {
			switch row[typ] {
			case "Text", "PushButton", "CheckBox":
				if row[text] != "" && !l.Keep[row[1]] {
					var err error
					if row[text], err = translate(row[text]); err != nil {
						return fmt.Errorf("%s.%s: %w", row[0], row[1], err)
					}
				}
			case "RadioButtonGroup":
				n, err := strconv.Atoi(row[w])
				if err != nil {
					return err
				}
				groupWidth[row[prop]] = n
			}
			if l.RightToLeft {
				if err := mirror(row, x, w, width[row[0]]); err != nil {
					return err
				}
				if bits := rtlAttributes[row[typ]]; bits != 0 {
					if err := addBits(row, attrs, bits); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	err = editTable(dir, msi, "RadioButton", func(t *table) error {
		text, x, w := t.col("Text"), t.col("X"), t.col("Width")
		for _, row := range t.rows {
			var err error
			if row[text], err = translate(row[text]); err != nil {
				return err
			}
			if l.RightToLeft {
				if err := mirror(row, x, w, groupWidth[row[0]]); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	err = editTable(dir, msi, "UIText", func(t *table) error {
		for _, row := range t.rows {
			if v, ok := l.Text[textKey(row[1])]; ok {
				row[1] = v
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if l.RightToLeft {
		return flipBitmaps(dir, msi, "WixUI_Bmp_Dialog", "WixUI_Bmp_Banner")
	}
	return nil
}

// setSummaryUTF8 marks the summary information as UTF-8. msibuild writes
// its text as UTF-8 but always labels it Windows-1252, so the label is
// changed in the finished file.
func setSummaryUTF8(msi []byte) error {
	// The id of the summary information section, the section's offset,
	// size and property count, and the first property: number 1, the codepage.
	fmtid := []byte{0xe0, 0x85, 0x9f, 0xf2, 0xf9, 0x4f, 0x68, 0x10, 0xab, 0x91, 0x08, 0x00, 0x2b, 0x27, 0xb3, 0xd9}
	le := binary.LittleEndian
	for from := 0; ; {
		i := bytes.Index(msi[from:], fmtid)
		if i < 0 {
			return errors.New("summary information not found")
		}
		i += from
		from = i + 1
		if i < 28 || i+20 > len(msi) {
			continue
		}
		section := i - 28 + int(le.Uint32(msi[i+16:]))
		if section+16 > len(msi) || le.Uint32(msi[section+8:]) != 1 {
			continue
		}
		value := section + int(le.Uint32(msi[section+12:]))
		if value+8 > len(msi) || le.Uint32(msi[value:]) != 2 || le.Uint16(msi[value+4:]) != 1252 {
			continue
		}
		le.PutUint16(msi[value+4:], 65001)
		return nil
	}
}

// inlineProductName writes the product name itself into the wizard's texts.
// In a UTF-8 database, Windows Installer drops everything that follows a
// property whose value is not ASCII.
func inlineProductName(dir, msi, name string) error {
	name = strings.NewReplacer("[", `[\[]`, "]", `[\]]`, "{", `[\{]`, "}", `[\}]`).Replace(name)
	for tableName, column := range map[string]string{"Dialog": "Title", "Control": "Text", "RadioButton": "Text"} {
		err := editTable(dir, msi, tableName, func(t *table) error {
			col := t.col(column)
			for _, row := range t.rows {
				row[col] = strings.ReplaceAll(row[col], "[ProductName]", name)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
