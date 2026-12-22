// Package build compiles generated WiX source into an MSI.
package build

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ErrNoCompiler means no supported WiX compiler was found on PATH.
var ErrNoCompiler = errors.New("wixl and msibuild are needed on PATH; on Debian/Ubuntu install them with: apt-get install wixl msitools")

// MSI compiles wxsSource to outPath with wixl, the WiX-compatible compiler
// from msitools. arch is x64 or x86. secureProps become the MSI's
// SecureCustomProperties list.
func MSI(wxsSource, outPath, arch string, secureProps []string) error {
	wixl, err := exec.LookPath("wixl")
	if err != nil {
		return ErrNoCompiler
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
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd := exec.Command(wixl, "-a", arch, "--ext", "ui", "-o", outPath, src)
	cmd.Stdout = &stderr
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("wixl failed: %v\n%s", err, stderr.String())
	}

	msibuild, err := exec.LookPath("msibuild")
	if err != nil {
		os.Remove(outPath)
		return ErrNoCompiler
	}
	// Property names are validated as [A-Z0-9_], so they are safe in the query.
	query := fmt.Sprintf("UPDATE `Property` SET `Value` = '%s' WHERE `Property` = 'SecureCustomProperties'",
		strings.Join(secureProps, ";"))
	if out, err := exec.Command(msibuild, outPath, "-q", query).CombinedOutput(); err != nil {
		os.Remove(outPath)
		return fmt.Errorf("msibuild failed: %v\n%s", err, out)
	}
	return nil
}
