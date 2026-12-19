import Foundation
import WebKit
import Mardo // the Go core, from gomobile (Mobile* names)

/// Owns the Go engine and the pieces that connect it to the web view.
final class Core {
    static let scheme = "mardo"

    /// The core of the running app, and a link that came before it was up (a mardo://open?url=… that started the app).
    static var current: Core?
    static var pendingLink: String?

    /// A link the system handed the app: it opens the page it names, or waits for the core to start.
    static func open(_ url: URL) {
        if let core = current { _ = core.engine.open(url.absoluteString) } else { pendingLink = url.absoluteString }
    }

    private(set) var engine: MobileEngine!
    let host = DeviceHost()
    let bridge = Bridge()
    let assets = AssetHandler()
    let log = Log()

    init() {
        Scoped.shared.restore() // folders and files picked earlier, before the page restores its tabs
        let dir = (try? FileManager.default.url(for: .applicationSupportDirectory, in: .userDomainMask, appropriateFor: nil, create: true)
            .appendingPathComponent("mardo", isDirectory: true)) ?? URL(fileURLWithPath: NSTemporaryDirectory())
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        engine = MobileNew(dir.path, Keychain(), host)
        bridge.engine = engine
        assets.engine = engine
        Core.current = self
        if let link = Core.pendingLink { _ = engine.open(link); Core.pendingLink = nil }
    }

    func attach(_ web: WKWebView) {
        host.web = web
    }
}
