import XCTest
@testable import MenuBarExecutor

final class CommandEditorSessionTests: XCTestCase {
    func testEmptySessionShowsNoInspector() {
        let session = CommandEditorSession.empty

        XCTAssertEqual(session.mode, .empty)
        XCTAssertFalse(session.showsInspector)
        XCTAssertNil(session.selectedID)
        XCTAssertFalse(session.isNew)
        XCTAssertFalse(session.isDirty)
    }

    func testNewSessionIsNotDirtyUntilEdited() {
        var session = CommandEditorSession.newCommand()

        XCTAssertTrue(session.showsInspector)
        XCTAssertTrue(session.isNew)
        XCTAssertNil(session.selectedID)
        XCTAssertFalse(session.isDirty)

        session.draft.name = "新命令"
        XCTAssertTrue(session.isDirty)
    }

    func testExistingSessionTracksDraftAgainstOriginal() {
        let command = Command(name: "原名", command: "echo 1")
        var session = CommandEditorSession.existing(command)

        XCTAssertEqual(session.selectedID, command.id)
        XCTAssertFalse(session.isNew)
        XCTAssertFalse(session.isDirty)

        session.draft.name = "新名"
        XCTAssertTrue(session.isDirty)
    }

    func testCanDeleteDependsOnExistingIdentityRatherThanNonEmptyName() {
        let importedWithEmptyName = Command(name: "", command: "echo imported")

        XCTAssertTrue(CommandEditorSession.existing(importedWithEmptyName).canDelete)
        XCTAssertFalse(CommandEditorSession.newCommand().canDelete)
        XCTAssertFalse(CommandEditorSession.empty.canDelete)
    }
}
