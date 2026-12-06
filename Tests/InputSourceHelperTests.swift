import XCTest
@testable import MenuBarExecutor

final class InputSourceHelperTests: XCTestCase {
    func testFilterAndSort_ExcludesDisplayNamesContainingAmpersandOrDotOnly() {
        let raw: [(id: String, name: String)] = [
            (id: "com.apple.keylayout.ABC", name: "ABC"),
            (id: "com.apple.inputmethod.SCIM.ITABC", name: "简体拼音"),
            (id: "com.example.emoji", name: "Emoji & Symbols"),
            (id: "com.example.dotname", name: "U.S. Extended"),
            (id: "org.custom.input.v2", name: "日文罗马字")
        ]

        let filtered = InputSourceHelper.filterAndSort(raw)

        XCTAssertEqual(filtered.map(\.id), [
            "com.apple.keylayout.ABC",
            "org.custom.input.v2",
            "com.apple.inputmethod.SCIM.ITABC"
        ])
        XCTAssertEqual(filtered.map(\.name), ["ABC", "日文罗马字", "简体拼音"])
    }
}
