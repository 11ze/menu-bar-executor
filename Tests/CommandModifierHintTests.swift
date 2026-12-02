import AppKit
import XCTest
@testable import MenuBarExecutor

@MainActor
final class CommandModifierHintTests: XCTestCase {
    func testCommandFlagShowsHintsAndReleaseHidesThem() {
        let state = CommandModifierHintState()
        XCTAssertFalse(state.isCommandDown)

        state.update([.command])
        XCTAssertTrue(state.isCommandDown)

        state.update([.shift])
        XCTAssertFalse(state.isCommandDown)
    }

    func testResetClearsHints() {
        let state = CommandModifierHintState()
        state.update([.command, .shift])
        XCTAssertTrue(state.isCommandDown)

        state.reset()
        XCTAssertFalse(state.isCommandDown)
    }
}
