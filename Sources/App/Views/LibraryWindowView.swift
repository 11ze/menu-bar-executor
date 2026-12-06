import SwiftUI

struct LibraryWindowView: View {
    @ObservedObject private var navigation = LibraryNavigationState.shared
    @ObservedObject private var draftState = LibraryDraftState.shared
    @ObservedObject private var settings = AppSettingsManager.shared

    var body: some View {
        GeometryReader { proxy in
            VStack(spacing: 0) {
                WindowHeader(title: "MenuBarExecutor", showsDivider: false)
                HStack(spacing: 0) {
                    LibrarySidebar()
                        .frame(width: 240)
                    content
                }
            }
            .frame(width: proxy.size.width, height: proxy.size.height)
            .font(.system(size: 13))
            .foregroundColor(InterfaceStyle.text)
            .background(InterfaceStyle.surface)
            .clipShape(RoundedRectangle(cornerRadius: 15))
        }
        .frame(minWidth: 960, minHeight: 600)
        .ignoresSafeArea()
        .alert("放弃未保存的更改？", isPresented: $draftState.showingDiscardAlert) {
            Button("取消", role: .cancel) { draftState.cancel() }
            Button("放弃更改", role: .destructive) { draftState.confirm() }
        } message: {
            Text("当前检查器有未保存的修改。")
        }
        .alert("操作失败", isPresented: Binding(
            get: { settings.lastError != nil },
            set: { if !$0 { settings.lastError = nil } }
        )) {
            Button("确定", role: .cancel) { settings.lastError = nil }
        } message: {
            Text(settings.lastError?.errorDescription ?? "未知错误")
        }
    }

    @ViewBuilder
    private var content: some View {
        switch navigation.route {
        case .commands:
            CommandsLibraryView()
        case .history:
            HistoryLibraryView()
        case .settings:
            SettingsLibraryView()
        }
    }
}
