import Foundation
import XCTest
@testable import MenuBarExecutor

// MARK: - Zero-dependency deterministic Property-Based Testing engine

private struct SplitMix64 {
    private var state: UInt64

    init(seed: UInt64) {
        self.state = seed
    }

    mutating func next() -> UInt64 {
        state &+= 0x9E3779B97F4A7C15
        var z = state
        z = (z ^ (z >> 30)) &* 0xBF58476D1CE4E5B9
        z = (z ^ (z >> 27)) &* 0x94D049BB133111EB
        return z ^ (z >> 31)
    }

    mutating func int(in range: ClosedRange<Int>) -> Int {
        let span = UInt64(range.upperBound - range.lowerBound) + 1
        return range.lowerBound + Int(next() % span)
    }

    mutating func bool(probabilityTrue: Int = 50) -> Bool {
        int(in: 0...99) < probabilityTrue
    }

    mutating func element<T>(from array: [T]) -> T {
        array[int(in: 0...(array.count - 1))]
    }

    mutating func string(
        lengthRange: ClosedRange<Int> = 0...16,
        alphabet: [Character]
    ) -> String {
        let len = int(in: lengthRange)
        guard len > 0 else { return "" }
        return String((0..<len).map { _ in element(from: alphabet) })
    }

    mutating func asciiName() -> String {
        let chars = Array("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 -_/.")
        return string(lengthRange: 1...18, alphabet: chars)
    }

    mutating func mixedName() -> String {
        let chars = Array("启动构建部署清理重启网络服务开发工具测试日志检查GitDockerBrew0123456789 -_/")
        return string(lengthRange: 1...14, alphabet: chars)
    }

    mutating func shellCommandWithSlashesAndWhitespace() -> String {
        let prefixes = ["", " ", "  ", "\n", "\t "]
        let bodies = [
            "echo /usr/local/bin/test",
            "ls -la /tmp/a/b/c",
            "printf '%s' 'a/b' ",
            "cat /etc/hosts | grep localhost",
            "git status && echo ok",
        ]
        let suffixes = ["", " ", "  ", "\n"]
        return element(from: prefixes) + element(from: bodies) + element(from: suffixes)
    }

    mutating func groupPool(count: Int = 5) -> [String] {
        let base = ["开发", "运维", "Git", "Docker", "网络", "构建", "工具"]
        return Array(base.prefix(max(1, min(count, base.count))))
    }

    mutating func command(
        groupPool: [String],
        idPool: [UUID]? = nil
    ) -> Command {
        let id = (idPool != nil && !idPool!.isEmpty && bool(probabilityTrue: 40))
            ? element(from: idPool!)
            : UUID()
        let rawGroup: String?
        switch int(in: 0...4) {
        case 0: rawGroup = nil
        case 1: rawGroup = ""
        case 2: rawGroup = "   "
        case 3: rawGroup = "  \(element(from: groupPool))  "
        default: rawGroup = element(from: groupPool)
        }
        return Command(
            id: id,
            name: mixedName(),
            command: shellCommandWithSlashesAndWhitespace(),
            workingDirectory: bool(probabilityTrue: 35) ? "/tmp/work/\(int(in: 0...9))" : nil,
            notification: bool(),
            autoExecute: bool(probabilityTrue: 30),
            group: rawGroup,
            directExecution: bool(),
            hidden: bool(probabilityTrue: 25)
        )
    }

    mutating func commands(countRange: ClosedRange<Int> = 0...15, allowDuplicateIDs: Bool = false) -> [Command] {
        let pool = groupPool()
        let sharedIDs = allowDuplicateIDs ? [UUID(), UUID(), UUID()] : nil
        let count = int(in: countRange)
        return (0..<count).map { _ in command(groupPool: pool, idPool: sharedIDs) }
    }
}

/// 历史全部可测 bug 修复 + 本轮形式化不变量证明/反例的属性测试集
final class PropertyBasedBugTests: XCTestCase {

    private func forAll(
        iterations: Int = 120,
        seed: UInt64 = 0x5EED_2026_1206,
        _ body: (inout SplitMix64, Int) throws -> Void
    ) rethrows {
        var rng = SplitMix64(seed: seed)
        for i in 0..<iterations {
            try body(&rng, i)
        }
    }

