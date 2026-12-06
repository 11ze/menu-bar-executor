import Foundation

/// 命令库检查器的编辑会话。选中态、原命令与草稿集中在一处，
/// `isNew` / `isDirty` 由会话派生，避免多处赋值后漂移。
struct CommandEditorSession: Equatable {
    enum Mode: Equatable {
        case empty
        case new
        case existing(UUID)
    }

    var mode: Mode
    var draft: CommandDraft
    var original: Command?

    static let empty = CommandEditorSession(mode: .empty, draft: CommandDraft(), original: nil)

    static func newCommand() -> CommandEditorSession {
        CommandEditorSession(mode: .new, draft: CommandDraft(), original: nil)
    }

    static func existing(_ command: Command) -> CommandEditorSession {
        CommandEditorSession(mode: .existing(command.id), draft: CommandDraft(command: command), original: command)
    }

    var selectedID: UUID? {
        guard case .existing(let id) = mode else { return nil }
        return id
    }

    var isNew: Bool { mode == .new }

    var showsInspector: Bool { mode != .empty }

    var isDirty: Bool { draft.isDirty(comparedTo: original) }

    var canDelete: Bool { original != nil }
}
