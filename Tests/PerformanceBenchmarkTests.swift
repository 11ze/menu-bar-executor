import Foundation
import XCTest
@testable import MenuBarExecutor

/// 性能基准测试：用于量化对比优化前后热路径耗时（输出精确毫秒数）
final class PerformanceBenchmarkTests: XCTestCase {

    private static func makeRealisticCommands(count: Int = 200) -> [Command] {
        let templates: [(String, String)] = [
            ("启动本地 Docker 服务", "运维"),
            ("清理 Xcode 派生数据", "开发"),
            ("Git 强制拉取主分支", "Git"),
            ("检查 8080 端口占用", "网络"),
            ("重启 Nginx 反向代理", "运维"),
            ("构建 Release 通用包", "构建"),
            ("查看本机公网 IP 地址", "网络"),
            ("刷新 DNS 本地缓存", "网络"),
            ("打开项目配置文件", "开发"),
            ("运行 Swift 单元测试", "测试"),
            ("部署预发环境镜像", "部署"),
            ("压缩当前目录日志", "工具"),
            ("同步 iCloud 偏好配置", "工具"),
            ("切换 Homebrew 国内镜像", "开发"),
            ("统计代码行数分布", "工具"),
            ("清理所有未用容器", "Docker"),
            ("查看磁盘剩余空间", "系统"),
            ("杀死僵尸 Node 进程", "运维"),
            ("生成应用图标资源", "构建"),
            ("格式化 JSON 剪贴板", "工具"),
        ]
        return (0..<count).map { idx in
            let (name, group) = templates[idx % templates.count]
            return Command(
                name: "\(name) #\(idx)",
                command: "echo \(idx)",
                group: "\(group)\(idx / templates.count)"
            )
        }
    }

    private static let queries = [
        "qd", "qidong", "docker", "git", "ql", "xcode",
        "ip", "dns", "swift", "bs", "nginx", "json",
        "zzz", "xyz123", "qwerty", "不存在", "启动", "网络", "fw", "dk"
    ]

    func testBenchmark_SearchAndHighlightHotPath() {
        let commands = Self.makeRealisticCommands(count: 200)
        // Warmup pinyin cache once so we measure steady-state interactive typing
        for cmd in commands {
            _ = CommandSearchMatcher.matches(cmd.name, query: "qd")
        }

        let passes = 25
        let start = CFAbsoluteTimeGetCurrent()
        var totalHits = 0
        for _ in 0..<passes {
            for query in Self.queries {
                let matched = CommandsManager.filteredCommands(from: commands, by: query)
                totalHits += matched.count
                for cmd in matched.prefix(12) {
                    _ = CommandSearchMatcher.matchRanges(in: cmd.name, query: query)
                }
            }
        }
        let elapsedMs = (CFAbsoluteTimeGetCurrent() - start) * 1000.0
        print(String(format: "[BENCH] Search+Highlight (%d passes x %d queries x %d cmds, hits=%d): %.2f ms",
                     passes, Self.queries.count, commands.count, totalHits, elapsedMs))
        XCTAssertGreaterThan(totalHits, 0)
    }

    func testBenchmark_PaletteDeriveHotPath() {
        let commands = Self.makeRealisticCommands(count: 200)
        let groupOrder = CommandsManager.managedGroupNames(from: commands, groupOrder: nil)
        let hidden = Array(groupOrder.prefix(3))

        for cmd in commands {
            _ = CommandSearchMatcher.matches(cmd.name, query: "qd")
        }

        let passes = 25
        let start = CFAbsoluteTimeGetCurrent()
        var itemCount = 0
        for _ in 0..<passes {
            for query in Self.queries {
                let model = PaletteListModel.derive(
                    commands: commands,
                    searchText: query,
                    groupOrder: groupOrder,
                    hiddenGroups: hidden,
                    hideUngrouped: false,
                    previousIndex: 0
                )
                itemCount += model.items.count
            }
        }
        let elapsedMs = (CFAbsoluteTimeGetCurrent() - start) * 1000.0
        print(String(format: "[BENCH] PaletteListModel.derive (%d passes x %d queries x %d cmds, items=%d): %.2f ms",
                     passes, Self.queries.count, commands.count, itemCount, elapsedMs))
        XCTAssertGreaterThan(itemCount, 0)
    }

    @MainActor
    func testBenchmark_DirectExecutionLatency() {
        let command = Command(name: "echo", command: "/bin/echo ok", notification: false, directExecution: true)
        let runs = 10
        let start = CFAbsoluteTimeGetCurrent()
        for _ in 0..<runs {
            let exp = expectation(description: "direct exec")
            CommandExecutor.shared.execute(command: command, mode: .auto) { result in
                if case .success(let output) = result {
                    XCTAssertEqual(output?.trimmingCharacters(in: .whitespacesAndNewlines), "ok")
                } else {
                    XCTFail("Expected success, got \(result)")
                }
                exp.fulfill()
            }
            wait(for: [exp], timeout: 10)
        }
        let elapsedMs = (CFAbsoluteTimeGetCurrent() - start) * 1000.0
        print(String(format: "[BENCH] CommandExecutor directExecution (%d runs): %.2f ms (%.2f ms/run)",
                     runs, elapsedMs, elapsedMs / Double(runs)))
    }
}
