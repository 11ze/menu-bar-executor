import AppKit

/// 键盘事件监听生命周期：start/stop 幂等，deinit 自动移除
@MainActor
final class KeyDownMonitor {
    private var monitor: Any?
    private let eventMask: NSEvent.EventTypeMask
    private let checksMarkedText: Bool
    private let handler: (NSEvent) -> NSEvent?

    init(
        mask: NSEvent.EventTypeMask = .keyDown,
        checksMarkedText: Bool = true,
        handler: @escaping (NSEvent) -> NSEvent?
    ) {
        self.eventMask = mask
        self.checksMarkedText = checksMarkedText
        self.handler = handler
    }

    var isActive: Bool { monitor != nil }

    func start() {
        guard monitor == nil else { return }
        monitor = NSEvent.addLocalMonitorForEvents(matching: eventMask) { [weak self] event in
            guard let self else { return event }
            return self.handle(event)
        }
    }

    func handle(_ event: NSEvent) -> NSEvent? {
        if checksMarkedText {
            guard !Self.hasMarkedText(in: (event.window ?? NSApp.keyWindow)?.firstResponder) else { return event }
        }
        return handler(event)
    }

    static func hasMarkedText(in responder: NSResponder?) -> Bool {
        (responder as? NSTextInputClient)?.hasMarkedText() ?? false
    }

    func stop() {
        if let monitor {
            NSEvent.removeMonitor(monitor)
            self.monitor = nil
        }
    }

    deinit {
        if let monitor {
            NSEvent.removeMonitor(monitor)
        }
    }
}
