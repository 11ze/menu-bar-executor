import SwiftUI

/// 命令库内统一的配置写入错误提示，避免主列表和侧栏各写一份 alert。
struct SettingsErrorAlert: ViewModifier {
    @ObservedObject private var settings = AppSettingsManager.shared

    func body(content: Content) -> some View {
        content.alert("操作失败", isPresented: Binding(
            get: { settings.lastError != nil },
            set: { if !$0 { settings.lastError = nil } }
        )) {
            Button("确定", role: .cancel) { settings.lastError = nil }
        } message: {
            Text(settings.lastError?.errorDescription ?? "未知错误")
        }
    }
}

extension View {
    func settingsErrorAlert() -> some View {
        modifier(SettingsErrorAlert())
    }
}