    private func makeTempDir() throws -> URL {
        let dir = FileManager.default.temporaryDirectory
            .appendingPathComponent("pbt-\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        return dir
    }

    // MARK: - 1. StringExtensions & HighlightedText (I-16, I-17)

    func testProperty_StringTruncatedNeverCrashesForAnyLimit() {
        forAll(iterations: 200, seed: 101) { rng, _ in
            let text = rng.mixedName()
            let limit = rng.int(in: -20...30)
            let result = text.truncated(to: limit, trailing: "...")
            if limit < 0 {
                XCTAssertEqual(result, text.isEmpty ? "" : "...")
            } else if text.count <= limit {
                XCTAssertEqual(result, text)
            } else {
                XCTAssertEqual(result.count, limit + 3)
                XCTAssertTrue(result.hasSuffix("..."))
            }
        }
    }

    func testProperty_StringRangesOfAlwaysTerminatesAndIsNonOverlapping() {
        let unicodeAlphabet = Array("abAB中文\u{200B}\u{0301} -_/")
        forAll(iterations: 200, seed: 102) { rng, _ in
            let text = rng.string(lengthRange: 0...24, alphabet: unicodeAlphabet)
            let sub = rng.string(lengthRange: 0...5, alphabet: unicodeAlphabet)
            let ranges = text.ranges(of: sub, options: [.caseInsensitive, .diacriticInsensitive])
            var prevEnd = text.startIndex
            for r in ranges {
                XCTAssertFalse(r.isEmpty, "ranges(of:) must never return empty range")
                XCTAssertGreaterThanOrEqual(r.lowerBound, prevEnd)
                XCTAssertLessThanOrEqual(r.upperBound, text.endIndex)
                prevEnd = r.upperBound
            }
        }
    }

    // MARK: - 2. CommandSearchMatcher & Search Scope (fix 4651d86, I-15, I-18)

    func testProperty_SearchMatchesEquivalentToNonEmptyMatchRanges() {
        let queryAlphabet = Array("abcdefghijklmnopqrstuvwxyzABC启动构建网络中文 -")
        forAll(iterations: 200, seed: 201) { rng, _ in
            let text = rng.mixedName()
            let query = rng.string(lengthRange: 0...6, alphabet: queryAlphabet)
            let trimmed = query.trimmingCharacters(in: .whitespacesAndNewlines)
            let matched = CommandSearchMatcher.matches(text, query: query)
            let ranges = CommandSearchMatcher.matchRanges(in: text, query: query)

            if trimmed.isEmpty {
                XCTAssertTrue(matched)
                XCTAssertTrue(ranges.isEmpty)
            } else {
                XCTAssertEqual(matched, !ranges.isEmpty, "Mismatch for text=\(text) query=\(query)")
                var lastUpper = text.startIndex
                for r in ranges {
                    XCTAssertFalse(r.isEmpty)
                    XCTAssertGreaterThanOrEqual(r.lowerBound, lastUpper)
                    XCTAssertLessThanOrEqual(r.upperBound, text.endIndex)
                    lastUpper = r.upperBound
                }
            }
        }
    }

    func testProperty_FilteredCommandsDependsOnlyOnCommandName_4651d86() {
        forAll(iterations: 120, seed: 202) { rng, _ in
            let commands = rng.commands(countRange: 1...12)
            let mutated = commands.map { cmd in
                Command(
                    id: cmd.id,
                    name: cmd.name,
                    command: "completely_different_\(rng.asciiName())",
                    workingDirectory: cmd.workingDirectory,
                    notification: cmd.notification,
                    autoExecute: cmd.autoExecute,
                    group: "other_group_\(rng.int(in: 0...9))",
                    directExecution: cmd.directExecution,
                    hidden: cmd.hidden
                )
            }
            let query = rng.string(lengthRange: 0...4, alphabet: Array("abcqd启动构建"))
            let r1 = CommandsManager.filteredCommands(from: commands, by: query).map(\.id)
            let r2 = CommandsManager.filteredCommands(from: mutated, by: query).map(\.id)
            XCTAssertEqual(r1, r2)
        }
    }

    // MARK: - 3. PaletteListModel Navigation & Derivation (fix 2770e8c, b9ccd7d, I-19)

    func testProperty_PaletteListModelNavigationNeverCrashesForAnyIndex_I19() {
        forAll(iterations: 200, seed: 301) { rng, _ in
            let cmds = rng.commands(countRange: 0...10)
            let model = PaletteListModel.derive(
                commands: cmds,
                searchText: rng.bool(probabilityTrue: 40) ? "a" : "",
                groupOrder: rng.bool() ? rng.groupPool() : nil,
                hiddenGroups: rng.bool() ? [rng.element(from: rng.groupPool())] : [],
                hideUngrouped: rng.bool(probabilityTrue: 20),
                previousIndex: rng.int(in: -10...30)
            )

            // Post-derive invariant: non-empty items => selectedIndex points to a command
            if model.items.contains(where: \.isCommand) {
                XCTAssertTrue(model.items.indices.contains(model.selectedIndex))
                XCTAssertTrue(model.items[model.selectedIndex].isCommand)
            } else {
                XCTAssertEqual(model.selectedIndex, 0)
                XCTAssertNil(model.selectedCommand)
            }

            // Arbitrary out-of-bounds selectedIndex must never trap on movedUp / movedDown / selectedCommand
            let wildIndex = rng.int(in: -20...40)
            let wild = model.updatingSelectedIndex(wildIndex)
            if let up = wild.movedUp() {
                XCTAssertTrue(up.items.indices.contains(up.selectedIndex))
                XCTAssertTrue(up.items[up.selectedIndex].isCommand)
            }
            if let down = wild.movedDown() {
                XCTAssertTrue(down.items.indices.contains(down.selectedIndex))
                XCTAssertTrue(down.items[down.selectedIndex].isCommand)
            }
            _ = wild.selectedCommand
        }
    }

    // MARK: - 4. CommandsManager Group & Visibility Algebra (I-9..I-14, fix 505cfb0)

    func testProperty_GroupAlgebraAndHiddenClosure_I11_I12() {
        forAll(iterations: 150, seed: 401) { rng, _ in
            let cmds = rng.commands(countRange: 0...12)
            let pool = rng.groupPool()
            let order: [String]? = rng.bool() ? pool : nil
            let hiddenWithOrphans = pool + ["OrphanGroup_\(rng.int(in: 0...9))", "   ", ""]

            // I-9: normalizedGroup idempotence
            let raw = "  \(rng.element(from: pool)) \n"
            let n1 = CommandsManager.normalizedGroup(raw)
            XCTAssertEqual(n1, CommandsManager.normalizedGroup(n1))

            // I-11: dissolvingGroup leaves zero orphans in hiddenGroups
            let managed = CommandsManager.managedGroupNames(from: cmds, groupOrder: order)
            if let target = managed.first,
               let dissolved = CommandsManager.dissolvingGroup(
                   target,
                   in: cmds,
                   groupOrder: order,
                   hiddenGroups: hiddenWithOrphans
               ) {
                let remainingSet = Set(CommandsManager.managedGroupNames(from: dissolved.commands, groupOrder: dissolved.groupOrder))
                for h in dissolved.hiddenGroups {
                    XCTAssertTrue(remainingSet.contains(h), "Orphan hidden group leaked after dissolve: \(h)")
                }
                XCTAssertFalse(dissolved.hiddenGroups.contains(target))
            }

            // I-13: movingCommand preserves multiset of IDs & group membership
            if cmds.count >= 2 {
                let src = rng.element(from: cmds)
                let dst = rng.element(from: cmds)
                if let reordered = CommandsManager.movingCommand(src.id, to: dst.id, in: cmds) {
                    XCTAssertEqual(Set(reordered.map(\.id)), Set(cmds.map(\.id)))
                    XCTAssertEqual(reordered.count, cmds.count)
                }
            }

            // I-14: duplicatingCommand produces unique ID & unique name adjacent to original
            if let target = cmds.first,
               let dup = CommandsManager.duplicatingCommand(target.id, in: cmds) {
                XCTAssertEqual(dup.commands.count, cmds.count + 1)
                XCTAssertNotEqual(dup.duplicate.id, target.id)
                XCTAssertFalse(Set(cmds.map(\.name)).contains(dup.duplicate.name))
                XCTAssertEqual(dup.duplicate.command, target.command)
                XCTAssertEqual(dup.duplicate.group, target.group)
            }
        }
    }

    @MainActor
    func testProperty_AssignCommandUpdatesExplicitGroupOrder_I12() throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        forAll(iterations: 40, seed: 402) { rng, idx in
            let cmd = Command(name: "cmd-\(idx)", command: "echo 1", group: "A")
            let order = ["A", "B"]
            let nextGroup = "NewGroup-\(idx)"
            let nextOrder = CommandsManager.groupOrderAfterAssigning(
                toGroup: nextGroup,
                in: [cmd],
                currentGroupOrder: order
            )
            XCTAssertEqual(nextOrder, ["A", "B", nextGroup])
            XCTAssertEqual(
                CommandsManager.groupOrderAfterAssigning(toGroup: nil, in: [cmd], currentGroupOrder: order),
                order
            )
            XCTAssertNil(
                CommandsManager.groupOrderAfterAssigning(toGroup: nextGroup, in: [cmd], currentGroupOrder: nil)
            )
        }
    }

