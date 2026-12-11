import Cocoa
import FlutterMacOS

class MainFlutterWindow: NSWindow {
  override func awakeFromNib() {
    let flutterViewController = FlutterViewController()
    self.contentViewController = flutterViewController
    self.title = "d.idle"
    self.isRestorable = false

    RegisterGeneratedPlugins(registry: flutterViewController)

    super.awakeFromNib()
    // The nib and the saved frame set the size late: ask for 1280x800 of content once the run loop is up.
    DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) {
      let f = self.frameRect(forContentRect: NSRect(x: 0, y: 0, width: 1280, height: 800))
      NSLog("d2 window before: \(self.frame) screen \(String(describing: self.screen?.visibleFrame)) minSize \(self.minSize) maxSize \(self.maxSize)")
      self.setFrame(NSRect(x: 320, y: 120, width: f.width, height: f.height), display: true, animate: false)
      NSLog("d2 window after: \(self.frame)")
    }
    // test aid: D2_AUTOCLOSE=<seconds> runs the same path as the red close button (performClose); the app must then quit
    if let s = ProcessInfo.processInfo.environment["D2_AUTOCLOSE"], let secs = Double(s) {
      DispatchQueue.main.asyncAfter(deadline: .now() + secs) { self.performClose(nil) }
    }
  }
}
