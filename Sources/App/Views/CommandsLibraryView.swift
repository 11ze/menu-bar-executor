import SwiftUI
import UniformTypeIdentifiers

struct CommandsLibraryView: View {
    @ObservedObject private var manager = CommandsManager.shared
    @ObservedObject private var settings = AppSettingsManager.shared
    @ObservedObject private var navigation = LibraryNavigationState.shared
    @ObservedObject private var draftState = LibraryDraftState.shared

    @State private var searchText = ""
    @State private var session = CommandEditorSession.empty
    @State private var pendingAction: PendingAction?
    @State private var showingDiscard = false

    private enum PendingAction {
        case select(UUID)
        case create
    }

    private var sections: [CommandLibrarySection] {
        CommandLibraryModel.sections(
            commands: manager.commands,
            selection: navigation.commandSelection,
            searchText: searchText,
            groupOrder: settings.settings.groupOrder
        )
    }

    private var groups: [String] {
        CommandsManager.managedGroupNames(from: manager.commands, groupOrder: settings.settings.groupOrder)
    }

    private var title: String {
        CommandLibraryModel.title(
            for: navigation.commandSelection,
            isSearching: !searchText.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        )
    }

    private var draftGroupIsHidden: Bool {
        manager.groupVisibility.isGroupHidden(CommandsManager.normalizedGroup(session.draft.group))
    }

    var body: some View {
        HSplitView {
            listColumn
                .frame(minWidth: 300, idealWidth: 360, maxWidth: 440)
            inspector
                .frame(minWidth: 380, idealWidth: 480)
        }
        .onAppear(perform: consumeNavigation)
        .onChange(of: navigation.requestedCommandID) { _ in consumeNavigation() }
        .onChange(of: navigation.newCommandRequested) { _ in consumeNavigation() }
        .onChange(of: navigation.commandSelection) { _ in
            loadFirstCommand()
        }
        .onChange(of: searchText) { _ in
            if !session.isDirty { loadFirstCommand() }
        }
        .onChange(of: session.draft) { _ in
            draftState.setDirty(session.isDirty)
        }
        .alert("放弃未保存的更改？", isPresented: $showingDiscard) {
            Button("取消", role: .cancel) { pendingAction = nil }
            Button("放弃更改", role: .destructive) {
                let action = pendingAction
                pendingAction = nil
                apply(action)
            }
        } message: {
            Text("当前检查器有未保存的修改。")
        }
        .settingsErrorAlert()
    }