    // MARK: - 5. CommandDraft Whitespace & Reflexivity (fix 7613fd6, I-23)

    func testProperty_CommandDraftPreservesCommandAndUntouchedSessionNotDirty_7613fd6_I23() {
        forAll(iterations: 150, seed: 501) { rng, _ in
            let rawName = "  \(rng.mixedName())  "
            let rawCmd = rng.shellCommandWithSlashesAndWhitespace()
            let rawGroup = rng.bool() ? "  \(rng.element(from: rng.groupPool()))  " : "   "
            let rawWorkDir = rng.bool() ? "   " : "/tmp/a/b"

            let original = Command(
                name: rawName,
                command: rawCmd,
                workingDirectory: rawWorkDir,
                notification: rng.bool(),
                autoExecute: rng.bool(),
                group: rawGroup,
                directExecution: rng.bool(),
                hidden: rng.bool()
            )
            let session = CommandEditorSession.existing(original)
            XCTAssertFalse(session.isDirty, "Untouched session must never be dirty for original=\(original)")

            let saved = session.draft.makeCommand()
            XCTAssertEqual(saved.command, rawCmd, "Command text must preserve leading/trailing whitespace verbatim")
            XCTAssertEqual(saved.name, rawName.trimmingCharacters(in: .whitespacesAndNewlines))
            XCTAssertEqual(saved.group, CommandsManager.normalizedGroup(rawGroup))
        }
    }

