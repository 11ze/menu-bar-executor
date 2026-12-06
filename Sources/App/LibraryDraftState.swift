import Combine

/// 命令库检查器的未保存草稿守卫。
/// 侧栏切路由/分组、外部导航（面板 ⌘E、历史跳转、新建）和关闭窗口都先经过这里。
@MainActor
final class LibraryDraftState: ObservableObject {
    static let shared = LibraryDraftState()

    @Published private(set) var isDirty = false
    @Published var showingDiscardAlert = false
    /// 窗口关闭放弃草稿时递增，通知检查器同步重置会话，消除重开窗口后的脏态残留
    @Published private(set) var discardGeneration = 0

    private var pendingAction: (() -> Void)?

    func setDirty(_ dirty: Bool) {
        guard isDirty != dirty else { return }
        isDirty = dirty
    }

    func request(_ action: @escaping () -> Void) {
        if isDirty {
            guard !showingDiscardAlert else { return }
            pendingAction = action
            showingDiscardAlert = true
        } else {
            action()
        }
    }

    func confirm() {
        let action = pendingAction
        pendingAction = nil
        showingDiscardAlert = false
        isDirty = false
        action?()
    }

    func cancel() {
        pendingAction = nil
        showingDiscardAlert = false
    }

    func discard() {
        pendingAction = nil
        showingDiscardAlert = false
        isDirty = false
        discardGeneration += 1
    }
}
