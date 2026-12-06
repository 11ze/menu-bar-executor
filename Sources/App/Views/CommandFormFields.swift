import SwiftUI

/// 与单行输入框同高（36pt）的分组组合框：输入复用中文组词保护，右侧展开原生系统下拉菜单。
struct CommandGroupField: View {
    @Binding var text: String
    let groups: [String]
    @State private var focused = false
    @State private var boxWidth: CGFloat = 224

    static func menuPopupGeometry(boxWidth: CGFloat, buttonSize: NSSize) -> (minimumWidth: CGFloat, origin: NSPoint) {
        let width = max(140, boxWidth)
        return (width, NSPoint(x: -(width - buttonSize.width), y: buttonSize.height + 4))
    }

    var body: some View {
        HStack(spacing: 0) {
            NativeFormTextField(
                placeholder: "选择或输入分组",
                accessibilityLabel: "分组",
                text: $text,
                trailingInset: groups.isEmpty ? 10 : 4,
                focused: $focused
            )
            if !groups.isEmpty {
                GroupDropdownButton(groups: groups, menuWidth: boxWidth, selection: $text)
                    .frame(width: 28, height: 34)
            }
        }
        .modifier(InterfaceFieldChrome(focused: focused))
        .background(GeometryReader { proxy in
            Color.clear
                .onAppear { boxWidth = proxy.size.width }
                .onChange(of: proxy.size.width) { _, newWidth in boxWidth = newWidth }
        })
    }
}

private struct GroupDropdownButton: NSViewRepresentable {
    let groups: [String]
    let menuWidth: CGFloat
    @Binding var selection: String

    func makeCoordinator() -> Coordinator { Coordinator(self) }

    func makeNSView(context: Context) -> NSButton {
        let button = NSButton()
        button.isBordered = false
        button.bezelStyle = .inline
        button.image = NSImage(systemSymbolName: "chevron.down", accessibilityDescription: "展开分组列表")?
            .withSymbolConfiguration(NSImage.SymbolConfiguration(pointSize: 10, weight: .semibold))
        button.contentTintColor = NSColor(InterfaceStyle.muted)
        button.setAccessibilityLabel("展开分组列表")
        button.toolTip = "选择已有分组"
        button.target = context.coordinator
        button.action = #selector(Coordinator.showMenu(_:))
        return button
    }

    func updateNSView(_ button: NSButton, context: Context) {
        context.coordinator.parent = self
        button.contentTintColor = NSColor(InterfaceStyle.muted)
    }

    final class Coordinator: NSObject {
        var parent: GroupDropdownButton
        init(_ parent: GroupDropdownButton) { self.parent = parent }

        @objc func showMenu(_ sender: NSButton) {
            let menu = NSMenu()
            let current = parent.selection.trimmingCharacters(in: .whitespacesAndNewlines)
            for group in parent.groups {
                let item = NSMenuItem(title: group, action: #selector(selectGroup(_:)), keyEquivalent: "")
                item.target = self
                item.representedObject = group
                item.state = (group == current) ? .on : .off
                menu.addItem(item)
            }
            let geometry = CommandGroupField.menuPopupGeometry(boxWidth: parent.menuWidth, buttonSize: sender.bounds.size)
            menu.minimumWidth = geometry.minimumWidth
            menu.popUp(positioning: nil, at: geometry.origin, in: sender)
        }

        @objc private func selectGroup(_ sender: NSMenuItem) {
            guard let group = sender.representedObject as? String else { return }
            parent.selection = group
        }
    }
}
