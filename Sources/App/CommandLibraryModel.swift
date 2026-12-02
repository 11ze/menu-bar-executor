import Foundation

struct CommandLibrarySection: Identifiable {
    let group: String?
    let commands: [Command]

    var id: String { group.map { "named-\($0)" } ?? "ungrouped" }
    var title: String { group ?? "未分组" }
}

/// 命令库列表的纯派生值：选择范围 + 搜索 + 分组顺序。
enum CommandLibraryModel {
    static func sections(
        commands: [Command],
        selection: LibraryCommandSelection,
        searchText: String,
        groupOrder: [String]?
    ) -> [CommandLibrarySection] {
        let query = searchText.trimmingCharacters(in: .whitespacesAndNewlines)
        let pool: [Command]
        if !query.isEmpty {
            pool = CommandsManager.filteredCommands(from: commands, by: query)
        } else {
            switch selection {
            case .all:
                pool = commands
            case .group(let name):
                pool = commands.filter { CommandsManager.normalizedGroup($0.group) == name }
            case .ungrouped:
                pool = commands.filter { CommandsManager.normalizedGroup($0.group) == nil }
            }
        }

        let grouped = Dictionary(grouping: pool, by: { CommandsManager.normalizedGroup($0.group) })
        let order = CommandsManager.sortedGroupNames(from: pool, groupOrder: groupOrder)
        return order.compactMap { group in
            guard let items = grouped[group], !items.isEmpty else { return nil }
            return CommandLibrarySection(group: group, commands: items)
        }
    }

    static func title(for selection: LibraryCommandSelection, isSearching: Bool) -> String {
        if isSearching { return "搜索结果" }
        switch selection {
        case .all: return "全部命令"
        case .group(let name): return name
        case .ungrouped: return "未分组"
        }
    }
}
