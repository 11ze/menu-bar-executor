import AppKit
import SwiftUI

@main
struct MenuBarExecutorApp: App {
    @NSApplicationDelegateAdaptor(AppDelegate.self) var appDelegate

    var body: some Scene {
        Settings {
            SettingsSceneRedirect()
        }
    }
}

/// 应用是 LSUIElement，标准 Settings 菜单不是入口；若系统仍打开 Settings 场景，
/// 立即转到命令库设置路由并关闭这个空窗口，避免出现第二个空白设置窗口。
private struct SettingsSceneRedirect: View {
    var body: some View {
        Color.clear
            .frame(width: 1, height: 1)
            .onAppear {
                let settingsWindow = NSApp.keyWindow
                LibraryWindowController.shared.show(route: .settings)
                DispatchQueue.main.async {
                    settingsWindow?.close()
                }
            }
    }
}
