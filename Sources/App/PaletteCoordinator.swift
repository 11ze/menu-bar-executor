import Combine
import Foundation

// MARK: - 面板配置常量
enum PaletteConfig {
    /// 焦点设置延迟（确保窗口完全显示）
    static let focusDelay: TimeInterval = 0.05
    /// 默认尺寸
    static let defaultWidth: CGFloat = 640
    static let defaultHeight: CGFloat = 434
    /// 尺寸范围
    static let minWidth: CGFloat = 360
    static let minHeight: CGFloat = 250
    static let maxWidth: CGFloat = 800
    static let maxHeight: CGFloat = 1000
    /// 快捷键最大数量（⌘+1 到 ⌘+9）
    static let maxQuickSelectCount = 9
    /// 面板淡入时长
    static let fadeDuration: TimeInterval = 0.1
}

// MARK: - 自动执行状态
enum AutoExecuteState: Equatable {
    case loading
    case success(String)
    case failure(String)
}

// MARK: - PaletteCoordinator
// 协调器：连接 NSView 键盘事件和 SwiftUI 状态；列表派生在 PaletteListModel，此处只留执行副作用
@MainActor
final class PaletteCoordinator: ObservableObject {
    static let shared = PaletteCoordinator(settingsManager: .shared)

    @Published var searchText: String = "" {
        didSet {
            guard !isResetting else { return }
            rebuild(with: settingsManager.settings, resetSelection: searchText != oldValue)
        }
    }
    @Published private(set) var listModel: PaletteListModel
    @Published var autoExecuteResults: [UUID: AutoExecuteState] = [:]
    /// 键盘导航请求滚动的目标索引；hover 只改选中不发请求，避免滚动与 hover 互相触发
    @Published var scrollRequest: Int?

    private var cancellables = Set<AnyCancellable>()
    private let settingsManager: AppSettingsManager
    private let runAutoCommand: @MainActor (Command, @escaping @MainActor (ExecutionResult) -> Void) -> () -> Void
    private var autoExecuteGeneration = 0
    private var activeAutoCancellations: [UUID: () -> Void] = [:]
    private var visibleCommandIDs: Set<UUID> = []
    private var isResetting = false

    init(
        settingsManager: AppSettingsManager,
        runAutoCommand: @escaping @MainActor (Command, @escaping @MainActor (ExecutionResult) -> Void) -> () -> Void = { command, completion in
            let handle = CommandExecutor.shared.execute(command: command, mode: .auto, completion: completion)
            return { handle.cancel() }
        }
    ) {
        self.settingsManager = settingsManager
        self.runAutoCommand = runAutoCommand
        listModel = PaletteListModel.derive(
            commands: settingsManager.settings.commands,
            searchText: "",
            groupOrder: settingsManager.settings.groupOrder,
            hiddenGroups: settingsManager.settings.hiddenGroups,
            hideUngrouped: settingsManager.settings.hideUngrouped,
            previousIndex: 0
        )
        visibleCommandIDs = Set(CommandsManager.visibleCommands(
            from: settingsManager.settings.commands,
            visibility: GroupVisibility(
                hiddenGroups: settingsManager.settings.hiddenGroups,
                hideUngrouped: settingsManager.settings.hideUngrouped
            )
        ).map(\.id))

        // commands、groupOrder 与显隐配置必须取自同一次发布，避免 willSet 期间回读旧属性。
        settingsManager.$settings
            .removeDuplicates {
                $0.commands == $1.commands
                    && $0.groupOrder == $1.groupOrder
                    && $0.hiddenGroups == $1.hiddenGroups
                    && $0.hideUngrouped == $1.hideUngrouped
            }
            .sink { [weak self] settings in self?.rebuild(with: settings) }
            .store(in: &cancellables)
    }

    /// 触发收敛点：搜索变化 / 命令列表变化 / 面板呼出刷新都走这里；
    /// 配置发布时直接使用传入快照，不回读 settingsManager.settings
    private func rebuild(with settings: AppSettings, resetSelection: Bool = false) {
        let next = PaletteListModel.derive(
            commands: settings.commands,
            searchText: searchText,
            groupOrder: settings.groupOrder,
            hiddenGroups: settings.hiddenGroups,
            hideUngrouped: settings.hideUngrouped,
            previousIndex: resetSelection ? 0 : listModel.selectedIndex
        )
        let visibleIDs = Set(CommandsManager.visibleCommands(
            from: settings.commands,
            visibility: GroupVisibility(hiddenGroups: settings.hiddenGroups, hideUngrouped: settings.hideUngrouped)
        ).map(\.id))
        visibleCommandIDs = visibleIDs
        cancelHiddenAutoCommands(visibleIDs: visibleIDs)

        guard next != listModel else { return }
        let selectedIndexChanged = next.selectedIndex != listModel.selectedIndex
        listModel = next
        // derive 类的选中变化（搜索收缩 / 外部重载）请求滚回可视区；hover 不走 rebuild，保持静默
        if selectedIndexChanged {
            scrollRequest = next.selectedIndex
        }
    }

