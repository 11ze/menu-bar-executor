import AppKit
import Combine

/// 面板按键提示状态：只在按住 Command 时显示行尾的 ⌘1–⌘9。
/// 只观察 flagsChanged，不吞事件；窗口失焦或应用失活时立即复位。
@MainActor
final class CommandModifierHintState: ObservableObject {
    @Published private(set) var isCommandDown = false

    private var monitor: KeyDownMonitor?
    private var observers: [NSObjectProtocol] = []

    func start() {
        guard monitor == nil else { return }
        monitor = KeyDownMonitor(mask: .flagsChanged, checksMarkedText: false) { [weak self] event in
            self?.update(event.modifierFlags)
            return event
        }
        monitor?.start()

        let center = NotificationCenter.default
        observers.append(center.addObserver(forName: NSApplication.didResignActiveNotification, object: nil, queue: .main) { [weak self] _ in
            Task { @MainActor in self?.reset() }
        })
        observers.append(center.addObserver(forName: NSWindow.didResignKeyNotification, object: nil, queue: .main) { [weak self] _ in
            Task { @MainActor in self?.reset() }
        })
    }

    func update(_ flags: NSEvent.ModifierFlags) {
        isCommandDown = flags.contains(.command)
    }

    func reset() {
        isCommandDown = false
    }

    func stop() {
        monitor?.stop()
        monitor = nil
        Self.removeObservers(observers)
        observers = []
        isCommandDown = false
    }

    deinit {
        Self.removeObservers(observers)
    }

    private nonisolated static func removeObservers(_ observers: [NSObjectProtocol]) {
        let center = NotificationCenter.default
        for observer in observers {
            center.removeObserver(observer)
        }
    }
}