    // MARK: - 6. UpdateInfo SemVer Strict Weak Ordering & Prerelease (I-22)

    func testProperty_UpdateInfoStrictWeakOrderAndPrereleaseMonotonicity_I22() {
        forAll(iterations: 200, seed: 601) { rng, _ in
            let maj = rng.int(in: 0...20)
            let min = rng.int(in: 0...20)
            let pat = rng.int(in: 1...20)
            let preTags = ["alpha.1", "beta.1", "beta.2", "rc.1"]
            let pre = rng.element(from: preTags)

            let prev = "\(maj).\(min).\(pat - 1)"
            let prerelease = "\(maj).\(min).\(pat)-\(pre)"
            let finalVer = "\(maj).\(min).\(pat)"
            let vPrefixed = "v\(finalVer)"

            // Reflexivity & v-prefix equivalence
            XCTAssertEqual(UpdateInfo.compareVersions(finalVer, vPrefixed), .orderedSame)
            XCTAssertEqual(UpdateInfo.compareVersions(prerelease, prerelease), .orderedSame)

            // Prerelease monotonicity: prev < a.b.c-pre < a.b.c
            XCTAssertEqual(UpdateInfo.compareVersions(prev, prerelease), .orderedAscending, "\(prev) < \(prerelease)")
            XCTAssertEqual(UpdateInfo.compareVersions(prerelease, prev), .orderedDescending)
            XCTAssertEqual(UpdateInfo.compareVersions(prerelease, finalVer), .orderedAscending, "\(prerelease) < \(finalVer)")
            XCTAssertEqual(UpdateInfo.compareVersions(finalVer, prerelease), .orderedDescending)

            // Transitivity on 3 random versions
            let v1 = "\(rng.int(in: 0...5)).\(rng.int(in: 0...5)).\(rng.int(in: 0...5))"
            let v2 = "\(rng.int(in: 0...5)).\(rng.int(in: 0...5)).\(rng.int(in: 0...5))"
            let v3 = "\(rng.int(in: 0...5)).\(rng.int(in: 0...5)).\(rng.int(in: 0...5))"
            let c12 = UpdateInfo.compareVersions(v1, v2)
            let c23 = UpdateInfo.compareVersions(v2, v3)
            let c13 = UpdateInfo.compareVersions(v1, v3)
            if c12 == .orderedAscending && c23 == .orderedAscending {
                XCTAssertEqual(c13, .orderedAscending)
            }
            if c12 == .orderedDescending && c23 == .orderedDescending {
                XCTAssertEqual(c13, .orderedDescending)
            }
        }
    }

