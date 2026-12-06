import ServiceManagement

@MainActor
final class LaunchAtLoginManager {
    static let shared = LaunchAtLoginManager()

    let isSupported = true

    var isEnabled: Bool {
        SMAppService.mainApp.status == .enabled
    }

    nonisolated static func needsSystemCall(for enabled: Bool, currentStatus: SMAppService.Status) -> Bool {
        enabled ? currentStatus != .enabled : (currentStatus != .notRegistered && currentStatus != .notFound)
    }

    func setEnabled(_ enabled: Bool) throws {
        guard Self.needsSystemCall(for: enabled, currentStatus: SMAppService.mainApp.status) else { return }
        if enabled {
            try SMAppService.mainApp.register()
        } else {
            try SMAppService.mainApp.unregister()
        }
    }

    private init() {}
}
