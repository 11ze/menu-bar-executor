import AppKit
import SwiftUI

@MainActor
final class LibraryWindowController: NSWindowController {
    static let shared = LibraryWindowController()

    private lazy var keyMonitor = KeyDownMonitor { [weak self] event in
        guard let self, let window = self.window, window.isKeyWindow else { return event }
        if event.modifierFlags.contains(.command),
           event.charactersIgnoringModifiers == KeyCode.settingsShortcut {
            self.show(route: .settings)
            return nil
        }
        return event
    }

    private init() {
        let contentView = LibraryWindowView()
        let window = NSWindow(
            contentRect: NSRect(x: 0, y: 0, width: 1080, height: 720),
            styleMask: [.titled, .closable, .resizable, .miniaturizable, .fullSizeContentView],
            backing: .buffered,
            defer: false
        )
        window.contentMinSize = NSSize(width: 960, height: 600)
        window.title = "MenuBarExecutor"
        window.setFrameAutosaveName("MenuBarExecutorLibrary")
        InterfaceStyle.applyWindowChrome(to: window)
        window.contentView = NSHostingView(rootView: contentView)
        window.isReleasedWhenClosed = false
        window.center()
        super.init(window: window)
        window.delegate = self
        NotificationCenter.default.addObserver(self, selector: #selector(windowWillClose),
                                               name: NSWindow.willCloseNotification, object: window)
    }

    required init?(coder: NSCoder) {
        fatalError("init(coder:) has not been implemented")
    }

    func show(
        route: LibraryRoute = .commands,
        commandID: UUID? = nil,
        newCommand: Bool = false,
        historyRecordID: UUID? = nil
    ) {
        let navigation = LibraryNavigationState.shared
        let apply = {
            navigation.route = route
            if let commandID {
                navigation.requestedCommandID = commandID
            }
            if newCommand {
                navigation.newCommandRequested = true
            }
            if let historyRecordID {
                navigation.requestedHistoryRecordID = historyRecordID
            }
        }
        LibraryDraftState.shared.request(apply)
        window?.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
        keyMonitor.start()
    }

    @objc private func windowWillClose() {
        keyMonitor.stop()
    }

    deinit {
        NotificationCenter.default.removeObserver(self)
    }
}

extension LibraryWindowController: NSWindowDelegate {
    func windowShouldClose(_ sender: NSWindow) -> Bool {
        guard LibraryDraftState.shared.isDirty else { return true }
        let alert = NSAlert()
        alert.messageText = "放弃未保存的更改？"
        alert.informativeText = "当前检查器有未保存的修改。"
        alert.icon = NSImage(size: NSSize(width: 1, height: 1))
        alert.addButton(withTitle: "放弃更改")
        alert.addButton(withTitle: "取消")
        alert.buttons.first?.hasDestructiveAction = true
        if alert.runModal() == .alertFirstButtonReturn {
            LibraryDraftState.shared.discard()
            return true
        }
        return false
    }
}
