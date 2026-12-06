import AppKit
import SwiftUI
import XCTest
@testable import MenuBarExecutor

@MainActor
final class InterfaceWindowTests: XCTestCase {
    func testResultPopoverDoesNotUseGraySystemButtonFills() async throws {
        for appearance in [NSAppearance.Name.aqua, .darkAqua] {
            try await assertResultPopoverActionColors(appearance: appearance)
        }
    }

    private func assertResultPopoverActionColors(appearance: NSAppearance.Name) async throws {
        let command = Command(name: "当前分支", command: "printf test", autoExecute: true)
        let window = NSWindow(contentRect: NSRect(x: 200, y: 400, width: 600, height: 36),
                              styleMask: [.titled], backing: .buffered, defer: false)
        window.appearance = NSAppearance(named: appearance)
        window.isReleasedWhenClosed = false
        defer { window.orderOut(nil) }
        let host = NSHostingView(rootView: CommandPaletteRow(command: command, displayIndex: 1,
            isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .success("feature/my_branch")))
        window.contentView = host
        window.setContentSize(NSSize(width: 600, height: 36))
        window.makeKeyAndOrderFront(nil)
        for _ in 0..<10 {
            host.layoutSubtreeIfNeeded()
            if descendants(host).contains(where: { $0 is PaletteResultButton }) { break }
            await nextLayout()
        }
        let result = try XCTUnwrap(descendants(host).compactMap { $0 as? PaletteResultButton }.first)
        result.performClick(nil)
        var popover: NSWindow?
        for _ in 0..<20 {
            await nextLayout()
            popover = NSApp.windows.first { $0.isVisible && String(describing: type(of: $0)).contains("Popover") }
            if popover != nil { break }
        }
        let popoverWindow = try XCTUnwrap(popover)
        defer { popoverWindow.close() }
        let content = try XCTUnwrap(popoverWindow.contentView)
        content.layoutSubtreeIfNeeded()
        let folder = URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("menu-bar-executor-native-reference")
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        let bitmap = try XCTUnwrap(content.bitmapImageRepForCachingDisplay(in: content.bounds))
        content.cacheDisplay(in: content.bounds, to: bitmap)
        let data = try XCTUnwrap(bitmap.representation(using: .png, properties: [:]))
        XCTAssertGreaterThan(data.count, 1000, "结果浮层不能是空截图")
        let suffix = appearance == .aqua ? "light" : "dark"
        try data.write(to: folder.appendingPathComponent("result-popover-actions-\(suffix).png"))
        for (name, area) in [
            ("关闭", NSRect(x: content.bounds.width - 100, y: 20, width: 80, height: 45)),
            ("复制结果", NSRect(x: 20, y: content.bounds.height - 60, width: 110, height: 45))
        ] {
            XCTAssertLessThan(longestGrayFill(in: bitmap, area: area, viewSize: content.bounds.size), 20,
                              "\(name) 应使用设计稿的透明或表面色，不能出现连续的系统灰色填充")
        }
    }

    private func longestGrayFill(in bitmap: NSBitmapImageRep, area: NSRect, viewSize: NSSize) -> CGFloat {
        let scaleX = CGFloat(bitmap.pixelsWide) / viewSize.width
        let scaleY = CGFloat(bitmap.pixelsHigh) / viewSize.height
        var longest = 0
        for y in Int(area.minY * scaleY)..<min(bitmap.pixelsHigh, Int(area.maxY * scaleY)) {
            var run = 0
            for x in Int(area.minX * scaleX)..<min(bitmap.pixelsWide, Int(area.maxX * scaleX)) {
                let color = bitmap.colorAt(x: x, y: y)?.usingColorSpace(.deviceRGB)
                let gray = color.map {
                    let components = [$0.redComponent, $0.greenComponent, $0.blueComponent]
                    return $0.alphaComponent > 0.99 && components.min()! > 0.3 && components.max()! < 0.9
                        && components.max()! - components.min()! < 0.015
                } ?? false
                run = gray ? run + 1 : 0
                longest = max(longest, run)
            }
        }
        return CGFloat(longest) / scaleX
    }


