import Foundation

/// 命令检查器的编辑草稿。保存语义与原编辑表单一致：
/// 名称裁剪首尾空白，命令原文原样保留，空分组归一为 nil。
struct CommandDraft: Equatable {
    var name: String
    var commandText: String
    var group: String
    var workingDirectory: String
    var autoExecute: Bool
    var directExecution: Bool
    var notification: Bool
    var hidden: Bool
    let commandID: UUID
    let isNew: Bool

    init() {
        name = ""
        commandText = ""
        group = ""
        workingDirectory = ""
        autoExecute = false
        directExecution = false
        notification = true
        hidden = false
        commandID = UUID()
        isNew = true
    }

    init(command: Command) {
        name = command.name
        commandText = command.command
        group = command.group ?? ""
        workingDirectory = command.workingDirectory ?? ""
        autoExecute = command.autoExecute
        directExecution = command.directExecution
        notification = command.notification
        hidden = command.hidden
        commandID = command.id
        isNew = false
    }

    var canSave: Bool {
        !name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
            && !commandText.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    func makeCommand(notification: Bool? = nil, autoExecute: Bool? = nil) -> Command {
        Command(
            id: commandID,
            name: name.trimmingCharacters(in: .whitespacesAndNewlines),
            command: commandText,
            workingDirectory: workingDirectory.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
                ? nil : workingDirectory,
            notification: notification ?? self.notification,
            autoExecute: autoExecute ?? self.autoExecute,
            group: CommandsManager.normalizedGroup(group),
            directExecution: directExecution,
            hidden: hidden
        )
    }

    func isDirty(comparedTo original: Command?) -> Bool {
        guard let original else {
            return !name.isEmpty || !commandText.isEmpty || !group.isEmpty || !workingDirectory.isEmpty
                || autoExecute || directExecution || !notification || hidden
        }
        return makeCommand() != original
    }
}
