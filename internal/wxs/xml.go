package wxs

import (
	"encoding/xml"
	"strings"

	"github.com/AmirAbur/installer-builder/internal/build"
)

// node is a minimal XML element; attributes keep insertion order so the
// generated source is stable and diff-friendly.
type node struct {
	name     string
	attrs    [][2]string
	children []*node
	text     string // text content; used only when there are no children
	raw      string // ready-made XML written as it is, in place of the element
}

func el(name string, attrs ...string) *node {
	n := &node{name: name}
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i+1] != "" {
			n.attrs = append(n.attrs, [2]string{attrs[i], attrs[i+1]})
		}
	}
	return n
}

func (n *node) add(children ...*node) *node {
	n.children = append(n.children, children...)
	return n
}

func (n *node) write(b *strings.Builder, depth int) {
	if n.raw != "" {
		b.WriteString(build.EncodeText(n.raw))
		return
	}
	indent := strings.Repeat("  ", depth)
	b.WriteString(indent + "<" + n.name)
	for _, a := range n.attrs {
		b.WriteString(" " + a[0] + `="`)
		value := a[1]
		if a[0] != "Source" && a[0] != "SourceFile" { // paths on this machine
			value = build.EncodeText(value)
		}
		xml.EscapeText(b, []byte(value))
		b.WriteString(`"`)
	}
	if len(n.children) == 0 && n.text != "" {
		b.WriteString(">")
		xml.EscapeText(b, []byte(build.EncodeText(n.text)))
		b.WriteString("</" + n.name + ">\n")
		return
	}
	if len(n.children) == 0 {
		b.WriteString(" />\n")
		return
	}
	b.WriteString(">\n")
	for _, c := range n.children {
		c.write(b, depth+1)
	}
	b.WriteString(indent + "</" + n.name + ">\n")
}
