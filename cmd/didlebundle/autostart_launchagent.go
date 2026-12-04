package main

import (
	"path/filepath"
	"strings"
)

// macOS autostart: one LaunchAgent plist in ~/Library/LaunchAgents. launchd reads that folder at login, so writing or
// removing the file is the whole job; didle never runs launchctl (a loaded copy of the job only starts the hidden
// launcher, which returns at once, so there is nothing to unload). U: nothing here ran on a Mac (S launchd.plist(5)).

const launchAgentLabel = "app.didle.launcher"

func (e autostartEnv) launchAgentFile() string {
	return filepath.Join(e.Home, "Library", "LaunchAgents", launchAgentLabel+".plist")
}

// plistEscape escapes text for an XML string element; control characters cannot appear in XML 1.0 and are dropped.
func plistEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r < 0x20 || r == 0x7f:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func plistUnescape(s string) string {
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&").Replace(s)
}

// launchAgentText is the plist. ProgramArguments is an argv array, so no shell quoting is involved.
func (e autostartEnv) launchAgentText() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + launchAgentLabel + `</string>
	<key>ProgramArguments</key>
	<array>
`)
	for _, a := range e.autostartCommand() {
		b.WriteString("\t\t<string>" + plistEscape(a) + "</string>\n")
	}
	b.WriteString(`	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
</dict>
</plist>
`)
	return b.String()
}

// launchAgentArgs reads the ProgramArguments strings back out of a plist we wrote.
func launchAgentArgs(text string) []string {
	_, rest, ok := strings.Cut(text, "<key>ProgramArguments</key>")
	if !ok {
		return nil
	}
	arr, _, _ := strings.Cut(rest, "</array>")
	var out []string
	for _, ln := range strings.Split(arr, "\n") {
		ln = strings.TrimSpace(ln)
		if strings.HasPrefix(ln, "<string>") && strings.HasSuffix(ln, "</string>") {
			out = append(out, plistUnescape(strings.TrimSuffix(strings.TrimPrefix(ln, "<string>"), "</string>")))
		}
	}
	return out
}