    func testAutoResultNeverUnderlinesItsTextWhenHoveredOrFocused() async throws {
        let command = Command(name: "当前分支", command: "printf test", autoExecute: true)
        let output = "feature/my_branch"
        let window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 600, height: 36),
                              styleMask: [.borderless], backing: .buffered, defer: false)
        window.isReleasedWhenClosed = false
        defer { window.orderOut(nil) }
        let host = NSHostingView(rootView: CommandPaletteRow(command: command, displayIndex: 1,
            isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .success(output)))
        window.contentView = host
        window.setContentSize(NSSize(width: 600, height: 36))
        window.orderFront(nil)
        var resultButton: PaletteResultButton?
        for _ in 0..<10 {
            host.layoutSubtreeIfNeeded()
            resultButton = descendants(host).compactMap { $0 as? PaletteResultButton }.first
            if resultButton != nil { break }
            await nextLayout()
        }
        let button = try XCTUnwrap(resultButton)

        for appearance in [NSAppearance.Name.aqua, .darkAqua] {
            window.appearance = NSAppearance(named: appearance)
            for state in ["normal", "hovered", "focused", "blurred"] {
                window.makeFirstResponder(nil)
                button.updateResult(text: output, hovered: state == "hovered")
                if state == "focused" { XCTAssertTrue(window.makeFirstResponder(button)) }
                if state == "blurred" {
                    XCTAssertTrue(window.makeFirstResponder(button))
                    window.makeFirstResponder(nil)
                }
                XCTAssertEqual(button.attributedTitle.string, output, "不能移除结果原文中的下划线字符")
                button.attributedTitle.enumerateAttribute(.underlineStyle,
                    in: NSRange(location: 0, length: button.attributedTitle.length)) { value, _, _ in
                    XCTAssertEqual((value as? NSNumber)?.intValue ?? 0, 0,
                                   "\(appearance.rawValue) / \(state)：自动执行结果不能添加下划线装饰")
                }
            }
        }
    }

    func testLongAutoResultUsesSpaceBesideShortTitle() async throws {
        let command = Command(name: "IP", command: "printf test", autoExecute: true)
        let output = String(repeating: "192.168.31.108 / ", count: 8)
        let window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 560, height: 36),
                              styleMask: [.borderless], backing: .buffered, defer: false)
        window.isReleasedWhenClosed = false
        defer { window.orderOut(nil) }
        let host = NSHostingView(rootView: CommandPaletteRow(command: command, displayIndex: 1,
            isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .success(output)))
        window.contentView = host
        window.setContentSize(NSSize(width: 560, height: 36))
        window.orderFront(nil)
        await nextLayout()
        host.layoutSubtreeIfNeeded()
        let result = try XCTUnwrap(descendants(host).compactMap { $0 as? NSButton }.first {
            $0.title == output
        })
        let frame = result.convert(result.bounds, to: host)
        XCTAssertGreaterThan(frame.width, 400, "短标题旁的空白应供长结果使用")
        XCTAssertGreaterThan(frame.minX, 40, "结果不能覆盖左侧标题")
        XCTAssertLessThan(frame.minX, 70, "结果应扩展到标题右侧，仅保留间隔")
        XCTAssertLessThan(frame.maxX, 540, "结果右侧应保留快捷键区域")
    }

    func testSyncTextPreservingMarkedTextSkipsWriteWhileComposing() throws {
        let window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 320, height: 60),
                              styleMask: [.titled], backing: .buffered, defer: false)
        window.isReleasedWhenClosed = false
        defer { window.orderOut(nil) }
        let field = NSTextField(frame: NSRect(x: 10, y: 10, width: 300, height: 28))
        field.isEditable = true
        field.stringValue = "ni"
        window.contentView?.addSubview(field)
        window.makeKeyAndOrderFront(nil)
        XCTAssertTrue(window.makeFirstResponder(field))
        let editor = try XCTUnwrap(field.currentEditor() as? NSTextView)
        editor.setMarkedText("ni", selectedRange: NSRange(location: 2, length: 0), replacementRange: NSRange(location: 0, length: 2))
        XCTAssertTrue(editor.hasMarkedText())

        field.syncTextPreservingMarkedText("外部覆盖")
        XCTAssertEqual(field.stringValue, "ni", "中文组词态下不得回写覆盖输入内容")

        editor.unmarkText()
        XCTAssertFalse(editor.hasMarkedText())
        field.syncTextPreservingMarkedText("同步后内容")
        XCTAssertEqual(field.stringValue, "同步后内容", "结束组词后应正常同步外部文本")
    }

    func testApplyWindowChromeHidesSystemTitlebarAndButtons() {
        let window = NSWindow(contentRect: NSRect(x: 0, y: 0, width: 960, height: 600),
                              styleMask: [.titled, .closable, .miniaturizable, .resizable],
                              backing: .buffered, defer: false)
        window.isReleasedWhenClosed = false
        InterfaceStyle.applyWindowChrome(to: window)

        XCTAssertTrue(window.styleMask.contains(.fullSizeContentView))
        XCTAssertTrue(window.titlebarAppearsTransparent)
        XCTAssertEqual(window.titleVisibility, .hidden)
        for buttonType in [NSWindow.ButtonType.closeButton, .miniaturizeButton, .zoomButton] {
            XCTAssertEqual(window.standardWindowButton(buttonType)?.isHidden, true)
        }
    }

    func testAutoResultsRenderAtPanelWidths() async throws {
        let folder = URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("menu-bar-executor-native-reference")
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        let short = Command(name: "IP", command: "printf test", autoExecute: true)
        let long = Command(name: "当前开发环境的网络连接状态与地址", command: "printf test", autoExecute: true)
        let output = "192.168.31.108 / en0 / 当前网络连接正常，以下内容超出行内显示范围"
        for appearance in [NSAppearance.Name.aqua, .darkAqua] {
            let suffix = appearance == .aqua ? "light" : "dark"
            for width in [360, 600, 800] {
                try await snapshot(VStack(spacing: 0) {
                    CommandPaletteRow(command: short, displayIndex: 1, isSelected: true, searchText: "", showsShortcuts: true, autoExecuteState: .success(output))
                    CommandPaletteRow(command: long, displayIndex: 2, isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .success(output))
                    CommandPaletteRow(command: short, displayIndex: 3, isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .success("main"))
                    CommandPaletteRow(command: short, displayIndex: 4, isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .success("第一行\n第二行\n第三行"))
                    CommandPaletteRow(command: short, displayIndex: 5, isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .loading)
                    CommandPaletteRow(command: short, displayIndex: 6, isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .success(""))
                    CommandPaletteRow(command: short, displayIndex: 10, isSelected: false, searchText: "", showsShortcuts: true, autoExecuteState: .failure(output))
                }.background(InterfaceStyle.surface), size: NSSize(width: width, height: 252),
                name: "palette-long-results-\(suffix)-\(width)", folder: folder, appearance: appearance)
            }
        }
    }



    private func assertToolbarSearchFieldAcceptsClickAndTyping(in window: NSWindow, placeholder: String) async throws {
        await nextLayout()
        let content = try XCTUnwrap(window.contentView)
        content.layoutSubtreeIfNeeded()
        let field = try XCTUnwrap(descendants(content).compactMap { $0 as? NSSearchField }.first {
            $0.placeholderString == placeholder
        })
        let originalAppearance = window.appearance
        window.appearance = NSAppearance(named: .aqua)
        defer { window.appearance = originalAppearance }
        let rect = field.convert(field.bounds, to: nil)
        for point in [NSPoint(x: rect.midX, y: rect.midY), NSPoint(x: rect.minX + 10, y: rect.midY),
                      NSPoint(x: rect.midX, y: rect.maxY - 3)] {
            window.makeFirstResponder(nil)
            await nextLayout()
            XCTAssertFalse(try hasBlueTopBorder(around: field, in: content, halfHeight: 17), "搜索框失焦后应恢复普通边框")
            try clickWindow(window, at: point, postUpFirst: true)
            await nextLayout()
            let editor = try XCTUnwrap(field.currentEditor() as? NSTextView, "点击 \(point) 应开始编辑（输入区域 \(rect)）")
            XCTAssertTrue(window.firstResponder === editor)
            XCTAssertTrue(try hasBlueTopBorder(around: field, in: content, halfHeight: 17), "输入前就应显示蓝色焦点边框")
            editor.insertText("sync", replacementRange: editor.selectedRange())
            XCTAssertEqual(field.stringValue, "sync")
            let cell = try XCTUnwrap(field.cell as? NSSearchFieldCell)
            let editorBounds = editor.convert(editor.bounds, to: field)
            XCTAssertGreaterThanOrEqual(editorBounds.minX, cell.searchTextRect(forBounds: field.bounds).minX,
                                        "字段编辑器必须给放大镜留出空间")
            editor.selectAll(nil)
            editor.deleteBackward(nil)
        }

        window.makeFirstResponder(nil)
        await nextLayout()
        XCTAssertTrue(window.makeFirstResponder(field))
        await nextLayout()
        XCTAssertTrue(try hasBlueTopBorder(around: field, in: content, halfHeight: 17), "搜索框获得键盘焦点时应显示蓝色边框")
        window.makeFirstResponder(nil)
        await nextLayout()
        XCTAssertFalse(try hasBlueTopBorder(around: field, in: content, halfHeight: 17), "未输入就移走焦点也应恢复普通边框")
    }

    func testPaletteFooterButtonPaddingAcceptsClick() async throws {
        var historyClicks = 0
        var settingsClicks = 0
        let (window, host) = makeHostedWindow(
            size: NSSize(width: 260, height: 60),
            rootView: HStack(spacing: 12) {
                Button("执行历史") { historyClicks += 1 }
                Button("设置 ⌘,") { settingsClicks += 1 }
            }
            .buttonStyle(PaletteFooterButtonStyle())
            .padding(.leading, 20)
            .frame(width: 260, height: 60, alignment: .leading)
        )
        defer { teardownHostedWindow(window) }

        for _ in 0..<5 {
            host.layoutSubtreeIfNeeded()
            await nextLayout()
        }

        // 「执行历史」起点严格在 x = 20，左右留白各 8pt，高 24pt（垂直居中于 60 -> y ∈ [18, 42]）
        // 分别点中左侧 2pt 留白、底部 2pt 留白、顶部 2pt 留白
        for point in [NSPoint(x: 22, y: 30), NSPoint(x: 46, y: 20), NSPoint(x: 46, y: 40)] {
            let before = historyClicks
            try clickWindow(window, at: point)
            await nextLayout()
            XCTAssertEqual(historyClicks, before + 1, "「执行历史」留白点 \(point) 必须可点击触发")
        }

        // 测量「执行历史」宽度（文本宽 + 左右 16pt）+ 12pt 间距，定位第二个按钮「设置 ⌘,」起点
        let historyTextWidth = ceil(("执行历史" as NSString).size(withAttributes: [.font: NSFont.systemFont(ofSize: 12)]).width)
        let settingsStartX = 20 + historyTextWidth + 16 + 12
        for point in [NSPoint(x: settingsStartX + 2, y: 30), NSPoint(x: settingsStartX + 26, y: 20), NSPoint(x: settingsStartX + 26, y: 40)] {
            let before = settingsClicks
            try clickWindow(window, at: point)
            await nextLayout()
            XCTAssertEqual(settingsClicks, before + 1, "「设置 ⌘,」留白点 \(point) 必须可点击触发")
        }

        // 同时验证真实 CommandPaletteView 底栏最右侧「设置 ⌘,」的右侧/底部留白可打开设置窗口
        LibraryWindowController.shared.window?.close()
        let tempSettingsURL = URL(fileURLWithPath: NSTemporaryDirectory())
            .appendingPathComponent("menu-bar-executor-footer-\(UUID().uuidString).json")
        defer { try? FileManager.default.removeItem(at: tempSettingsURL) }
        let tempSettings = AppSettingsManager(filePath: tempSettingsURL, enableFileMonitoring: false)
        let coordinator = PaletteCoordinator(settingsManager: tempSettings, runAutoCommand: { _, _ in {} })
        let (paletteWindow, paletteHost) = makeHostedWindow(
            size: NSSize(width: 600, height: 503),
            rootView: CommandPaletteView(coordinator: coordinator)
        )
        defer {
            teardownHostedWindow(paletteWindow)
            LibraryWindowController.shared.window?.close()
            LibraryNavigationState.shared.route = .commands
        }
        for _ in 0..<5 {
            paletteHost.layoutSubtreeIfNeeded()
            await nextLayout()
        }
        // 底栏高 36，按钮高 24 垂直居中；点右侧文字入口
        try clickWindow(paletteWindow, at: NSPoint(x: 580, y: 12))
        await nextLayout()
        XCTAssertEqual(LibraryWindowController.shared.window?.isVisible, true, "真实命令面板底栏「设置」应能打开命令库设置")
        XCTAssertEqual(LibraryNavigationState.shared.route, .settings)
    }










    /// SwiftUI 在窗口上屏后才挂载自绘窗口按钮，等几个主循环周期再查找。
    private func waitForCloseButton(in content: NSView) async -> NSButton? {
        for _ in 0..<10 {
            content.layoutSubtreeIfNeeded()
            if let button = descendants(content).compactMap({ $0 as? NSButton }).first(where: {
                $0.accessibilitySubrole() == .closeButton
            }) {
                return button
            }
            await nextLayout()
        }
        return nil
    }

    /// NSHostingView 用翻转坐标：55 点标题区里自绘按钮中心距顶 27.5 点上下 1 点，系统标题栏的安全区会把它再推下 32 点。
    private func assertHeaderPinnedToTop(_ close: NSButton, in content: NSView, _ message: String) {
        XCTAssertEqual(close.convert(close.bounds, to: content).midY, 27.5, accuracy: 2, message)
    }

    /// 保存真实 NSHostingView 渲染供逐屏核对，不以像素常量代替视觉验收。

    func testLibraryReferenceSnapshot() async throws {
        let folder = URL(fileURLWithPath: NSTemporaryDirectory()).appendingPathComponent("menu-bar-executor-native-reference")
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        for appearance in [NSAppearance.Name.aqua, .darkAqua] {
            let suffix = appearance == .aqua ? "light" : "dark"
            LibraryNavigationState.shared.route = .commands
            try await snapshot(LibraryWindowView(), size: NSSize(width: 1080, height: 665),
                               name: "library-\(suffix)", folder: folder, appearance: appearance)
            LibraryNavigationState.shared.route = .history
            try await snapshot(LibraryWindowView(), size: NSSize(width: 1080, height: 665),
                               name: "library-history-\(suffix)", folder: folder, appearance: appearance)
            LibraryNavigationState.shared.route = .settings
            try await snapshot(LibraryWindowView(), size: NSSize(width: 1080, height: 665),
                               name: "library-settings-\(suffix)", folder: folder, appearance: appearance)
        }
        LibraryNavigationState.shared.route = .commands
    }

    private func snapshot<Content: View>(_ content: Content, size: NSSize, name: String, folder: URL, appearance: NSAppearance.Name, fitHeight: Bool = false, prepare: ((NSView) -> Void)? = nil) async throws {
        let window = NSWindow(contentRect: NSRect(origin: .zero, size: size), styleMask: [.borderless], backing: .buffered, defer: false)
        window.appearance = NSAppearance(named: appearance)
        window.isReleasedWhenClosed = false
        defer {
            window.orderOut(nil)
            window.contentView = nil
        }
        let host = NSHostingView(rootView: content)
        window.contentView = host
        window.setContentSize(size)
        window.orderFront(nil)
        await nextLayout()
        host.layoutSubtreeIfNeeded()
        if fitHeight {
            for _ in 0..<5 {
                await nextLayout()
                host.layoutSubtreeIfNeeded()
            }
            window.setContentSize(NSSize(width: size.width, height: host.fittingSize.height))
            host.layoutSubtreeIfNeeded()
        }
        prepare?(host)
        let bitmap = try XCTUnwrap(host.bitmapImageRepForCachingDisplay(in: host.bounds))
        host.cacheDisplay(in: host.bounds, to: bitmap)
        let data = try XCTUnwrap(bitmap.representation(using: .png, properties: [:]))
        XCTAssertGreaterThan(data.count, 1000, "不能把空图片当作界面渲染成功")
        try data.write(to: folder.appendingPathComponent(name + ".png"))
    }

    private func makeHostedWindow<Content: View>(
        size: NSSize,
        appearance: NSAppearance.Name? = nil,
        rootView: Content
    ) -> (NSWindow, NSHostingView<Content>) {
        let window = NSWindow(
            contentRect: NSRect(origin: NSPoint(x: 120, y: 120), size: size),
            styleMask: [.titled, .closable],
            backing: .buffered,
            defer: false
        )
        if let appearance { window.appearance = NSAppearance(named: appearance) }
        window.isReleasedWhenClosed = false
        let host = NSHostingView(rootView: rootView)
        window.contentView = host
        window.makeKeyAndOrderFront(nil)
        return (window, host)
    }

    private func teardownHostedWindow(_ window: NSWindow) {
        window.orderOut(nil)
        window.contentView = nil
    }

    private func clickWindow(_ window: NSWindow, at point: NSPoint, postUpFirst: Bool = false) throws {
        let down = try XCTUnwrap(NSEvent.mouseEvent(
            with: .leftMouseDown, location: point, modifierFlags: [],
            timestamp: ProcessInfo.processInfo.systemUptime, windowNumber: window.windowNumber,
            context: nil, eventNumber: 1, clickCount: 1, pressure: 1
        ))
        let up = try XCTUnwrap(NSEvent.mouseEvent(
            with: .leftMouseUp, location: point, modifierFlags: [],
            timestamp: ProcessInfo.processInfo.systemUptime, windowNumber: window.windowNumber,
            context: nil, eventNumber: 2, clickCount: 1, pressure: 1
        ))
        if postUpFirst {
            NSApp.postEvent(up, atStart: true)
            window.sendEvent(down)
        } else {
            window.sendEvent(down)
            window.sendEvent(up)
        }
    }

    private func hasBlueTopBorder(around view: NSView, in content: NSView, halfHeight: CGFloat) throws -> Bool {
        content.layoutSubtreeIfNeeded()
        let bounds = content.bounds
        let bitmap = try XCTUnwrap(content.bitmapImageRepForCachingDisplay(in: bounds))
        content.cacheDisplay(in: bounds, to: bitmap)
        let viewBounds = view.convert(view.bounds, to: content)
        let scaleX = CGFloat(bitmap.pixelsWide) / bounds.width
        let scaleY = CGFloat(bitmap.pixelsHigh) / bounds.height
        let x = Int(viewBounds.midX * scaleX)
        let centerY = content.isFlipped ? viewBounds.midY : bounds.maxY - viewBounds.midY
        let top = Int((centerY - halfHeight) * scaleY)
        return ((top - 2)...(top + 2)).contains { y in
            guard let color = bitmap.colorAt(x: x, y: y)?.usingColorSpace(.sRGB) else { return false }
            return color.blueComponent - color.redComponent > 0.35
        }
    }

    private func nextLayout() async {
        await withCheckedContinuation { (continuation: CheckedContinuation<Void, Never>) in
            DispatchQueue.main.async { continuation.resume() }
        }
    }

    private func descendants(_ view: NSView) -> [NSView] {
        view.subviews.flatMap { [$0] + descendants($0) }
    }
}
