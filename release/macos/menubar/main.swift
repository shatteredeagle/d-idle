// d.idle menu bar helper (card mactray; design: docs/research/mac-menubar-2026-12-05.md).
//
// A dumb renderer. All policy (labels, which entries are enabled, the icon level, the opt-out) lives in Go, where it is unit
// tested: this program runs `didle tray model --json` every few seconds, draws what it says, and runs `didle tray do ID` when an
// entry is chosen. It reads no status file and no token and talks to d.idle through nothing else. "Quit d.idle" is the model's
// own action (stop, then exit): the helper runs `didle stop`, waits a bounded time, and ends only when d.idle is stopped.
//
//   d.idle-menubar --didle PATH_TO_DIDLE [--data DIR]
//
// Built with: swiftc -O -swift-version 5 -o d.idle-menubar release/macos/menubar/main.swift (no packages, AppKit only).
import AppKit
import Foundation
import UserNotifications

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

// MARK: the model (the JSON of `didle tray model --json`, schema 1; docs/tray-model.md)

struct Action {
    var argv: [String]?
    var openPath: String?
    var local: String?
    var then: String?
}

struct Item {
    var id: String
    var label: String
    var separator: Bool
    var enabled: Bool
    var checked: Bool
    var action: Action?
}

struct Model {
    var icon = "idle"  // idle, busy, ok, attention, error
    var level = ""
    var settled = false
    var tip = "d.idle"
    var items: [Item] = []
    var activate: Action?
}

func parseAction(_ v: Any?) -> Action? {
    guard let a = v as? [String: Any] else { return nil }
    return Action(argv: a["argv"] as? [String], openPath: a["open_path"] as? String, local: a["local"] as? String, then: a["then"] as? String)
}

func readModel(pending: String? = nil) -> Model? {
    let r = runDidle(["tray", "model", "--json"] + (pending.map { ["--pending", $0] } ?? []))
    guard let j = try? JSONSerialization.jsonObject(with: r.out) as? [String: Any],
          (j["schema"] as? Int) == 1, let raw = j["items"] as? [[String: Any]] else { return nil }
    var m = Model()
    let st = j["state"] as? [String: Any] ?? [:]
    m.icon = (st["icon"] as? String) ?? "idle"
    m.tip = (st["tooltip"] as? String) ?? "d.idle"
    m.level = (st["level"] as? String) ?? ""
    m.settled = (j["settled"] as? Bool) ?? false
    m.activate = parseAction(j["activate"])
    for r in raw where (r["hidden"] as? Bool) != true {
        m.items.append(Item(id: (r["id"] as? String) ?? "", label: (r["label"] as? String) ?? "",
                            separator: (r["type"] as? String) == "separator", enabled: (r["enabled"] as? Bool) ?? false,
                            checked: (r["checked"] as? Bool) ?? false, action: parseAction(r["action"])))
    }
    return m
}

// The tray setting and DIDLE_NO_TRAY: `didle tray status` says "tray icon off" (the model has no such field).
func trayOptedOut() -> Bool {
    let r = runDidle(["tray", "status"])
    return String(data: r.out, encoding: .utf8)?.contains("tray icon off") ?? false
}

// MARK: the icon: a monochrome "d", drawn at any scale (no image files); a dot for attention or error

