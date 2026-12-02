import XCTest
@testable import MenuBarExecutor

final class CommandDraftTests: XCTestCase {
    func testNewDraftRequiresNameAndCommand() {
        var draft = CommandDraft()
        XCTAssertFalse(draft.canSave)

        draft.name = "   "
        draft.commandText = "echo hi"
        XCTAssertFalse(draft.canSave)

        draft.name = "测试"
        XCTAssertTrue(draft.canSave)
    }

    func testSavingPreservesCommandWhitespaceAndTrimsGroup() throws {
        var draft = CommandDraft()
        draft.name = " 保留空白 "
        draft.commandText = "\n  printf '%s' foo\\ "
        draft.group = "  开发工具  "

        let command = draft.makeCommand()
        XCTAssertEqual(command.name, "保留空白")
        XCTAssertEqual(command.command, "\n  printf '%s' foo\\ ")
        XCTAssertEqual(command.group, "开发工具")
    }

    func testBlankGroupBecomesNilAndHiddenSurvives() throws {
        let original = Command(name: "已隐藏", command: "true", group: "   ", hidden: true)
        let draft = CommandDraft(command: original)
        let command = draft.makeCommand()

        XCTAssertNil(command.group)
        XCTAssertTrue(command.hidden)
        XCTAssertEqual(command.id, original.id)
    }

    func testDirtyComparesExistingCommand() {
        let command = Command(name: "原名", command: "echo 1", autoExecute: false)
        var draft = CommandDraft(command: command)
        XCTAssertFalse(draft.isDirty(comparedTo: command))

        draft.name = "新名"
        XCTAssertTrue(draft.isDirty(comparedTo: command))
    }

    func testNewDraftWithAllDefaultsIsNotDirty() {
        let draft = CommandDraft()
        XCTAssertFalse(draft.isDirty(comparedTo: nil))
    }
}
