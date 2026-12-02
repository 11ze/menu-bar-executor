import SwiftUI
import UniformTypeIdentifiers

struct LibrarySidebar: View {
    @ObservedObject private var manager = CommandsManager.shared
    @ObservedObject private var settings = AppSettingsManager.shared
    @ObservedObject private var navigation = LibraryNavigationState.shared
    @ObservedObject private var draftState = LibraryDraftState.shared

    @State private var showingNewGroup = false
    @State private var newGroupDraft = ""
    @State private var renamingGroup: String?
    @State private var renameDraft = ""
    @State private var showingRename = false
    @State private var pendingDeleteGroup: String?
    @State private var showingDelete = false
    @State private var hoveredKey: String?

    private var groups: [String] {
        CommandsManager.managedGroupNames(from: manager.commands, groupOrder: settings.settings.groupOrder)
    }

    var body: some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: 2) {
                    navRow("全部命令", glyph: "›_", active: isAllActive) {
                        draftState.request {
                            navigation.commandSelection = .all
                            navigation.route = .commands
                        }
                    }

                    HStack {
                        Text("分组")
                            .font(.system(size: 11.5, weight: .semibold))
                            .tracking(0.2)
                            .foregroundColor(InterfaceStyle.muted)
                        Spacer()
                        Button {
                            newGroupDraft = ""
                            showingNewGroup = true
                        } label: {
                            Image(systemName: "plus")
                                .font(.system(size: 10, weight: .semibold))
                                .frame(width: 20, height: 20)
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .foregroundColor(InterfaceStyle.muted)
                        .background(hoveredKey == "new-group" ? InterfaceStyle.subtle : .clear)
                        .cornerRadius(5)
                        .onHover { inside in
                            if inside { hoveredKey = "new-group" } else if hoveredKey == "new-group" { hoveredKey = nil }
                        }
                        .accessibilityLabel("新建分组")
                    }
                    .padding(.horizontal, 9)
                    .padding(.top, 18)
                    .padding(.bottom, 6)

                    ForEach(groups, id: \.self) { group in
                        groupRow(group)
                    }
                    ungroupedRow
                }
                .padding(.horizontal, 10)
                .padding(.top, 12)
                .padding(.bottom, 10)
            }

            VStack(spacing: 2) {
                navRow("执行历史", key: "history", systemImage: "clock", active: navigation.route == .history) {
                    draftState.request { navigation.route = .history }
                }
                navRow("设置", key: "settings", systemImage: "slider.horizontal.3", active: navigation.route == .settings) {
                    draftState.request { navigation.route = .settings }
                }
            }
            .padding(10)
        }
        .background(InterfaceStyle.material)
        .alert("新建分组", isPresented: $showingNewGroup) {
            TextField("分组名称", text: $newGroupDraft)
            Button("取消", role: .cancel) {}
            Button("创建") { createGroup() }
        }
        .alert("重命名分组", isPresented: $showingRename) {
            TextField("分组名称", text: $renameDraft)
            Button("取消", role: .cancel) { renamingGroup = nil }
            Button("重命名") { commitRename() }
        }
        .alert("删除分组？", isPresented: $showingDelete, presenting: pendingDeleteGroup) { group in
            Button("取消", role: .cancel) { pendingDeleteGroup = nil }
            Button("删除分组", role: .destructive) { deleteGroup(group) }
        } message: { group in
            let count = manager.commands.filter { CommandsManager.normalizedGroup($0.group) == group }.count
            Text(count > 0
                 ? "将删除分组「\(group)」，组内 \(count) 条命令会移入「未分组」，不会被删除。"
                 : "将删除空分组「\(group)」。")
        }
        .settingsErrorAlert()
    }

    private var isAllActive: Bool {
        navigation.route == .commands && navigation.commandSelection == .all
    }

    private func navRow(_ title: String, key: String? = nil, systemImage: String? = nil, glyph: String? = nil, active: Bool, action: @escaping () -> Void) -> some View {
        let rowKey = key ?? title
        let hovered = hoveredKey == rowKey
        return Button(action: action) {
            HStack(spacing: 8) {
                if let glyph {
                    Text(glyph)
                        .font(.system(size: 10, weight: .semibold, design: .monospaced))
                        .frame(width: 14)
                } else if let systemImage {
                    Image(systemName: systemImage)
                        .font(.system(size: 11, weight: .medium))
                        .frame(width: 14)
                }
                Text(title).font(.system(size: 12.5, weight: active ? .medium : .regular))
                Spacer()
            }
            .foregroundColor(active ? InterfaceStyle.selectedRowText : (hovered ? InterfaceStyle.selectedText : InterfaceStyle.text))
            .padding(.horizontal, 9)
            .frame(height: 32)
            .background(active ? InterfaceStyle.selection : (hovered ? InterfaceStyle.subtle : .clear))
            .cornerRadius(6)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .onHover { inside in
            if inside { hoveredKey = rowKey } else if hoveredKey == rowKey { hoveredKey = nil }
        }
    }

    private func groupRow(_ group: String) -> some View {
        let active = navigation.route == .commands && navigation.commandSelection == .group(group)
        let hidden = manager.groupVisibility.isGroupHidden(group)
        let rowKey = "group:\(group)"
        let hovered = hoveredKey == rowKey
        return Button {
            draftState.request {
                navigation.commandSelection = .group(group)
                navigation.route = .commands
            }
        } label: {
            groupRowLabel(group, active: active, hidden: hidden, hovered: hovered)
        }
        .buttonStyle(.plain)
        .onHover { inside in
            if inside { hoveredKey = rowKey } else if hoveredKey == rowKey { hoveredKey = nil }
        }
        .contextMenu {
            Button(hidden ? "显示分组" : "隐藏分组") {
                manager.setGroupHidden(group, hidden: !hidden)
            }
            Button("重命名分组") {
                renamingGroup = group
                renameDraft = group
                showingRename = true
            }
            Divider()
            Button("删除分组", role: .destructive) {
                pendingDeleteGroup = group
                showingDelete = true
            }
        }
        .onDrag { NSItemProvider(object: "group:\(group)" as NSString) }
        .onDrop(of: [.text], isTargeted: nil) { providers in
            handleDrop(providers, targetGroup: group)
        }
    }

    private func groupRowLabel(_ title: String, active: Bool, hidden: Bool, hovered: Bool) -> some View {
        HStack(spacing: 6) {
            Text(title)
                .font(.system(size: 12.5, weight: active ? .medium : .regular))
                .lineLimit(1)
                .foregroundColor(hidden ? InterfaceStyle.muted : (active ? InterfaceStyle.selectedRowText : (hovered ? InterfaceStyle.selectedText : InterfaceStyle.text)))
            Spacer(minLength: 0)
            if hidden {
                Image(systemName: "eye.slash")
                    .font(.system(size: 9))
                    .foregroundColor(InterfaceStyle.muted)
            }
        }
        .padding(.horizontal, 8)
        .frame(height: 30)
        .background(active ? InterfaceStyle.selection : (hovered ? InterfaceStyle.subtle : .clear))
        .cornerRadius(6)
        .contentShape(Rectangle())
    }

    private var ungroupedRow: some View {
        let active = navigation.route == .commands && navigation.commandSelection == .ungrouped
        let hidden = manager.groupVisibility.isGroupHidden(nil)
        let rowKey = "ungrouped"
        let hovered = hoveredKey == rowKey
        return Button {
            draftState.request {
                navigation.commandSelection = .ungrouped
                navigation.route = .commands
            }
        } label: {
            groupRowLabel("未分组", active: active, hidden: hidden, hovered: hovered)
        }
        .buttonStyle(.plain)
        .onHover { inside in
            if inside { hoveredKey = rowKey } else if hoveredKey == rowKey { hoveredKey = nil }
        }
        .contextMenu {
            Button(hidden ? "显示未分组" : "隐藏未分组") {
                manager.setGroupHidden(nil, hidden: !hidden)
            }
        }
        .onDrop(of: [.text], isTargeted: nil) { providers in
            handleDrop(providers, targetGroup: nil)
        }
    }

    private func handleDrop(_ providers: [NSItemProvider], targetGroup: String?) -> Bool {
        guard let provider = providers.first else { return false }
        provider.loadObject(ofClass: NSString.self) { object, _ in
            guard let value = object as? String else { return }
            Task { @MainActor in
                if value.hasPrefix("group:") {
                    guard let targetGroup else { return }
                    let source = String(value.dropFirst("group:".count))
                    guard source != targetGroup else { return }
                    _ = manager.moveGroup(source, to: targetGroup)
                } else if value.hasPrefix("command:") {
                    let rawID = String(value.dropFirst("command:".count))
                    guard let id = UUID(uuidString: rawID) else { return }
                    _ = manager.assignCommand(id, toGroup: targetGroup)
                }
            }
        }
        return true
    }

    private func createGroup() {
        let name = newGroupDraft.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !name.isEmpty else { return }
        guard manager.addGroup(name) else { return }
        navigation.commandSelection = .group(name)
        navigation.route = .commands
    }

    private func commitRename() {
        guard let old = renamingGroup else { return }
        let name = renameDraft.trimmingCharacters(in: .whitespacesAndNewlines)
        renamingGroup = nil
        guard !name.isEmpty, name != old else { return }
        guard manager.renameGroup(old, to: name) else { return }
        if navigation.commandSelection == .group(old) {
            navigation.commandSelection = .group(name)
        }
    }

    private func deleteGroup(_ group: String) {
        pendingDeleteGroup = nil
        guard manager.dissolveGroup(group) else { return }
        if navigation.commandSelection == .group(group) {
            navigation.commandSelection = .all
        }
    }
}