    // MARK: - 7. AppSettings Migration, Round-Trip, Guards, Dynamic Symlink (fixes 10d5d44, 9b2e80b, f2b2452, 06d720f, 534f20c, 004c09b, daf2b21, I-1..I-6)

    func testProperty_AppSettingsMigrationIsIdempotentAndDeduplicatesIDs_10d5d44_9b2e80b() {
        forAll(iterations: 120, seed: 701) { rng, _ in
            var settings = AppSettings()
            var cmds = rng.commands(countRange: 0...14, allowDuplicateIDs: true)
            if rng.bool() {
                cmds.insert(Command(name: "分组头", command: "echo -----", notification: false), at: 0)
            }
            settings.commands = cmds

            _ = AppSettings.migrateIfNeeded(&settings)
            let afterFirst = settings

            // All IDs unique
            let ids = afterFirst.commands.map(\.id)
            XCTAssertEqual(Set(ids).count, ids.count)

            // Idempotent
            let changedSecond = AppSettings.migrateIfNeeded(&settings)
            XCTAssertFalse(changedSecond)
            XCTAssertEqual(settings, afterFirst)
        }
    }

    @MainActor
    func testProperty_SettingsJSONNeverEscapesSlashesAndRoundTrips_f2b2452() throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        try forAll(iterations: 30, seed: 702) { rng, idx in
            let url = dir.appendingPathComponent("settings-\(idx).json")
            let manager = AppSettingsManager(filePath: url, enableFileMonitoring: false, notifyLoadError: false)
            let cmds = rng.commands(countRange: 1...6)
            XCTAssertTrue(manager.saveCommands(cmds))

            let raw = try String(contentsOf: url, encoding: .utf8)
            XCTAssertFalse(raw.contains("\\/"), "JSON must not escape forward slashes")

            let reloaded = AppSettingsManager(filePath: url, enableFileMonitoring: false, notifyLoadError: false)
            XCTAssertEqual(reloaded.settings.commands, cmds)
        }
    }

    @MainActor
    func testProperty_CorruptDiskProtectsOriginalBytesUntilImport_06d720f_534f20c_daf2b21() throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        try forAll(iterations: 20, seed: 703) { rng, idx in
            let url = dir.appendingPathComponent("corrupt-\(idx).json")
            let garbage = Data("{broken-json-\(rng.int(in: 0...9999))".utf8)
            try garbage.write(to: url)

            let manager = AppSettingsManager(filePath: url, enableFileMonitoring: false, notifyLoadError: false)
            XCTAssertFalse(manager.saveCommands(rng.commands(countRange: 1...3)))
            XCTAssertNotNil(manager.lastError)
            XCTAssertEqual(try Data(contentsOf: url), garbage, "Corrupt config on disk must never be overwritten")

            // Import valid file unlocks persistence (fix 534f20c)
            let importURL = dir.appendingPathComponent("import-\(idx).json")
            let validCommands = rng.commands(countRange: 1...4)
            var validSettings = AppSettings()
            validSettings.commands = validCommands
            let encoder = JSONEncoder()
            encoder.dateEncodingStrategy = .iso8601
            try encoder.encode(validSettings).write(to: importURL)

            try manager.importSettings(from: importURL)
            let extra = Command(name: "after-import-\(idx)", command: "echo ok")
            XCTAssertTrue(manager.saveCommands(validCommands + [extra]))

            let reopened = AppSettingsManager(filePath: url, enableFileMonitoring: false, notifyLoadError: false)
            XCTAssertEqual(reopened.settings.commands.last?.name, extra.name)
        }
    }

    @MainActor
    func testProperty_DynamicSymlinkTargetFollowedOnSave_I6() throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        let linkURL = dir.appendingPathComponent("settings.json")
        let manager = AppSettingsManager(filePath: linkURL, enableFileMonitoring: false, notifyLoadError: false)
        XCTAssertTrue(manager.saveCommands([Command(name: "initial", command: "echo 1")]))

        // Replace regular file with symlink pointing to targetB while manager is alive
        let targetB = dir.appendingPathComponent("synced/settings-b.json")
        try FileManager.default.createDirectory(at: targetB.deletingLastPathComponent(), withIntermediateDirectories: true)
        try FileManager.default.removeItem(at: linkURL)
        try FileManager.default.createSymbolicLink(at: linkURL, withDestinationURL: targetB)

        let updated = [Command(name: "after-symlink", command: "echo 2")]
        XCTAssertTrue(manager.saveCommands(updated))

        // Link must remain a symlink and targetB must contain the saved data
        let attrs = try FileManager.default.attributesOfItem(atPath: linkURL.path)
        XCTAssertEqual(attrs[.type] as? FileAttributeType, .typeSymbolicLink)
        let reopened = AppSettingsManager(filePath: targetB, enableFileMonitoring: false, notifyLoadError: false)
        XCTAssertEqual(reopened.settings.commands, updated)
    }

    @MainActor
    func testProperty_SaveInvalidatesInFlightReloadSilent_004c09b() throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        let url = dir.appendingPathComponent("race.json")
        let manager = AppSettingsManager(filePath: url, enableFileMonitoring: false, notifyLoadError: false)
        XCTAssertTrue(manager.saveCommands([Command(name: "old", command: "echo old")]))

        for i in 0..<15 {
            manager.reloadSilent()
            let fresh = [Command(name: "fresh-\(i)", command: "echo \(i)")]
            XCTAssertTrue(manager.saveCommands(fresh))
            XCTAssertEqual(manager.settings.commands.first?.name, "fresh-\(i)")
        }

        let settle = expectation(description: "settle background reloads")
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.15) { settle.fulfill() }
        wait(for: [settle], timeout: 2)
        XCTAssertEqual(manager.settings.commands.first?.name, "fresh-14")
    }

    // MARK: - 8. ExecutionHistory Bad-Disk Guard & Formatting (fixes f2b2452, aab3ea7, a3303e4, I-7, I-8)

    @MainActor
    func testProperty_ExecutionHistoryBadJSONNotOverwrittenByAddRecord_I7() throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        let url = dir.appendingPathComponent("history.json")
        let corrupt = Data("corrupt-history-bytes".utf8)
        try corrupt.write(to: url)

        let history = ExecutionHistory(filePath: url)
        XCTAssertTrue(history.records.isEmpty)

        history.addRecord(ExecutionRecord(command: Command(name: "new", command: "echo 1"), success: true, output: "1"))
        XCTAssertEqual(history.records.count, 1)
        XCTAssertEqual(try Data(contentsOf: url), corrupt, "Corrupt history.json must not be silently overwritten on addRecord")

        // Explicit clearHistory intentionally resets disk
        history.clearHistory()
        XCTAssertEqual(try String(contentsOf: url, encoding: .utf8).trimmingCharacters(in: .whitespacesAndNewlines), "[\n\n]")
    }

    func testProperty_ExecutionRecordFormatRules_aab3ea7() {
        var cal = Calendar(identifier: .gregorian)
        let tz = TimeZone(secondsFromGMT: 8 * 3600)!
        cal.timeZone = tz
        let now = cal.date(from: DateComponents(year: 2026, month: 6, day: 15, hour: 14, minute: 30, second: 0))!

        forAll(iterations: 150, seed: 801) { rng, _ in
            let dayOffset = rng.int(in: -400...0)
            let hour = rng.int(in: 0...23)
            let minute = rng.int(in: 0...59)
            let second = rng.int(in: 0...59)
            let base = cal.date(byAdding: .day, value: dayOffset, to: now)!
            let target = cal.date(bySettingHour: hour, minute: minute, second: second, of: base)!

            let formatted = ExecutionRecord.formatExecutedAt(target, relativeTo: now, calendar: cal, timeZone: tz)
            if dayOffset == 0 {
                XCTAssertTrue(formatted.hasPrefix("今天 "), "Unexpected: \(formatted)")
            } else if dayOffset == -1 {
                XCTAssertTrue(formatted.hasPrefix("昨天 "), "Unexpected: \(formatted)")
            } else if cal.component(.year, from: target) == 2026 {
                XCTAssertFalse(formatted.contains("年"), "Same year must omit year: \(formatted)")
            } else {
                XCTAssertTrue(formatted.contains("年"), "Cross-year must include year: \(formatted)")
            }
        }
    }

    // MARK: - 9. CommandExecutor, NotificationManager, ProcessRunner UTF-8, LaunchAtLogin, TestEnvironment (fixes 7a5b8e7, 175961b, d49757b, a3303e4)

    func testProperty_LaunchArgumentsAndNotificationFailureBody_7a5b8e7_175961b_a3303e4() {
        forAll(iterations: 150, seed: 901) { rng, _ in
            let cmd = Command(
                name: rng.mixedName(),
                command: rng.shellCommandWithSlashesAndWhitespace(),
                directExecution: rng.bool()
            )
            let args = CommandExecutor.launchArguments(for: cmd)
            if cmd.directExecution {
                XCTAssertEqual(args, ["-l", "-c", cmd.command])
            } else {
                XCTAssertEqual(args, ["-i", "-l", "-c", cmd.command])
            }

            let rawErr = "  \n\(rng.asciiName())\n  "
            let sameOut = "  \(rawErr.trimmingCharacters(in: .whitespacesAndNewlines))  "
            let bodySame = NotificationManager.failureBody(error: rawErr, output: sameOut)
            XCTAssertFalse(bodySame.hasPrefix(" ") || bodySame.hasSuffix(" ") || bodySame.hasPrefix("\n"))
            XCTAssertFalse(bodySame.contains("\n"), "Duplicate error/output should be deduplicated")

            let diffOut = "  \n\(rng.mixedName())_diff\n  "
            let bodyDiff = NotificationManager.failureBody(error: rawErr, output: diffOut)
            XCTAssertTrue(bodyDiff.contains("\n"))
        }
    }

    func testProperty_TestEnvironmentAndNotificationPolicy_d49757b() {
        forAll(iterations: 100, seed: 902) { rng, _ in
            var env: [String: String] = ["HOME": "/Users/test", "PATH": "/usr/bin"]
            let inTest = rng.bool()
            if inTest {
                env["XCTestConfigurationFilePath"] = "/tmp/\(rng.int(in: 1...999)).xctestconfiguration"
            }
            XCTAssertEqual(TestEnvironment.isRunning(environment: env), inTest)
            let policy = NotificationPolicy(environment: env)
            XCTAssertEqual(policy.requestsAuthorizationOnLaunch, !inTest)
            XCTAssertEqual(policy.showsAlerts, !inTest)
        }
    }

    func testProperty_ProcessRunnerUTF8BoundaryTruncationNeverSplitsValidScalar_a3303e4() {
        let samples = ["你好世界🚀测试", "abc中文🎉def", "👨‍👩‍👧‍👦多字节UTF8字符串", "plain ascii 12345"]
        forAll(iterations: 150, seed: 903) { rng, _ in
            let str = rng.element(from: samples) + rng.mixedName()
            let fullBytes = Data(str.utf8)
            guard !fullBytes.isEmpty else { return }
            let cut = rng.int(in: 0...fullBytes.count)
            let truncated = Data(fullBytes.prefix(cut))
            let cleaned = ProcessRunner.trimmedTrailingIncompleteUTF8(truncated)
            XCTAssertLessThanOrEqual(cleaned.count, cut)
            XCTAssertNotNil(String(data: cleaned, encoding: .utf8), "Cleaned UTF-8 prefix must always decode cleanly")
        }
    }

    // MARK: - 10. PaletteCoordinator Stale Generation Isolation (fix c4635b4, a3303e4)

    @MainActor
    func testProperty_PaletteCoordinatorIgnoresStaleAutoExecuteCallbacks_c4635b4() throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        let url = dir.appendingPathComponent("palette.json")
        let settings = AppSettingsManager(filePath: url, enableFileMonitoring: false, notifyLoadError: false)
        let cmd1 = Command(name: "A", command: "echo A", autoExecute: true)
        let cmd2 = Command(name: "B", command: "echo B", autoExecute: true)
        XCTAssertTrue(settings.saveCommands([cmd1, cmd2]))

        var pendingCallbacks: [(Command, @MainActor (ExecutionResult) -> Void)] = []
        var cancelledCount = 0
        let coordinator = PaletteCoordinator(settingsManager: settings) { cmd, completion in
            pendingCallbacks.append((cmd, completion))
            return { cancelledCount += 1 }
        }

        for round in 0..<25 {
            coordinator.executeAutoCommands()
            let stale = pendingCallbacks.dropLast(2)
            for (_, cb) in stale {
                cb(.success("stale-\(round)"))
            }
            for (_, state) in coordinator.autoExecuteResults {
                XCTAssertEqual(state, .loading, "Stale callback leaked into round \(round)")
            }
        }
        XCTAssertGreaterThanOrEqual(cancelledCount, 48)

        // Only latest round callbacks update state
        for (cmd, cb) in pendingCallbacks.suffix(2) {
            cb(.success("fresh-\(cmd.name)"))
        }
        XCTAssertEqual(coordinator.autoExecuteResults[cmd1.id], .success("fresh-A"))
        XCTAssertEqual(coordinator.autoExecuteResults[cmd2.id], .success("fresh-B"))
    }

    // MARK: - 11. UpdateManager Coalescing & 4-state Decision (fixes daf2b21, f8b0e64)

    @MainActor
    func testProperty_UpdateManagerCoalescesConcurrentChecksAndRespectsForce_f8b0e64_daf2b21() async throws {
        let dir = try makeTempDir()
        defer { try? FileManager.default.removeItem(at: dir) }

        var rng = SplitMix64(seed: 1101)
        for idx in 0..<12 {
            let url = dir.appendingPathComponent("update-\(idx).json")
            let settings = AppSettingsManager(filePath: url, enableFileMonitoring: false, notifyLoadError: false)
            let latest = "2.\(rng.int(in: 0...9)).\(rng.int(in: 0...9))"
            let isSkipped = rng.bool()
            if isSkipped { settings.setSkippedVersion(latest) }

            var requestCount = 0
            let manager = UpdateManager(
                settingsManager: settings,
                currentVersion: "1.0.0",
                fetchRelease: {
                    requestCount += 1
                    try await Task.sleep(nanoseconds: 10_000_000)
                    return GitHubRelease(
                        tagName: "v\(latest)",
                        htmlURL: URL(string: "https://example.com/\(latest)")!,
                        body: nil
                    )
                }
            )

            async let autoResult = manager.checkForUpdate(force: false)
            async let manualResult = manager.checkForUpdate(force: true)
            let (rAuto, rManual) = await (autoResult, manualResult)

            XCTAssertEqual(requestCount, 1, "Concurrent checks must coalesce into 1 network request")
            if case .available(let info) = rManual {
                XCTAssertEqual(info.latestVersion, latest)
            } else {
                XCTFail("Manual check must report .available regardless of skipped version")
            }
            if isSkipped {
                guard case .skipped = rAuto else { return XCTFail("Auto check must report .skipped when version skipped") }
            } else {
                guard case .available = rAuto else { return XCTFail("Auto check must report .available") }
            }
        }
    }

    // MARK: - 12. KeyDownMonitor Idempotence (fix 03c42fb)

    @MainActor
    func testProperty_KeyDownMonitorStartStopIdempotent_03c42fb() {
        var rng = SplitMix64(seed: 1201)
        let monitor = KeyDownMonitor { $0 }
        for _ in 0..<50 {
            if rng.bool() {
                monitor.start()
                XCTAssertTrue(monitor.isActive)
            } else {
                monitor.stop()
                XCTAssertFalse(monitor.isActive)
            }
        }
        monitor.stop()
        XCTAssertFalse(monitor.isActive)
    }

    // MARK: - 13. LaunchAtLoginManager Idempotence (fix a3303e4)

    func testProperty_LaunchAtLoginNeedsSystemCallIdempotent_a3303e4() {
        let statuses: [Bool] = [true, false]
        for target in statuses {
            // Already matching enabled <-> .enabled
            XCTAssertFalse(LaunchAtLoginManager.needsSystemCall(for: true, currentStatus: .enabled))
            XCTAssertFalse(LaunchAtLoginManager.needsSystemCall(for: false, currentStatus: .notRegistered))
            XCTAssertTrue(LaunchAtLoginManager.needsSystemCall(for: true, currentStatus: .notRegistered))
            XCTAssertTrue(LaunchAtLoginManager.needsSystemCall(for: false, currentStatus: .enabled))
            _ = target
        }
    }
}