    private var listColumn: some View {
        VStack(spacing: 0) {
            HStack(spacing: 8) {
                Text(title)
                    .font(.system(size: 15, weight: .semibold))
                    .lineLimit(1)
                Spacer(minLength: 8)
                Button { startNewCommand() } label: {
                    Image(systemName: "plus")
                        .font(.system(size: 11, weight: .semibold))
                        .frame(width: 26, height: 26)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .foregroundColor(InterfaceStyle.muted)
                .overlay(RoundedRectangle(cornerRadius: 6).stroke(InterfaceStyle.line, lineWidth: 1))
                .accessibilityLabel("添加命令")
            }
            .padding(.horizontal, 16)
            .frame(height: 48)

            ToolbarSearchField(placeholder: "搜索全部命令", text: $searchText)
                .padding(.horizontal, 16)
                .padding(.bottom, 8)
                .frame(height: 38)

            HStack {
                Text("命令")
                Spacer()
                Text("状态")
            }
            .font(.system(size: 9.5, weight: .semibold))
            .tracking(0.8)
            .foregroundColor(InterfaceStyle.muted)
            .padding(.horizontal, 16)
            .frame(height: 20)

            if sections.isEmpty {
                emptyList
            } else {
                ScrollView {
                    LazyVStack(spacing: 0) {
                        ForEach(sections) { section in
                            sectionHeader(section.title)
                            ForEach(section.commands) { command in
                                commandRow(command)
                            }
                        }
                    }
                }
                .background(InterfaceStyle.surface)
            }
        }
        .background(InterfaceStyle.surface)
    }

    private var emptyList: some View {
        VStack(spacing: 10) {
            Text("没有命令")
                .font(.system(size: 13, weight: .medium))
            Text("添加一条命令，或清空搜索。")
                .font(.system(size: 11))
                .foregroundColor(InterfaceStyle.muted)
            Button("添加命令") { startNewCommand() }
                .buttonStyle(InterfaceButtonStyle(height: 30))
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    private func sectionHeader(_ title: String) -> some View {
        Text(title)
            .font(.system(size: 10.5, weight: .semibold))
            .tracking(0.2)
            .foregroundColor(InterfaceStyle.muted)
            .padding(.horizontal, 16)
            .frame(maxWidth: .infinity, alignment: .leading)
            .frame(height: 24)
    }

    private func commandRow(_ command: Command) -> some View {
        let selected = command.id == session.selectedID && !session.isNew
        let hidden = command.hidden || manager.groupVisibility.isGroupHidden(command.group)
        return Button {
            select(command.id)
        } label: {
            HStack(spacing: 10) {
                Text(command.name)
                    .font(.system(size: 13, weight: .medium))
                    .foregroundColor(selected ? InterfaceStyle.selectedRowText : InterfaceStyle.text)
                    .lineLimit(1)
                Spacer(minLength: 8)
                HStack(spacing: 5) {
                    if command.autoExecute {
                        tag("自动", active: true)
                    }
                    if command.directExecution {
                        tag("直接", active: false)
                    }
                    if command.notification {
                        tag("通知", active: false)
                    }
                    if hidden {
                        tag("已隐藏", active: false)
                    }
                }
            }
            .padding(.horizontal, 16)
            .frame(height: 44)
            .background(selected ? InterfaceStyle.selection : .clear)
            .contentShape(Rectangle())
            .opacity(hidden && !selected ? 0.55 : 1)
        }
        .buttonStyle(.plain)
        .onDrag { NSItemProvider(object: "command:\(command.id.uuidString)" as NSString) }
        .onDrop(of: [.text], isTargeted: nil) { providers in
            handleDrop(providers, targetID: command.id)
        }
    }

    private func tag(_ text: String, active: Bool) -> some View {
        Text(text)
            .font(.system(size: 9.5))
            .foregroundColor(active ? InterfaceStyle.selectedText : InterfaceStyle.muted)
            .padding(.horizontal, 5)
            .padding(.vertical, 1)
            .background(InterfaceStyle.subtle)
            .cornerRadius(3)
            .fixedSize()
    }

    @ViewBuilder
    private var inspector: some View {
        if session.showsInspector {
            CommandInspectorView(
                draft: $session.draft,
                original: session.original,
                isNew: session.isNew,
                isDirty: session.isDirty,
                groups: groups,
                groupIsHidden: draftGroupIsHidden,
                onSave: save,
                onCancel: cancel,
                onDelete: delete,
                onDuplicate: duplicate
            )
            .id(session.isNew ? "new-command" : (session.selectedID?.uuidString ?? "empty"))
        } else {
            VStack(spacing: 10) {
                Text("选择一条命令")
                    .font(.system(size: 13, weight: .medium))
                Text("从左边的列表选择命令，或新建一条。")
                    .font(.system(size: 11))
                    .foregroundColor(InterfaceStyle.muted)
                Button("添加命令") { startNewCommand() }
                    .buttonStyle(InterfaceButtonStyle(height: 30))
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(InterfaceStyle.surface)
        }
    }

    private func consumeNavigation() {
        if let id = navigation.requestedCommandID {
            navigation.requestedCommandID = nil
            draftState.request { self.applyRequestedCommand(id) }
            return
        }
        if navigation.newCommandRequested {
            navigation.newCommandRequested = false
            draftState.request { self.applyNewCommand() }
            return
        }
        if !session.showsInspector {
            loadFirstCommand()
        }
    }

    private func applyRequestedCommand(_ id: UUID) {
        guard let command = manager.commands.first(where: { $0.id == id }) else { return }
        session = .existing(command)
        draftState.setDirty(false)
    }

    private func applyNewCommand() {
        session = .newCommand()
        draftState.setDirty(false)
    }

    private func loadFirstCommand() {
        guard !session.isDirty || !draftState.isDirty else { return }
        guard let first = sections.first?.commands.first else {
            session = .empty
            draftState.setDirty(false)
            return
        }
        select(first.id)
    }

    private func select(_ id: UUID, discardingChanges: Bool = false) {
        guard id != session.selectedID || session.isNew else { return }
        if !discardingChanges && session.isDirty && draftState.isDirty {
            pendingAction = .select(id)
            showingDiscard = true
            return
        }
        guard let command = manager.commands.first(where: { $0.id == id }) else { return }
        session = .existing(command)
        draftState.setDirty(false)
    }

    private func startNewCommand(discardingChanges: Bool = false) {
        if !discardingChanges && session.isDirty && draftState.isDirty {
            pendingAction = .create
            showingDiscard = true
            return
        }
        session = .newCommand()
        draftState.setDirty(false)
    }

    private func apply(_ action: PendingAction?) {
        switch action {
        case .select(let id):
            select(id, discardingChanges: true)
        case .create:
            startNewCommand(discardingChanges: true)
        case .none:
            break
        }
    }

    private func save() {
        guard session.draft.canSave else { return }
        let command = session.draft.makeCommand()
        guard manager.upsert(command) else { return }
        session = .existing(command)
        draftState.setDirty(false)
    }

    private func cancel() {
        if session.isNew {
            session = .empty
        } else if let original = session.original {
            session.draft = CommandDraft(command: original)
        }
        draftState.setDirty(false)
    }

    private func delete() {
        guard let original = session.original, manager.deleteCommand(id: original.id) else { return }
        session = .empty
        draftState.setDirty(false)
        loadFirstCommand()
    }

    private func duplicate() {
        guard let original = session.original, let copy = manager.duplicateCommand(id: original.id) else { return }
        select(copy.id, discardingChanges: true)
    }

    private func handleDrop(_ providers: [NSItemProvider], targetID: UUID) -> Bool {
        guard let provider = providers.first else { return false }
        provider.loadObject(ofClass: NSString.self) { object, _ in
            guard let value = object as? String, value.hasPrefix("command:") else { return }
            let raw = String(value.dropFirst("command:".count))
            guard let sourceID = UUID(uuidString: raw) else { return }
            Task { @MainActor in
                _ = manager.moveCommand(sourceID, to: targetID)
            }
        }
        return true
    }
}
