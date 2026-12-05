package dbusmini

import (
	"fmt"
	"sort"
	"strings"
)

const introHeader = `<!DOCTYPE node PUBLIC "-//freedesktop//DTD D-BUS Object Introspection 1.0//EN" "http://www.freedesktop.org/standards/dbus/1.0/introspect.dtd">` + "\n"

func xmlEsc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// introspect is the XML of the object at path: its interfaces, the standard ones, and the names of its children.
func (c *Conn) introspect(path ObjectPath, ifaces []*Iface) string {
	var b strings.Builder
	b.WriteString(introHeader + "<node>\n")
	b.WriteString(` <interface name="org.freedesktop.DBus.Introspectable"><method name="Introspect"><arg name="xml" type="s" direction="out"/></method></interface>` + "\n")
	b.WriteString(` <interface name="org.freedesktop.DBus.Peer"><method name="Ping"/></interface>` + "\n")
	b.WriteString(` <interface name="org.freedesktop.DBus.Properties"><method name="Get"><arg type="s" direction="in"/><arg type="s" direction="in"/><arg type="v" direction="out"/></method>` +
		`<method name="GetAll"><arg type="s" direction="in"/><arg type="a{sv}" direction="out"/></method>` +
		`<method name="Set"><arg type="s" direction="in"/><arg type="s" direction="in"/><arg type="v" direction="in"/></method>` +
		`<signal name="PropertiesChanged"><arg type="s"/><arg type="a{sv}"/><arg type="as"/></signal></interface>` + "\n")
	for _, in := range ifaces {
		fmt.Fprintf(&b, " <interface name=%q>\n", xmlEsc(in.Name))
		for _, n := range sortedKeys(in.Methods) {
			m := in.Methods[n]
			fmt.Fprintf(&b, "  <method name=%q>", xmlEsc(n))
			ins, _ := SplitSignature(m.In)
			outs, _ := SplitSignature(m.Out)
			for _, t := range ins {
				fmt.Fprintf(&b, `<arg type=%q direction="in"/>`, xmlEsc(t))
			}
			for _, t := range outs {
				fmt.Fprintf(&b, `<arg type=%q direction="out"/>`, xmlEsc(t))
			}
			b.WriteString("</method>\n")
		}
		for _, n := range sortedKeys(in.Props) {
			p := in.Props[n]
			access := "read"
			if p.Set != nil {
				access = "readwrite"
			}
			fmt.Fprintf(&b, "  <property name=%q type=%q access=%q/>\n", xmlEsc(n), xmlEsc(p.Sig), access)
		}
		for _, n := range sortedKeys(in.Signals) {
			fmt.Fprintf(&b, "  <signal name=%q>", xmlEsc(n))
			ts, _ := SplitSignature(in.Signals[n])
			for _, t := range ts {
				fmt.Fprintf(&b, "<arg type=%q/>", xmlEsc(t))
			}
			b.WriteString("</signal>\n")
		}
		b.WriteString(" </interface>\n")
	}
	prefix := strings.TrimSuffix(string(path), "/") + "/"
	kids := map[string]bool{}
	c.mu.Lock()
	for p := range c.objects {
		if rest, ok := strings.CutPrefix(string(p), prefix); ok && rest != "" {
			kids[strings.SplitN(rest, "/", 2)[0]] = true
		}
	}
	c.mu.Unlock()
	for _, k := range sortedKeys(kids) {
		fmt.Fprintf(&b, " <node name=%q/>\n", xmlEsc(k))
	}
	b.WriteString("</node>\n")
	return b.String()
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
