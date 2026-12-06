import XCTest
import CoreGraphics
import ServiceManagement
@testable import MenuBarExecutor

final class AppSettingsManagerTests: XCTestCase {

    private var tempDirectory: URL!

    override func setUpWithError() throws {
        tempDirectory = FileManager.default.temporaryDirectory
            .appendingPathComponent("appsettings-tests-\(UUID().uuidString)", isDirectory: true)
        try FileManager.default.createDirectory(at: tempDirectory, withIntermediateDirectories: true)
    }

    override func tearDownWithError() throws {
        try FileManager.default.removeItem(at: tempDirectory)
    }

    private func makeFileURL() -> URL {
        tempDirectory.appendingPathComponent("settings.json")
    }

    /// 模拟外部编辑器的原子替换写（.tmp 中转 + rename 覆盖，与自身 save() 同款）
    private func atomicallyReplace(fileURL: URL, with data: Data) throws {
        let tempURL = fileURL.appendingPathExtension("tmp")
        try data.write(to: tempURL)
        try FileManager.default.replaceItem(at: fileURL, withItemAt: tempURL, backupItemName: nil, resultingItemURL: nil)
    }

    // MARK: - 迁移纯函数

    func testMigrateIfNeeded_FakeGroupSeparator() {
        var settings = AppSettings()
        settings.commands = [
            Command(name: "分组甲", command: "echo ----------------", notification: false),
            Command(name: "ls", command: "ls"),
            Command(name: "分组乙", command: "echo ===", notification: false),
            Command(name: "pwd", command: "pwd"),
        ]

        let migrated = AppSettings.migrateIfNeeded(&settings)

        XCTAssertTrue(migrated)
        XCTAssertEqual(settings.commands.map(\.name), ["ls", "pwd"])
        XCTAssertEqual(settings.commands[0].group, "分组甲")
        XCTAssertEqual(settings.commands[1].group, "分组乙")
        XCTAssertEqual(settings.groupOrder, ["分组甲", "分组乙"])
    }

    func testMigrateIfNeeded_DuplicateCommandIds() {
        var settings = AppSettings()
        let original = Command(name: "A", command: "ls")
        let duplicate = Command(name: "B", command: "pwd")
        settings.commands = [original, duplicate]
        settings.commands[1].id = original.id

        let migrated = AppSettings.migrateIfNeeded(&settings)

        XCTAssertTrue(migrated)
        XCTAssertEqual(settings.commands[0].id, original.id)
        XCTAssertNotEqual(settings.commands[0].id, settings.commands[1].id)
    }

    func testMigrateIfNeeded_CleanSettingsReturnsFalse() {
        var settings = AppSettings()
        settings.commands = [
            Command(name: "ls", command: "ls"),
            Command(name: "pwd", command: "pwd"),
        ]
        let snapshot = settings

        let migrated = AppSettings.migrateIfNeeded(&settings)

        XCTAssertFalse(migrated)
        XCTAssertEqual(settings, snapshot)
    }

    // MARK: - Manager seam（临时目录注入）

    /// 坏 JSON：加载失败时内存保持默认，且未加载成功前拒绝写入，磁盘内容不被空默认值覆盖
    @MainActor
    func testInit_BrokenJSONDoesNotOverwriteDisk() throws {
        let fileURL = makeFileURL()
        let broken = Data("not json at all".utf8)
        try broken.write(to: fileURL)

        // notifyLoadError 关闭：测试环境不向系统通知中心泄漏配置错误弹窗
        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false, notifyLoadError: false)
        XCTAssertTrue(manager.settings.commands.isEmpty)

