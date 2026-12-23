package build

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// flipBitmaps mirrors pictures stored in the MSI, so that they fit a
// right-to-left layout.
func flipBitmaps(dir, msi string, names ...string) error {
	// Exporting the Binary table writes each stream to Binary/Binary.<name>.
	cmd := exec.Command("msiinfo", "export", msi, "Binary")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("export table Binary: %v\n%s", err, out)
	}
	for _, name := range names {
		stream := "Binary." + name
		data, err := os.ReadFile(filepath.Join(dir, "Binary", stream))
		if err != nil {
			return err
		}
		flipped, err := flipBMP(data)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		file := filepath.Join(dir, name+".bmp")
		if err := os.WriteFile(file, flipped, 0o644); err != nil {
			return err
		}
		if out, err := exec.Command("msibuild", msi, "-a", stream, file).CombinedOutput(); err != nil {
			return fmt.Errorf("replace %s: %v\n%s", name, err, out)
		}
	}
	return nil
}

// flipBMP mirrors an 8-bit bitmap, plain or RLE8 compressed, left to
// right. The result is not compressed.
func flipBMP(b []byte) ([]byte, error) {
	le := binary.LittleEndian
	if len(b) < 54 || b[0] != 'B' || b[1] != 'M' {
		return nil, errors.New("not a BMP file")
	}
	offset := int(le.Uint32(b[10:]))
	w, h := int(int32(le.Uint32(b[18:]))), int(int32(le.Uint32(b[22:])))
	compression := le.Uint32(b[30:])
	if le.Uint16(b[28:]) != 8 || compression > 1 || w <= 0 || h <= 0 || w > 1<<14 || h > 1<<14 || offset < 54 || offset > len(b) {
		return nil, errors.New("only 8-bit BMP files are supported")
	}
	stride := (w + 3) &^ 3
	pix := make([]byte, stride*h)
	src := b[offset:]
	if compression == 0 {
		if len(src) < len(pix) {
			return nil, errors.New("BMP file is cut short")
		}
		copy(pix, src)
	} else if err := decodeRLE8(pix, src, w, h, stride); err != nil {
		return nil, err
	}
	for y := 0; y < h; y++ {
		row := pix[y*stride : y*stride+w]
		for i, j := 0, w-1; i < j; i, j = i+1, j-1 {
			row[i], row[j] = row[j], row[i]
		}
	}
	out := append(append([]byte{}, b[:offset]...), pix...)
	le.PutUint32(out[2:], uint32(len(out)))
	le.PutUint32(out[30:], 0) // not compressed
	le.PutUint32(out[34:], uint32(len(pix)))
	return out, nil
}

func decodeRLE8(pix, src []byte, w, h, stride int) error {
	x, y := 0, 0
	put := func(c byte) {
		if x < w && y < h {
			pix[y*stride+x] = c
		}
		x++
	}
	for i := 0; i+1 < len(src); {
		n, c := int(src[i]), src[i+1]
		i += 2
		switch {
		case n > 0:
			for ; n > 0; n-- {
				put(c)
			}
		case c == 0: // end of line
			x, y = 0, y+1
		case c == 1: // end of picture
			return nil
		case c == 2: // move
			if i+1 >= len(src) {
				return errors.New("BMP file is cut short")
			}
			x, y = x+int(src[i]), y+int(src[i+1])
			i += 2
		default: // c literal pixels, padded to an even count
			if i+int(c) > len(src) {
				return errors.New("BMP file is cut short")
			}
			for _, v := range src[i : i+int(c)] {
				put(v)
			}
			i += (int(c) + 1) &^ 1
		}
	}
	return nil
}
