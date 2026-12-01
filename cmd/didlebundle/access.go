package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Dashboard access (decision D6, 2026-11-30): the dashboard is on this computer only unless the owner switches the
// setting to "lan" or "tailscale". Only the dashboard moves; the tap, the control API and the sockets stay on
// 127.0.0.1 in every mode. Exposed access needs the token gate (see MinTokenLen and EnsureToken).

const (
	AccessTailscale = "tailscale"
	// MinTokenLen is the shortest watch token an exposed dashboard accepts (24 random bytes encode to 32).
	MinTokenLen = 32
)

// NetIface is one network interface as the launcher sees it; production fills it from net.Interfaces.
type NetIface struct {
	Name string
	Up   bool
	IPs  []net.IP
}

// SystemInterfaces lists the interfaces with their addresses.
func SystemInterfaces() ([]NetIface, error) {
	all, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var out []NetIface
	for _, ifc := range all {
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		n := NetIface{Name: ifc.Name, Up: ifc.Flags&net.FlagUp != 0}
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok {
				n.IPs = append(n.IPs, ipn.IP)
			}
		}
		out = append(out, n)
	}
	return out, nil
}

// Exposed reports whether the access setting puts the dashboard on a network.
func Exposed(access string) bool { return access == AccessLAN || access == AccessTailscale }

var cgnat = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

// tailscaleIP: Tailscale hands out IPv4 addresses from 100.64.0.0/10 (S, Tailscale documentation; U on this
// machine: no tailscale interface was available to look at).
func tailscaleIP(ip net.IP) bool { return ip.To4() != nil && cgnat.Contains(ip) }

// lanIP is a private IPv4 address (RFC 1918) that is not loopback, link-local or the Tailscale range.
func lanIP(ip net.IP) bool {
	v4 := ip.To4()
	return v4 != nil && v4.IsPrivate() && !tailscaleIP(ip)
}

// virtualIface names the container and VM bridges that are never "the home network"; --iface can still pick one.
func virtualIface(name string) bool {
	for _, p := range []string{"docker", "br-", "veth", "virbr", "vmnet", "vboxnet", "podman", "cni"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// ResolveBind returns the host the dashboard listens on for the given settings. loopback always gives 127.0.0.1.
// The result is never 0.0.0.0, never "::" and never a public address.
func ResolveBind(set Settings, ifs []NetIface) (string, error) {
	switch set.Access {
	case "", AccessLoopback:
		return "127.0.0.1", nil
	case AccessTailscale:
		var ips []string
		for _, n := range ifs {
			if !n.Up {
				continue
			}
			for _, ip := range n.IPs {
				if tailscaleIP(ip) {
					ips = append(ips, ip.String())
				}
			}
		}
		if len(ips) == 0 {
			return "", errors.New("access \"tailscale\": no Tailscale address (100.64.x.x to 100.127.x.x) was found on this computer; install Tailscale and sign in, or choose access \"loopback\"")
		}
		sort.Strings(ips)
		return ips[0], nil
	case AccessLAN:
		cands := map[string]string{} // address -> interface
		for _, n := range ifs {
			if !n.Up || (set.Iface != "" && n.Name != set.Iface) || (set.Iface == "" && virtualIface(n.Name)) {
				continue
			}
			for _, ip := range n.IPs {
				if lanIP(ip) {
					cands[ip.String()] = n.Name
				}
			}
		}
		switch len(cands) {
		case 0:
			if set.Iface != "" {
				return "", fmt.Errorf("access \"lan\": interface %q has no private address (10.x, 172.16 to 31.x, 192.168.x) or is not up", set.Iface)
			}
			return "", errors.New("access \"lan\": no private network address was found on this computer; connect to your network, or choose access \"loopback\"")
		case 1:
			for ip := range cands {
				return ip, nil
			}
		}
		var names []string
		for ip, n := range cands {
			names = append(names, n+" ("+ip+")")
		}
		sort.Strings(names)
		return "", fmt.Errorf("access \"lan\": several private interfaces found: %s; pick one with --iface NAME", strings.Join(names, ", "))
	}
	return "", fmt.Errorf("access %q is not known; the choices are loopback, lan and tailscale", set.Access)
}

// EnsureToken returns the watch token stored in file, creating a random one (0600) when the file is missing or
// empty. d2bot reads the same file, so the gate it applies uses this value. A stored token shorter than MinTokenLen
// is refused rather than silently kept: the owner may have typed a weak one.
func EnsureToken(file string, random io.Reader) (string, error) {
	b, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if tok := strings.TrimSpace(string(b)); tok != "" {
		if len(tok) < MinTokenLen {
			return "", fmt.Errorf("the access token in %s is too short for an exposed dashboard (%d characters, need %d); delete the file to get a new one", filepath.Base(file), len(tok), MinTokenLen)
		}
		return tok, nil
	}
	raw := make([]byte, 24)
	if _, err := io.ReadFull(random, raw); err != nil {
		return "", err
	}
	tok := base64.RawURLEncoding.EncodeToString(raw)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(file, []byte(tok+"\n"), 0o600); err != nil {
		return "", err
	}
	securePath(file, false) // Windows ignores 0600: owner-only ACL there
	return tok, nil
}

// RandomSource is crypto/rand in production; tests pass a fixed reader.
var RandomSource io.Reader = rand.Reader
