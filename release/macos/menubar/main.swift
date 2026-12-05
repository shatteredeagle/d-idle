// d.idle menu bar helper (card mactray; design: docs/research/mac-menubar-2026-12-05.md).
//
// A dumb renderer. All policy (labels, which entries are enabled, the icon level, the opt-out) lives in Go, where it is unit
// tested: this program runs `didle tray model --json` every few seconds, draws what it says, and runs `didle tray do ID` when an
// entry is chosen. It reads no status file and no token and talks to d.idle through nothing else. The only entry it handles
// itself is "hide" (quit this icon; it never stops d.idle).
//
//   d.idle-menubar --didle PATH_TO_DIDLE [--data DIR]
//
// Built with: swiftc -O -swift-version 5 -o d.idle-menubar release/macos/menubar/main.swift (no packages, AppKit only).
import AppKit
import Foundation

// MARK: arguments and the single-instance lock

var didlePath = ""
var dataDir = ""
do {
    var it = CommandLine.arguments.dropFirst().makeIterator()
    while let a = it.next() {
        switch a {
        case "--didle": didlePath = it.next() ?? ""
        case "--data": dataDir = it.next() ?? ""
        default: break
        }
    }
}
if didlePath.isEmpty || !FileManager.default.isExecutableFile(atPath: didlePath) {
    FileHandle.standardError.write(Data("d.idle-menubar: --didle PATH is missing or not executable\n".utf8))
    exit(64)
}

// The lock lives next to the working copy (<support>/menubar.lock), so two helpers of one user never run; the kernel drops it
// when the process ends, however it ends.
let supportDir = URL(fileURLWithPath: didlePath).deletingLastPathComponent().deletingLastPathComponent().path
let lockFD = open(supportDir + "/menubar.lock", O_CREAT | O_RDWR, 0o600)
if lockFD < 0 || flock(lockFD, LOCK_EX | LOCK_NB) != 0 { exit(0) }  // another copy is the icon

// MARK: running the didle CLI

func runDidle(_ args: [String]) -> (status: Int32, out: Data) {
    let p = Process()
    p.executableURL = URL(fileURLWithPath: didlePath)
    p.arguments = (dataDir.isEmpty ? [] : ["--data", dataDir]) + args
    let pipe = Pipe()
    p.standardOutput = pipe
    p.standardError = FileHandle.nullDevice
    p.standardInput = FileHandle.nullDevice
    do { try p.run() } catch { return (-1, Data()) }
    let out = pipe.fileHandleForReading.readDataToEndOfFile()
    p.waitUntilExit()
    return (p.terminationStatus, out)
}

// MARK: the model (the JSON of `didle tray model --json`, schema 1)

struct Item {
    var id: String
    var label: String
    var enabled: Bool
    var checked: Bool
}

struct Model {
    var enabled = true
    var icon = "idle"  // idle, ok, attention, error
    var badge = false
    var tip = "d.idle"
    var items: [Item] = []
}

func readModel() -> Model? {
    let r = runDidle(["tray", "model", "--json"])
    guard let j = try? JSONSerialization.jsonObject(with: r.out) as? [String: Any],
          (j["schema"] as? Int) == 1, let raw = j["items"] as? [[String: Any]] else { return nil }
    var m = Model()
    m.enabled = (j["enabled"] as? Bool) ?? true
    m.icon = (j["icon"] as? String) ?? "idle"
    m.badge = (j["badge"] as? Bool) ?? false
    m.tip = (j["tip"] as? String) ?? "d.idle"
    m.items = raw.map {
        Item(id: ($0["id"] as? String) ?? "", label: ($0["label"] as? String) ?? "",
             enabled: ($0["enabled"] as? Bool) ?? false, checked: ($0["checked"] as? Bool) ?? false)
    }
    return m
}

// MARK: the icon: a monochrome "d", drawn at any scale (no image files); a dot for attention or error

func glyph(icon: String, badge: Bool) -> NSImage {
    let size = NSSize(width: 18, height: 18)
    let img = NSImage(size: size, flipped: false) { rect in
        let font = NSFont.systemFont(ofSize: 15, weight: .heavy)
        // alpha only carries the shape of a template image; the idle "d" is lighter so a stopped d.idle reads as off
        let alpha: CGFloat = icon == "idle" ? 0.55 : 1.0
        let attrs: [NSAttributedString.Key: Any] = [.font: font, .foregroundColor: NSColor.labelColor.withAlphaComponent(alpha)]
        let s = NSAttributedString(string: "d", attributes: attrs)
        let b = s.size()
        s.draw(at: NSPoint(x: (rect.width - b.width) / 2 - 1, y: (rect.height - b.height) / 2))
        if badge {
            let color = icon == "error" ? NSColor.systemRed : NSColor.systemOrange
            color.setFill()
            NSBezierPath(ovalIn: NSRect(x: rect.width - 8, y: rect.height - 8, width: 7, height: 7)).fill()
        }
        return true
    }
    img.isTemplate = !badge  // template (the menu bar tints it) unless a coloured dot is part of it
    return img
}

// MARK: a trace for drills: DIDLE_MENUBAR_TRACE=FILE appends what the item looks like (nothing is written otherwise)