func glyph(icon: String) -> NSImage {
    let badge = icon == "attention" || icon == "error"
    let dim = icon == "idle" || icon == "busy"
    let size = NSSize(width: 18, height: 18)
    let img = NSImage(size: size, flipped: false) { rect in
        let font = NSFont.systemFont(ofSize: 15, weight: .heavy)
        // alpha only carries the shape of a template image; the "d" is lighter (0.45) when d.idle is stopped or changing state
        let alpha: CGFloat = dim ? 0.45 : 1.0
        let attrs: [NSAttributedString.Key: Any] = [.font: font, .foregroundColor: NSColor.labelColor.withAlphaComponent(alpha)]
        let s = NSAttributedString(string: "d", attributes: attrs)
        let b = s.size()
        s.draw(at: NSPoint(x: (rect.width - b.width) / 2 - 1, y: (rect.height - b.height) / 2))
        if icon == "busy" {  // a small dot in the corner, same template ink as the "d"
            NSColor.labelColor.setFill()
            NSBezierPath(ovalIn: NSRect(x: rect.width - 7, y: 1, width: 5, height: 5)).fill()
        }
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
    let f = ISO8601DateFormatter()
    f.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
    var l = "\(f.string(from: Date())) pid \(getpid()) \(line)"
    if let b = item?.button, let w = b.window {
        l += " frame \(w.frame) visible \(w.isVisible) screen \(w.screen != nil) template \(b.image?.isTemplate ?? false) tip \(b.toolTip ?? "")"
    }
    if let h = FileHandle(forWritingAtPath: path) ?? { FileManager.default.createFile(atPath: path, contents: nil); return FileHandle(forWritingAtPath: path) }() {
        h.seekToEndOfFile(); h.write(Data((l + "\n").utf8)); h.closeFile()
    }
}

// MARK: notices (card macnotify; design: docs/research/mac-notifications-2026-12-05.md)
//
// `didle` writes one small JSON file per notice into <data>/notices/ ({"title","body","time"}). This helper polls the folder,
// deletes each file, and posts the notice with UNUserNotificationCenter, so macOS attributes it to d.idle (this binary lives in
// d.idle.app, so the bundle identifier and icon are the app's). The first post asks macOS for permission; a "no" is respected
// silently. A click runs `didle open`, which opens the dashboard once it answers. Files older than 10 minutes are dropped.

final class Notices: NSObject, UNUserNotificationCenterDelegate {
    let dir: String
    var asked = false
    var allowed = false

    init(dir: String) { self.dir = dir }

    func start() {
        guard Bundle.main.bundleIdentifier != nil else {  // run outside an app (a drill from a folder): nothing to post as
            trace("notices off: no bundle identifier")
            return
        }
        UNUserNotificationCenter.current().delegate = self
        Timer.scheduledTimer(withTimeInterval: 1, repeats: true) { [weak self] _ in self?.poll() }
    }

    func poll() {
        guard let names = try? FileManager.default.contentsOfDirectory(atPath: dir) else { return }
        for name in names.sorted() where name.hasSuffix(".json") {
            let path = dir + "/" + name
            let data = try? Data(contentsOf: URL(fileURLWithPath: path))
            try? FileManager.default.removeItem(atPath: path)
            guard let d = data, let j = try? JSONSerialization.jsonObject(with: d) as? [String: Any],
                  let title = j["title"] as? String, let body = j["body"] as? String else { continue }
            if let t = j["time"] as? Double, Date().timeIntervalSince1970 - t > 600 { continue }
            post(title: title, body: body)
        }
    }

    func post(title: String, body: String) {
        let center = UNUserNotificationCenter.current()
        center.getNotificationSettings { s in
            switch s.authorizationStatus {
            case .denied:  // the owner said no: respect it silently
                self.log("notifications: denied (System Settings, Notifications, d.idle, can allow it again); notice dropped")
            case .notDetermined:
                DispatchQueue.main.async {
                    // an accessory app must be active, or macOS may not show its prompt
                    NSApp.activate(ignoringOtherApps: true)
                    DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) {
                        center.requestAuthorization(options: [.alert]) { ok, err in
                            let code = (err as NSError?)?.code ?? 0
                            trace("permission asked: \(ok) \(err.map { String(describing: $0) } ?? "")")
                            if ok { self.log("notifications: allowed"); self.send(title, body); return }
                            // refused: did the owner say no, or did macOS refuse before any prompt?
                            center.getNotificationSettings { after in
                                if after.authorizationStatus == .denied {
                                    self.log("notifications: denied (code \(code)); System Settings, Notifications, d.idle can allow it again; notice dropped")
                                } else {
                                    self.log("notifications: not available (code \(code)); using osascript")
                                    self.fallback(title, body)
                                }
                            }
                        }
                    }
                }
            default:
                self.send(title, body)
            }
        }
    }

    // macOS refused before the owner could answer: show the notice the old way so alerts are not lost. The text is argv, never in the script.
    func fallback(_ title: String, _ body: String) {
        let p = Process()
        p.executableURL = URL(fileURLWithPath: "/usr/bin/osascript")
        p.arguments = ["-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)", "-e", "end run",
                       title.hasPrefix("-") ? " " + title : title, body.hasPrefix("-") ? " " + body : body]
        p.standardOutput = FileHandle.nullDevice
        p.standardError = FileHandle.nullDevice
        try? p.run()
    }

    // One line in <data>/logs/didle.log so the owner can read what happened.
    func log(_ line: String) {
        let logs = (dir as NSString).deletingLastPathComponent + "/logs"
        try? FileManager.default.createDirectory(atPath: logs, withIntermediateDirectories: true)
        let f = logs + "/didle.log"
        let l = "\(ISO8601DateFormatter().string(from: Date())) \(line)\n"
        if let h = FileHandle(forWritingAtPath: f) { h.seekToEndOfFile(); h.write(Data(l.utf8)); h.closeFile() }
        else { FileManager.default.createFile(atPath: f, contents: Data(l.utf8)) }
        trace(line)
    }

    func send(_ title: String, _ body: String) {
        let c = UNMutableNotificationContent()
        c.title = title
        c.body = body
        let r = UNNotificationRequest(identifier: UUID().uuidString, content: c, trigger: nil)
        UNUserNotificationCenter.current().add(r) { e in trace("notice posted: \(e == nil ? "ok" : String(describing: e!))") }
    }

    // Show it as a banner even though this helper counts as the frontmost app.
    func userNotificationCenter(_ c: UNUserNotificationCenter, willPresent n: UNNotification,
                                withCompletionHandler done: @escaping (UNNotificationPresentationOptions) -> Void) {
        done([.banner, .list])
    }

    func userNotificationCenter(_ c: UNUserNotificationCenter, didReceive r: UNNotificationResponse,
                                withCompletionHandler done: @escaping () -> Void) {
        if r.actionIdentifier == UNNotificationDefaultActionIdentifier {
            trace("notice clicked")
            DispatchQueue.global(qos: .userInitiated).async { let r = runDidle(["open"]); trace("didle open ended with \(r.status)"); done() }
        } else {
            done()
        }
    }
}

