import XCTest
@testable import MenuBarExecutor

@MainActor
final class LibraryDraftStateTests: XCTestCase {
    func testRequestRunsImmediatelyWhenClean() {
        let state = LibraryDraftState()
        var ran = false
        state.request { ran = true }
        XCTAssertTrue(ran)
        XCTAssertFalse(state.showingDiscardAlert)
    }

    func testRequestDefersWhileDirtyAndConfirmRunsAction() {
        let state = LibraryDraftState()
        state.setDirty(true)
        var ran = false

        state.request { ran = true }
        XCTAssertFalse(ran)
        XCTAssertTrue(state.showingDiscardAlert)

        state.confirm()
        XCTAssertTrue(ran)
        XCTAssertFalse(state.isDirty)
        XCTAssertFalse(state.showingDiscardAlert)
    }

    func testCancelDropsPendingAction() {
        let state = LibraryDraftState()
        state.setDirty(true)
        var ran = false
        state.request { ran = true }

        state.cancel()
        XCTAssertFalse(ran)
        XCTAssertTrue(state.isDirty)
        XCTAssertFalse(state.showingDiscardAlert)
    }

    func testDiscardClearsDraftWithoutRunningAction() {
        let state = LibraryDraftState()
        state.setDirty(true)
        var ran = false
        state.request { ran = true }

        state.discard()
        XCTAssertFalse(ran)
        XCTAssertFalse(state.isDirty)
        XCTAssertFalse(state.showingDiscardAlert)
    }
}
