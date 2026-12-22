package wxs

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strings"
)

// uuidV5 derives a name-based UUID (RFC 9562, version 5) from a namespace
// GUID and a name, formatted upper-case as MSI expects.
func uuidV5(namespace, name string) string {
	ns, err := hex.DecodeString(strings.ReplaceAll(strings.Trim(namespace, "{}"), "-", ""))
	if err != nil || len(ns) != 16 {
		panic(fmt.Sprintf("invalid namespace GUID %q", namespace))
	}
	h := sha1.New()
	h.Write(ns)
	h.Write([]byte(name))
	u := h.Sum(nil)[:16]
	u[6] = (u[6] & 0x0f) | 0x50
	u[8] = (u[8] & 0x3f) | 0x80
	s := strings.ToUpper(hex.EncodeToString(u))
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
}