func trace(_ line: String, _ item: NSStatusItem? = nil) {
    guard let path = ProcessInfo.processInfo.environment["DIDLE_MENUBAR_TRACE"], !path.isEmpty else { return }
    var l = "\(Date()) pid \(getpid()) \(line)"
    if let b = item?.button, let w = b.window {
        l += " frame \(w.frame) visible \(w.isVisible) screen \(w.screen != nil) template \(b.image?.isTemplate ?? false) tip \(b.toolTip ?? "")"
    }
    if let h = FileHandle(forWritingAtPath: path) ?? { FileManager.default.createFile(atPath: path, contents: nil); return FileHandle(forWritingAtPath: path) }() {
        h.seekToEndOfFile(); h.write(Data((l + "\n").utf8)); h.closeFile()
    }
}

// MARK: the app

final class Delegate: NSObject, NSApplicationDelegate, NSMenuDelegate {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    let menu = NSMenu()
    var shown: [String] = []  // ids of the rows now in the menu (a separator is "")
    var open = false
    var busy = false
    var misses = 0
    var timer: Timer?

    func applicationDidFinishLaunching(_ n: Notification) {
        menu.autoenablesItems = false
        menu.delegate = self
        item.menu = menu
        item.button?.image = glyph(icon: "idle", badge: false)
        item.button?.setAccessibilityLabel("d.idle")
        item.button?.toolTip = "d.idle"
        trace("started", item)
        refresh()
        timer = Timer.scheduledTimer(withTimeInterval: 3, repeats: true) { [weak self] _ in self?.refresh() }
        if ProcessInfo.processInfo.environment["DIDLE_MENUBAR_TRACE"] != nil {
            Timer.scheduledTimer(withTimeInterval: 0.5, repeats: true) { [weak self] _ in self?.pollClick() }
        }
        signal(SIGTERM) { _ in exit(0) }
    }

    func menuWillOpen(_ menu: NSMenu) { open = true; refresh() }
    func menuDidClose(_ menu: NSMenu) { open = false }

    func refresh() {
        if busy { return }
        busy = true
        DispatchQueue.global(qos: .utility).async {
            let m = readModel()
            DispatchQueue.main.async {
                self.busy = false
                self.apply(m)
            }
        }
    }

    func apply(_ model: Model?) {
        guard let m = model else {
            misses += 1
            if misses >= 3 { show(Model(enabled: true, icon: "error", badge: true, tip: "d.idle: cannot read its status", items: [
                Item(id: "", label: "d.idle: cannot read its status", enabled: false, checked: false),
                Item(id: "hide", label: "Quit this menu bar icon (d.idle keeps running)", enabled: true, checked: false)])) }
            return
        }
        misses = 0
        if !m.enabled { NSApp.terminate(nil); return }  // didle tray off, or DIDLE_NO_TRAY
        show(m)
    }

    func show(_ m: Model) {
        item.button?.image = glyph(icon: m.icon, badge: m.badge)
        item.button?.toolTip = m.tip
        trace("model icon=\(m.icon) badge=\(m.badge) rows=\(m.items.map { $0.id.isEmpty ? "-" : $0.id + (($0.enabled) ? "+" : "!") + ($0.checked ? "*" : "") }.joined(separator: ","))", item)
        let ids = m.items.map { $0.id }
        if ids == shown && menu.items.count == ids.count {  // same rows: change them in place (also while the menu is open)
            for (row, it) in zip(menu.items, m.items) where !it.id.isEmpty { fill(row, it) }
            return
        }
        if open { return }  // a different shape waits until the menu is closed
        menu.removeAllItems()
        for it in m.items {
            if it.id.isEmpty { menu.addItem(.separator()); continue }
            let row = NSMenuItem(title: it.label, action: #selector(chosen(_:)), keyEquivalent: "")
            row.target = self
            row.representedObject = it.id
            fill(row, it)
            menu.addItem(row)
        }
        shown = ids
    }

    func fill(_ row: NSMenuItem, _ it: Item) {
        row.title = it.label
        row.isEnabled = it.enabled
        row.state = it.checked ? .on : .off
        if it.id == "status" { row.action = nil }  // the headline is text, not a button
    }

    // Drill hook, only with DIDLE_MENUBAR_TRACE set: a file FILE.click holding an entry id acts as a click on that row, so a drill
    // without Accessibility permission can run the same code path as a mouse click (and is the only way the file is read).
    func pollClick() {
        guard let path = ProcessInfo.processInfo.environment["DIDLE_MENUBAR_TRACE"], !path.isEmpty,
              let raw = try? String(contentsOfFile: path + ".click", encoding: .utf8) else { return }
        try? FileManager.default.removeItem(atPath: path + ".click")
        if let row = menu.items.first(where: { ($0.representedObject as? String) == raw.trimmingCharacters(in: .whitespacesAndNewlines) }) {
            if row.isEnabled { chosen(row) } else { trace("click on a disabled row ignored: \(raw)") }
        }
    }

    @objc func chosen(_ s: NSMenuItem) {
        guard let id = s.representedObject as? String else { return }
        trace("chosen \(id)")
        if id == "hide" { NSApp.terminate(nil); return }  // only the icon; d.idle is not touched
        DispatchQueue.global(qos: .userInitiated).async {
            _ = runDidle(["tray", "do", id])
            DispatchQueue.main.async { self.refresh() }
        }
        for delay in [1.0, 3.0] {  // Start and Stop take a moment: show the new state without waiting for the poll
            DispatchQueue.main.asyncAfter(deadline: .now() + delay) { self.refresh() }
        }
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)  // no Dock icon, no menu bar of its own
let delegate = Delegate()
app.delegate = delegate
app.run()