        manager.setDefaultInputSource("com.apple.keylayout.ABC")
        XCTAssertEqual(try Data(contentsOf: fileURL), broken)
    }

    /// 写入落盘可被新实例读到
    @MainActor
    func testSaveLoad_RoundTripAcrossInstances() throws {
        let fileURL = makeFileURL()

        let writer = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        writer.setDefaultInputSource("com.apple.keylayout.ABC")

        let reader = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertEqual(reader.settings.defaultInputSourceID, "com.apple.keylayout.ABC")
    }

    @MainActor
    func testAutoCheckUpdates_LegacyDefaultAndPersistedChoice() throws {
        let fileURL = makeFileURL()
        try Data("{\"commands\":[]}".utf8).write(to: fileURL)
        let writer = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertTrue(writer.settings.autoCheckUpdates)
        writer.setAutoCheckUpdates(false)
        let reader = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertFalse(reader.settings.autoCheckUpdates)
        let exportedURL = tempDirectory.appendingPathComponent("export.json")
        try reader.exportSettings(to: exportedURL)
        let decoded = try JSONDecoder().decode(AppSettings.self, from: Data(contentsOf: exportedURL))
        XCTAssertFalse(decoded.autoCheckUpdates)
    }

    /// 原子写入不残留 .tmp 文件
    @MainActor
    func testSave_LeavesNoTempFile() throws {
        let fileURL = makeFileURL()

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        manager.setSkippedVersion("1.2.3")

        let contents = try FileManager.default.contentsOfDirectory(atPath: tempDirectory.path)
        XCTAssertEqual(contents, ["settings.json"])
    }

    @MainActor
    func testImportSaveFailure_PreservesPreviousSettingsAndThrows() throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": [], "skippedVersion": "before"}"#.utf8).write(to: fileURL)
        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        let imported = tempDirectory.appendingPathComponent("import.json")
        try Data(#"{"commands": [], "skippedVersion": "after"}"#.utf8).write(to: imported)
        try FileManager.default.setAttributes([.posixPermissions: 0o500], ofItemAtPath: tempDirectory.path)
        defer { try? FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: tempDirectory.path) }

        XCTAssertThrowsError(try manager.importSettings(from: imported))
        XCTAssertEqual(manager.settings.skippedVersion, "before")
        let restarted = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertEqual(restarted.settings.skippedVersion, "before")
    }

    @MainActor
    func testFileCreatedAfterStartup_ReloadsAutomatically() async throws {
        let fileURL = makeFileURL()
        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: true)
        try Data(#"{"commands": [], "skippedVersion": "created"}"#.utf8).write(to: fileURL)
        try await waitUntil(timeout: 3) { manager.settings.skippedVersion == "created" }
    }

    @MainActor
    func testLoadFailureReportsFailureAndKeepsLastGoodSettings() throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": [], "skippedVersion": "good"}"#.utf8).write(to: fileURL)
        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        try Data("broken".utf8).write(to: fileURL)
        XCTAssertFalse(manager.load(notifyError: false))
        XCTAssertEqual(manager.settings.skippedVersion, "good")
    }

    @MainActor
    func testCommandSaveFailureKeepsSnapshotAndCanRetry() throws {
        let fileURL = makeFileURL()
        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        let before = Command(name: "原命令", command: "true")
        XCTAssertTrue(manager.saveCommands([before]))
        try FileManager.default.setAttributes([.posixPermissions: 0o500], ofItemAtPath: tempDirectory.path)
        defer { try? FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: tempDirectory.path) }
        let after = Command(name: "新命令", command: "false")
        XCTAssertFalse(manager.saveCommands([after]))
        XCTAssertNotNil(manager.lastError)
        XCTAssertEqual(manager.settings.commands, [before])
        XCTAssertEqual(AppSettingsManager(filePath: fileURL, enableFileMonitoring: false).settings.commands, [before])
        try FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: tempDirectory.path)
        XCTAssertTrue(manager.saveCommands([after]))
        XCTAssertNil(manager.lastError)
        XCTAssertEqual(AppSettingsManager(filePath: fileURL, enableFileMonitoring: false).settings.commands, [after])
    }

    @MainActor
    func testCommitBeforeSuccessfulLoadReportsActualLoadError() throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)
        // 无读权限导致加载失败：此时拒写应重放真实原因，而不是虚构“文件损坏”
        try FileManager.default.setAttributes([.posixPermissions: 0o000], ofItemAtPath: fileURL.path)
        defer { try? FileManager.default.setAttributes([.posixPermissions: 0o644], ofItemAtPath: fileURL.path) }
        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false, notifyLoadError: false)
        XCTAssertFalse(manager.saveCommands([Command(name: "新命令", command: "true")]))
        guard case .configSaveFailed(let underlying)? = manager.lastError,
              let cocoa = underlying as? CocoaError, cocoa.code == .fileReadNoPermission else {
            return XCTFail("应报告真实的加载失败原因，实际: \(String(describing: manager.lastError))")
        }
    }

    @MainActor
    func testDeletedFileCanBeRecreatedAndThenEditedInPlace() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)
        let manager = AppSettingsManager(
            filePath: fileURL,
            enableFileMonitoring: true,
            fileChangeDebounceNanoseconds: 30_000_000
        )
        try FileManager.default.removeItem(at: fileURL)
        try await Task.sleep(nanoseconds: 120_000_000)
        try Data(#"{"commands": [], "skippedVersion": "recreated"}"#.utf8).write(to: fileURL)
        try await waitUntil(timeout: 3) { manager.settings.skippedVersion == "recreated" }
        try Data(#"{"commands": [], "skippedVersion": "edited"}"#.utf8).write(to: fileURL)
        try await waitUntil(timeout: 3) { manager.settings.skippedVersion == "edited" }
    }

    @MainActor
    func testDisabledMonitoringStaysDisabledAfterSaveAndReload() async throws {
        let fileURL = makeFileURL()
        let manager = AppSettingsManager(
            filePath: fileURL,
            enableFileMonitoring: false,
            fileChangeDebounceNanoseconds: 30_000_000
        )
        manager.setSkippedVersion("saved")
        manager.reloadSilent()
        try await Task.sleep(nanoseconds: 120_000_000)
        try Data(#"{"commands": [], "skippedVersion": "external"}"#.utf8).write(to: fileURL)
        try await Task.sleep(nanoseconds: 150_000_000)
        XCTAssertEqual(manager.settings.skippedVersion, "saved")
    }

    @MainActor
    func testRelativeSymlinkPreservesLinkAndMonitorsTarget() async throws {
        let targetDirectory = tempDirectory.appendingPathComponent("target")
        try FileManager.default.createDirectory(at: targetDirectory, withIntermediateDirectories: true)
        let target = targetDirectory.appendingPathComponent("settings.json")
        try Data(#"{"commands": []}"#.utf8).write(to: target)
        let link = makeFileURL()
        try FileManager.default.createSymbolicLink(atPath: link.path, withDestinationPath: "target/settings.json")
        let manager = AppSettingsManager(filePath: link, enableFileMonitoring: true)
        XCTAssertTrue(manager.setSkippedVersion("saved"))
        XCTAssertEqual(try FileManager.default.destinationOfSymbolicLink(atPath: link.path), "target/settings.json")
        XCTAssertEqual(AppSettingsManager(filePath: target, enableFileMonitoring: false).settings.skippedVersion, "saved")
        try atomicallyReplace(fileURL: target, with: Data(#"{"commands": [], "skippedVersion": "external"}"#.utf8))
        try await waitUntil(timeout: 3) { manager.settings.skippedVersion == "external" }
    }

    @MainActor
    func testSymlinkToMissingTargetSurvivesFirstSave() throws {
        let target = tempDirectory.appendingPathComponent("target/settings.json")
        let link = makeFileURL()
        try FileManager.default.createSymbolicLink(at: link, withDestinationURL: target)
        let manager = AppSettingsManager(filePath: link, enableFileMonitoring: true)
        XCTAssertTrue(manager.setSkippedVersion("first-save"))
        XCTAssertEqual(try FileManager.default.destinationOfSymbolicLink(atPath: link.path), target.path)
        XCTAssertEqual(AppSettingsManager(filePath: target, enableFileMonitoring: false).settings.skippedVersion, "first-save")
    }

    // MARK: - 文件监听

    /// 外部就地写文件，等待防抖后配置被重载
    @MainActor
    func testExternalWrite_TriggersReload() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: true)

        let external = Data(#"{"commands": [], "defaultInputSourceID": "com.apple.external"}"#.utf8)
        try external.write(to: fileURL)

        try await waitUntil(timeout: 3) {
            manager.settings.defaultInputSourceID == "com.apple.external"
        }
    }

    /// bug① 复现：save 失败（目录只读）后 skip 标志不得残留，下一次真实的外部修改仍要触发重载
    @MainActor
    func testSaveFailure_DoesNotSwallowNextExternalChange() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: true)

        // 目录只读 → save 失败
        try FileManager.default.setAttributes([.posixPermissions: 0o500], ofItemAtPath: tempDirectory.path)
        defer {
            try? FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: tempDirectory.path)
        }
        manager.setDefaultInputSource("com.apple.keylayout.ABC")
        try FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: tempDirectory.path)

        // 外部就地写（同 inode，触发 .write）
        let external = Data(#"{"commands": [], "defaultInputSourceID": "com.apple.external"}"#.utf8)
        try external.write(to: fileURL)

        try await waitUntil(timeout: 3) {
            manager.settings.defaultInputSourceID == "com.apple.external"
        }
    }

    /// 迁移场景（init 时旧格式触发写盘 + 监听重建）后，外部写仍能触发重载
    @MainActor
    func testMigrationThenExternalWrite_TriggersReload() async throws {
        let fileURL = makeFileURL()
        // 旧格式：echo 分隔符假分组
        let legacy = """
        {"commands": [
            {"name": "分组甲", "command": "echo ----------------", "notification": false},
            {"name": "ls", "command": "ls"}
        ]}
        """
        try Data(legacy.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: true)
        XCTAssertEqual(manager.settings.commands.first?.group, "分组甲")

        let external = Data(#"{"commands": [], "skippedVersion": "9.9.9"}"#.utf8)
        try external.write(to: fileURL)

        try await waitUntil(timeout: 3) {
            manager.settings.skippedVersion == "9.9.9"
        }
    }

    /// 外部原子替换（写 .tmp + rename 覆盖，编辑器常见写法）也要触发重载
    @MainActor
    func testExternalAtomicReplace_TriggersReload() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: true)

        try atomicallyReplace(fileURL: fileURL, with: Data(#"{"commands": [], "skippedVersion": "7.7.7"}"#.utf8))

        try await waitUntil(timeout: 3) {
            manager.settings.skippedVersion == "7.7.7"
        }
    }

    /// 自身 save 后紧跟外部写：save 不得干扰下一次外部修改触发的重载
    /// （原「自身 save 不触发重载通知」的观察面随 settingsDidReload 通知删除，
    ///   回环语义由本测试覆盖：若 save 误触发重载，外部写的时序窗口会被扰动）
    @MainActor
    func testOwnSaveThenExternalWrite_ExternalWins() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: true)

        manager.setSkippedVersion("1.0.0")

        let external = Data(#"{"commands": [], "skippedVersion": "2.0.0"}"#.utf8)
        try external.write(to: fileURL)

        try await waitUntil(timeout: 3) {
            manager.settings.skippedVersion == "2.0.0"
        }
    }

    /// 内存即真相：监听关闭（内存与磁盘脱节）时写帧，不再读盘兜底，磁盘上的外部修改会被内存覆盖
    @MainActor
    func testUpdatePaletteFrame_MemoryWinsWhenMemoryStale() throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)

        // 外部改磁盘（监听关闭，内存保持落后）
        try Data(#"{"commands": [], "skippedVersion": "5.0.0"}"#.utf8).write(to: fileURL)

        manager.updatePaletteFrame(origin: CGPoint(x: 10, y: 20), size: NSSize(width: 300, height: 500))

        let reader = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertEqual(reader.settings.palettePosition, CGPoint(x: 10, y: 20))
        XCTAssertEqual(reader.settings.paletteSize, NSSize(width: 300, height: 500))
        XCTAssertNotEqual(reader.settings.skippedVersion, "5.0.0")
    }

    /// 守护新机制：监听开着时外部原子替换被重载进内存，写帧不丢外部字段
    @MainActor
    func testUpdatePaletteFrame_AfterMonitorSync_KeepsExternalChanges() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: true)

        try atomicallyReplace(fileURL: fileURL, with: Data(#"{"commands": [], "skippedVersion": "5.0.0"}"#.utf8))

        try await waitUntil(timeout: 3) {
            manager.settings.skippedVersion == "5.0.0"
        }

        manager.updatePaletteFrame(origin: CGPoint(x: 10, y: 20), size: NSSize(width: 300, height: 500))

        let reader = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertEqual(reader.settings.palettePosition, CGPoint(x: 10, y: 20))
        XCTAssertEqual(reader.settings.paletteSize, NSSize(width: 300, height: 500))
        XCTAssertEqual(reader.settings.skippedVersion, "5.0.0")
    }

    /// reloadSilent 后台执行：磁盘内容最终被应用到内存
    @MainActor
    func testReloadSilent_EventuallyAppliesDiskContent() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false, notifyLoadError: false)

        try Data(#"{"commands": [], "skippedVersion": "4.2.0"}"#.utf8).write(to: fileURL)
        manager.reloadSilent()

        try await waitUntil(timeout: 3) {
            manager.settings.skippedVersion == "4.2.0"
        }
    }

    /// import 期间在飞的 reloadSilent 不得把旧盘内容盖回刚导入的内存：
    /// save() 统一失效在飞重载。在飞块的主线程应用必然排在测试方法（占着主线程）让出之后，
    /// 因此 import 后的 sleep 结束时它已回来过，断言即钉住守卫
    @MainActor
    func testImportDuringInFlightReload_DoesNotOverwriteImportedSettings() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": [], "skippedVersion": "1.0.0"}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false, notifyLoadError: false)

        // 发起后台重载（在飞读到的是磁盘上的 1.0.0）
        manager.reloadSilent()

        // 立即导入 9.9.9（同步应用 + save 失效 token）
        let importURL = tempDirectory.appendingPathComponent("import.json")
        try Data(#"{"commands": [], "skippedVersion": "9.9.9"}"#.utf8).write(to: importURL)
        try manager.importSettings(from: importURL)
        XCTAssertEqual(manager.settings.skippedVersion, "9.9.9")

        // 让在飞重载的主线程应用块回来：token 已失效，不得盖回 1.0.0
        try await Task.sleep(nanoseconds: 120_000_000)
        XCTAssertEqual(manager.settings.skippedVersion, "9.9.9")
    }

    /// 启动时 JSON 损坏（isLoaded 保持 false）后导入合法配置：导入即一次成功加载，
    /// 必须落盘——新实例（模拟重启）读回导入内容，而不是磁盘上的旧坏 JSON
    @MainActor
    func testImportAfterBrokenStartup_PersistsAcrossRestart() throws {
        let fileURL = makeFileURL()
        try Data("not json at all".utf8).write(to: fileURL)

        let manager = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false, notifyLoadError: false)

        let importURL = tempDirectory.appendingPathComponent("import.json")
        try Data(#"{"commands": [], "skippedVersion": "3.3.3"}"#.utf8).write(to: importURL)
        try manager.importSettings(from: importURL)
        XCTAssertEqual(manager.settings.skippedVersion, "3.3.3")

        let restarted = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false, notifyLoadError: false)
        XCTAssertEqual(restarted.settings.skippedVersion, "3.3.3")
    }

    /// 外部原子替换写入坏 JSON 后，监听不得死寂：随后外部就地修复文件仍要触发重载
    /// （解码失败的 reloadSilent 也要对齐监听到新 inode，否则坏文件期间外部修改全部丢失）
    @MainActor
    func testBrokenJSONThenExternalFix_StillReloads() async throws {
        let fileURL = makeFileURL()
        try Data(#"{"commands": []}"#.utf8).write(to: fileURL)

        let manager = AppSettingsManager(
            filePath: fileURL,
            enableFileMonitoring: true,
            fileChangeDebounceNanoseconds: 30_000_000
        )

        try atomicallyReplace(fileURL: fileURL, with: Data("not json at all".utf8))
        // 等防抖 + 后台读盘跑完，失败路径对监听的影响已定型
        try await Task.sleep(nanoseconds: 150_000_000)

        // 就地修复（同 inode，只产生 .write 事件）
        try Data(#"{"commands": [], "skippedVersion": "6.6.6"}"#.utf8).write(to: fileURL)

        try await waitUntil(timeout: 3) {
            manager.settings.skippedVersion == "6.6.6"
        }
    }

    @MainActor
    func testSetLaunchAtLogin_WhenSystemRegistrationFails_ReportsErrorAndKeepsSnapshot() throws {
        let fileURL = makeFileURL()
        let stubError = NSError(domain: "SMAppService", code: 1, userInfo: [NSLocalizedDescriptionKey: "未获授权"])
        let manager = AppSettingsManager(
            filePath: fileURL,
            enableFileMonitoring: false,
            applyLaunchAtLogin: { _ in throw stubError }
        )

        XCTAssertFalse(manager.setLaunchAtLogin(true))
        XCTAssertFalse(manager.settings.launchAtLogin)
        guard case .launchAtLoginFailed? = manager.lastError else {
            return XCTFail("期望 .launchAtLoginFailed，实际: \(String(describing: manager.lastError))")
        }
        XCTAssertFalse(AppSettingsManager(filePath: fileURL, enableFileMonitoring: false).settings.launchAtLogin)
    }

    @MainActor
    func testSetLaunchAtLogin_WhenDiskSaveFails_RollsBackSystemState() throws {
        let fileURL = makeFileURL()
        var applied: [Bool] = []
        let manager = AppSettingsManager(
            filePath: fileURL,
            enableFileMonitoring: false,
            applyLaunchAtLogin: { applied.append($0) }
        )
        XCTAssertTrue(manager.saveCommands([]))
        try FileManager.default.setAttributes([.posixPermissions: 0o500], ofItemAtPath: tempDirectory.path)
        defer { try? FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: tempDirectory.path) }

        XCTAssertFalse(manager.setLaunchAtLogin(true))
        XCTAssertFalse(manager.settings.launchAtLogin)
        XCTAssertEqual(applied, [true, false], "写盘失败后应回滚系统登录项状态")
        guard case .configSaveFailed? = manager.lastError else {
            return XCTFail("期望 .configSaveFailed，实际: \(String(describing: manager.lastError))")
        }
    }

    @MainActor
    func testSaveGroupOrder_PersistsAcrossInstances() throws {
        let fileURL = makeFileURL()
        let writer = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertTrue(writer.saveGroupOrder(["B组", "A组"]))

        let reader = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertEqual(reader.settings.groupOrder, ["B组", "A组"])
    }

    @MainActor
    func testUpdateCommandsAndGroupOrder_PersistsAtomically() throws {
        let fileURL = makeFileURL()
        let writer = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        let cmd = Command(name: "回声", command: "echo hi", group: "新组")
        XCTAssertTrue(writer.updateCommandsAndGroupOrder(commands: [cmd], groupOrder: ["新组", "空组"]))

        let reader = AppSettingsManager(filePath: fileURL, enableFileMonitoring: false)
        XCTAssertEqual(reader.settings.commands, [cmd])
        XCTAssertEqual(reader.settings.groupOrder, ["新组", "空组"])
    }

    func testLaunchAtLogin_IdempotencyDecisionPreventsRedundantSystemCalls() {
        guard #available(macOS 13.0, *) else { return }
        XCTAssertFalse(LaunchAtLoginManager.needsSystemCall(for: true, currentStatus: .enabled))
        XCTAssertTrue(LaunchAtLoginManager.needsSystemCall(for: true, currentStatus: .notRegistered))
        XCTAssertTrue(LaunchAtLoginManager.needsSystemCall(for: true, currentStatus: .requiresApproval))
        XCTAssertFalse(LaunchAtLoginManager.needsSystemCall(for: false, currentStatus: .notRegistered))
        XCTAssertFalse(LaunchAtLoginManager.needsSystemCall(for: false, currentStatus: .notFound))
        XCTAssertTrue(LaunchAtLoginManager.needsSystemCall(for: false, currentStatus: .enabled))
        XCTAssertTrue(LaunchAtLoginManager.needsSystemCall(for: false, currentStatus: .requiresApproval))
    }

    // MARK: - 轮询等待

    private func waitUntil(timeout: TimeInterval, condition: @escaping () -> Bool) async throws {
        let deadline = Date().addingTimeInterval(timeout)
        while Date() < deadline {
            if condition() { return }
            try await Task.sleep(nanoseconds: 15_000_000)
        }
        XCTFail("等待条件超时（\(timeout)s）")
    }
}