// MARK: the app

final class Delegate: NSObject, NSApplicationDelegate, NSMenuDelegate {
    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    let menu = NSMenu()
    var model = Model()
    var shown: [String] = []  // ids of the rows now in the menu
    var open = false
    var busy = false
    var misses = 0
    var timer: Timer?
    var pending: String?       // "start" or "stop" after a click, until the model says settled (at most 30 s)
    var pendingSince = Date()
    var note: String?          // a message of the helper itself (a stop that did not complete)
    var fast: Timer?           // 500 ms refresh while a transition settles
    var notices: Notices?

    func applicationDidFinishLaunching(_ n: Notification) {
        menu.autoenablesItems = false
        menu.delegate = self
        // A left click does what the model's `activate` says (the dashboard); a right click, or a left click when d.idle is not
        // running, shows the menu. The menu is attached only for the moment of showing it.
        if let b = item.button {
            b.image = glyph(icon: "idle")
            b.setAccessibilityLabel("d.idle")
            b.toolTip = "d.idle"
            b.target = self
            b.action = #selector(clicked(_:))
            b.sendAction(on: [.leftMouseUp, .rightMouseUp])
        }
        trace("started", item)
        refresh()
        timer = Timer.scheduledTimer(withTimeInterval: 3, repeats: true) { [weak self] _ in self?.refresh() }
        if ProcessInfo.processInfo.environment["DIDLE_MENUBAR_TRACE"] != nil {
            Timer.scheduledTimer(withTimeInterval: 0.5, repeats: true) { [weak self] _ in self?.pollClick() }
        }
        let base = dataDir.isEmpty ? URL(fileURLWithPath: didlePath).deletingLastPathComponent().appendingPathComponent("data").path : dataDir
        notices = Notices(dir: base + "/notices")
        notices?.start()
        signal(SIGTERM) { _ in exit(0) }
    }

