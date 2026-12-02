import XCTest
@testable import MenuBarExecutor

final class CommandLibraryModelTests: XCTestCase {
    private let commands = [
        Command(name: "当前 IP 地址", command: "ipconfig getifaddr en0", group: "状态速览"),
        Command(name: "查看 Git 分支", command: "git branch --show-current", group: "状态速览"),
        Command(name: "启动 Docker 服务", command: "open -a Docker", group: "开发工具"),
        Command(name: "清理 Xcode 缓存", command: "rm -rf ~/Library", group: "开发工具", hidden: true),
        Command(name: "重载配置", command: "killall MenuBarExecutor")
    ]

    func testAllSelectionIncludesHiddenAndKeepsGroupOrder() {
        let sections = CommandLibraryModel.sections(
            commands: commands,
            selection: .all,
            searchText: "",
            groupOrder: ["状态速览", "开发工具"]
        )
        XCTAssertEqual(sections.map(\.title), ["状态速览", "开发工具", "未分组"])
        XCTAssertEqual(sections.first?.commands.count, 2)
        XCTAssertEqual(sections[1].commands.map(\.name), ["启动 Docker 服务", "清理 Xcode 缓存"])
    }

    func testGroupSelectionFiltersOneGroup() {
        let sections = CommandLibraryModel.sections(
            commands: commands,
            selection: .group("开发工具"),
            searchText: "",
            groupOrder: nil
        )
        XCTAssertEqual(sections.count, 1)
        XCTAssertEqual(sections.first?.commands.map(\.name), ["启动 Docker 服务", "清理 Xcode 缓存"])
    }

    func testSearchCrossesGroupsAndMatchesPinyin() {
        let sections = CommandLibraryModel.sections(
            commands: commands,
            selection: .group("状态速览"),
            searchText: "qidong",
            groupOrder: nil
        )
        XCTAssertEqual(sections.flatMap(\.commands).map(\.name), ["启动 Docker 服务"])
    }

    func testTitleReflectsSearchAndSelection() {
        XCTAssertEqual(CommandLibraryModel.title(for: .all, isSearching: true), "搜索结果")
        XCTAssertEqual(CommandLibraryModel.title(for: .group("开发工具"), isSearching: false), "开发工具")
    }
}