    private func cancelHiddenAutoCommands(visibleIDs: Set<UUID>) {
        let hiddenRunningIDs = activeAutoCancellations.keys.filter { !visibleIDs.contains($0) }
        for id in hiddenRunningIDs {
            if let cancel = activeAutoCancellations.removeValue(forKey: id) {
                cancel()
            }
        }
        for id in autoExecuteResults.keys where !visibleIDs.contains(id) {
            autoExecuteResults.removeValue(forKey: id)
        }
    }

    func refreshCommands() {
        rebuild(with: settingsManager.settings)
    }

    /// 鼠标 hover 选中：只移动选中，不请求滚动
    func selectOnHover(_ index: Int) {
        guard index != listModel.selectedIndex,
              listModel.items.indices.contains(index),
              listModel.items[index].isCommand else { return }
        listModel = listModel.updatingSelectedIndex(index)
    }

    func moveUp() {
        if let next = listModel.movedUp() {
            listModel = next
            scrollRequest = next.selectedIndex
        }
    }

    func moveDown() {
        if let next = listModel.movedDown() {
            listModel = next
            scrollRequest = next.selectedIndex
        }
    }

    func execute(_ command: Command) {
        CommandPaletteWindowController.shared.hide()
        // hide() 同步返回无需等待；execute 内部 fork 后即返回，不阻塞主线程
        CommandExecutor.shared.execute(command: command, mode: .userInitiated)
    }

    func executeSelected() {
        guard listModel.selectedIndex < listModel.items.count,
              let cmd = listModel.items[listModel.selectedIndex].command else { return }
        execute(cmd)
    }

    func cancelAutoCommands() {
        autoExecuteGeneration += 1
        let cancellations = Array(activeAutoCancellations.values)
        activeAutoCancellations.removeAll()
        for cancel in cancellations {
            cancel()
        }
    }

    func reset() {
        // 取消尚未完成的旧轮次进程，并使任何竞态回调失效；合并为单次 rebuild，避免发布中间态。
        cancelAutoCommands()
        isResetting = true
        searchText = ""
        isResetting = false
        rebuild(with: settingsManager.settings, resetSelection: true)
        autoExecuteResults.removeAll()
        scrollRequest = nil
    }

    func executeAutoCommands() {
        cancelAutoCommands()
        let generation = autoExecuteGeneration
        let autoCommands = listModel.items.compactMap { item -> Command? in
            guard case .command(let cmd, _) = item, cmd.autoExecute else { return nil }
            return cmd
        }
        guard !autoCommands.isEmpty else { return }

        for command in autoCommands {
            autoExecuteResults[command.id] = .loading
            var completedSynchronously = false
            var registered = false

            let cancel = runAutoCommand(command) { [weak self] result in
                guard let self, generation == self.autoExecuteGeneration else { return }
                if registered {
                    // 已被 cancelHiddenAutoCommands 取消的旧任务即使稍后恢复可见也不得写回过期结果
                    guard self.activeAutoCancellations.removeValue(forKey: command.id) != nil else { return }
                } else {
                    completedSynchronously = true
                }
                guard self.visibleCommandIDs.contains(command.id) else { return }
                switch result {
                case .success(let output):
                    let trimmed = output?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
                    self.autoExecuteResults[command.id] = .success(trimmed)
                case .exitedAbnormally(_, let output):
                    let trimmed = output?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
                    self.autoExecuteResults[command.id] = .failure(trimmed.isEmpty ? "执行失败" : trimmed)
                case .failed(let error):
                    self.autoExecuteResults[command.id] = .failure(error.localizedDescription)
                }
            }
            if !completedSynchronously && generation == self.autoExecuteGeneration {
                registered = true
                activeAutoCancellations[command.id] = cancel
            }
        }
    }

    func clearSearch() {
        searchText = ""
    }
}