    @objc func clicked(_ sender: Any?) {
        let e = NSApp.currentEvent
        let right = e?.type == .rightMouseUp || (e?.modifierFlags.contains(.control) ?? false)
        if !right, let act = model.activate {
            trace("activate")
            perform(act)
            return
        }
        refresh()
        item.menu = menu  // shown by the click that is in progress
        item.button?.performClick(nil)
        item.menu = nil
    }

    func menuWillOpen(_ menu: NSMenu) { open = true; refresh() }
    func menuDidClose(_ menu: NSMenu) { open = false }

    func refresh() {
        if busy { return }
        busy = true
        DispatchQueue.global(qos: .utility).async {
            let off = trayOptedOut()
            let p = self.pending
            let m = off ? nil : readModel(pending: p)
            DispatchQueue.main.async {
                self.busy = false
                if off { NSApp.terminate(nil); return }  // didle tray off, or DIDLE_NO_TRAY
                if p != nil, (m?.settled ?? false) || Date().timeIntervalSince(self.pendingSince) > 30 { self.endPending() }
                self.apply(m)
            }
        }
    }

    func apply(_ m: Model?) {
        guard let m = m else {
            misses += 1
            if misses >= 3 {
                var bad = Model(icon: "error", tip: "d.idle needs an update: reopen d.idle.app")
                bad.items = [Item(id: "status", label: "d.idle needs an update: reopen d.idle.app (or download it again)", separator: false, enabled: false, checked: false, action: nil),
                             Item(id: "quit", label: "Quit d.idle", separator: false, enabled: true, checked: false,
                                  action: Action(argv: ["stop"], openPath: nil, local: nil, then: "exit"))]
                show(bad)
            }
            return
        }
        misses = 0
        show(m)
    }

