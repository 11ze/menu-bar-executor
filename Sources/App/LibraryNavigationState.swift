import Foundation

enum LibraryRoute: Equatable {
    case commands
    case history
    case settings
}

enum LibraryCommandSelection: Equatable {
    case all
    case group(String)
    case ungrouped
}

/// 命令库窗口内的导航状态；窗口控制器和侧栏、路由视图共用这一份。
@MainActor
final class LibraryNavigationState: ObservableObject {
    static let shared = LibraryNavigationState()

    @Published var route: LibraryRoute = .commands
    @Published var commandSelection: LibraryCommandSelection = .all
    @Published var requestedCommandID: UUID?
    @Published var requestedHistoryRecordID: UUID?
    @Published var newCommandRequested = false

}