    func show(_ m0: Model) {
        var m = m0
        if note != nil, m.level == "stopped" || m.level == "crashed" { note = nil }  // the stop finished after all
        if let n = note, let i = m.items.firstIndex(where: { $0.id == "status" }) {
            m.items[i].label = n
            m.icon = "error"
            m.tip = "d.idle: " + n
        }
        model = m
        item.button?.image = glyph(icon: m.icon)
        item.button?.toolTip = m.tip
        trace("model icon=\(m.icon) level=\(m.level) status=\"\(m.items.first(where: { $0.id == "status" })?.label ?? "")\" rows=\(m.items.map { $0.separator ? "-" : $0.id + ($0.enabled ? "+" : "!") + ($0.checked ? "*" : "") }.joined(separator: ","))", item)
        let ids = m.items.map { $0.separator ? "-" : $0.id }
        if ids == shown && menu.items.count == ids.count {  // same rows: change them in place (also while the menu is open)
            for (row, it) in zip(menu.items, m.items) where !it.separator { fill(row, it) }
            return
        }
        if open { return }  // a different shape waits until the menu is closed
        menu.removeAllItems()
        for it in m.items {
            if it.separator { menu.addItem(.separator()); continue }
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
        row.isEnabled = it.enabled && it.action != nil
        row.state = it.checked ? .on : .off
    }

    // Drill hook, only with DIDLE_MENUBAR_TRACE set: a file FILE.click holding a row id acts as a click on that row, so a drill
    // without Accessibility permission runs the same code path as a mouse click (the file is read in no other case).
    func pollClick() {
        guard let path = ProcessInfo.processInfo.environment["DIDLE_MENUBAR_TRACE"], !path.isEmpty,
              let raw = try? String(contentsOfFile: path + ".click", encoding: .utf8) else { return }
        try? FileManager.default.removeItem(atPath: path + ".click")
        let id = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        if let row = menu.items.first(where: { ($0.representedObject as? String) == id }), row.isEnabled {
            chosen(row)
        } else {
            trace("click on a missing or disabled row ignored: \(id)")
        }
    }

    @objc func chosen(_ s: NSMenuItem) {
        guard let id = s.representedObject as? String, let it = model.items.first(where: { $0.id == id }), let act = it.action else { return }
        trace("chosen \(id)")
        perform(act)
    }

    // The model decides what a row does; this only carries it out.
    func perform(_ act: Action) {
        if act.local == "quit" { NSApp.terminate(nil); return }
        if let rel = act.openPath {
            let base = dataDir.isEmpty ? URL(fileURLWithPath: didlePath).deletingLastPathComponent().appendingPathComponent("data").path : dataDir
            NSWorkspace.shared.open(URL(fileURLWithPath: base).appendingPathComponent(rel))
            return
        }
        guard let argv = act.argv else { return }
        if act.then == "exit" { quitDidle(argv); return }
        let kind: String? = argv == ["--background"] ? "start" : (argv == ["stop"] ? "stop" : nil)
        if let k = kind { beginPending(k) }
        DispatchQueue.global(qos: .userInitiated).async {
            let r = runDidle(argv)
            // "--background" says 64 when there is no game folder and hero yet: show the first-run page, as a double-click does
            if argv == ["--background"] && r.status == 64 { startSetupPage() }
            DispatchQueue.main.async {
                if kind == "stop" || (kind == "start" && r.status != 0) { self.endPending() }
                self.refresh()
            }
        }
    }

    // Quit d.idle: the same save-then-stop path as Stop, a bounded wait, then this icon ends. If d.idle is still up after the
    // wait, the icon stays and says so; there is nothing to do in a terminal.
    func quitDidle(_ argv: [String]) {
        if !(model.level == "running" || model.level == "game" || model.level == "needs-attention" || model.level == "update-ready"
             || model.level == "unresponsive" || model.level == "starting" || model.level == "stopping") {
            NSApp.terminate(nil)  // nothing is running: leave at once
            return
        }
        note = nil
        beginPending("stop")
        DispatchQueue.global(qos: .userInitiated).async {
            let done = DispatchSemaphore(value: 0)
            DispatchQueue.global(qos: .userInitiated).async { _ = runDidle(argv); done.signal() }
            _ = done.wait(timeout: .now() + 15)
            let m = readModel()
            DispatchQueue.main.async {
                if let m = m, m.level == "stopped" || m.level == "crashed" {
                    trace("quit: d.idle stopped, helper exits")
                    NSApp.terminate(nil)
                    return
                }
                self.endPending()
                self.note = "Could not stop d.idle. Open the logs folder"
                self.refresh()
            }
        }
    }

    // Right after a click the model is read at once and then every 500 ms until the state settles (30 s at most).
    func beginPending(_ kind: String) {
        pending = kind
        pendingSince = Date()
        note = nil
        fast?.invalidate()
        fast = Timer.scheduledTimer(withTimeInterval: 0.5, repeats: true) { [weak self] _ in self?.refresh() }
        refresh()
    }

    func endPending() {
        pending = nil
        fast?.invalidate()
        fast = nil
    }
}

func startSetupPage() {
    let p = Process()
    p.executableURL = URL(fileURLWithPath: didlePath)
    p.arguments = (dataDir.isEmpty ? [] : ["--data", dataDir]) + ["--setup", "--open"]
    p.standardOutput = FileHandle.nullDevice
    p.standardError = FileHandle.nullDevice
    p.standardInput = FileHandle.nullDevice
    try? p.run()  // detached: it carries on as the bot once the page is answered
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)  // no Dock icon, no menu bar of its own
let delegate = Delegate()
app.delegate = delegate
app.run()
