import AppKit
import SwiftUI

struct CommandInspectorView: View {
    @Binding var draft: CommandDraft
    let original: Command?
    let isNew: Bool
    let isDirty: Bool
    let groups: [String]
    let groupIsHidden: Bool
    let onSave: () -> Void
    let onCancel: () -> Void
    let onDelete: () -> Void
    let onDuplicate: () -> Void

    @State private var showingDryRun = false
    @State private var showingDelete = false

    private var title: String {
        draft.name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
            ? (isNew ? "新建命令" : "编辑命令")
            : draft.name
    }

    private var autoPauseMessage: String? {
        guard draft.autoExecute, draft.hidden || groupIsHidden else { return nil }
        let group = CommandsManager.normalizedGroup(draft.group)
        if draft.hidden && groupIsHidden {
            return "当前命令及所属\(group.map { "分组「\($0)」" } ?? "未分组")均已隐藏，恢复显示后才会自动执行。"
        }
        if draft.hidden {
            return "当前命令已设为隐藏，恢复显示后才会自动执行。"
        }
        return "所属\(group.map { "分组「\($0)」" } ?? "未分组")当前已隐藏，恢复显示后才会自动执行。"
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 8) {
                Text(title)
                    .font(.system(size: 19, weight: .semibold))
                    .lineLimit(1)
                if isDirty {
                    Text("编辑中")
                        .font(.system(size: 9.5, weight: .medium))
                        .foregroundColor(InterfaceStyle.selectedRowText)
                        .padding(.horizontal, 5)
                        .padding(.vertical, 1)
                        .background(InterfaceStyle.selection)
                        .cornerRadius(4)
                }
                Spacer(minLength: 8)
                if original != nil {
                    Menu {
                        Button("删除命令", role: .destructive) { showingDelete = true }
                    } label: {
                        Image(systemName: "ellipsis")
                            .font(.system(size: 12, weight: .medium))
                            .foregroundColor(InterfaceStyle.muted)
                            .frame(width: 26, height: 22)
                            .contentShape(Rectangle())
                    }
                    .menuStyle(.borderlessButton)
                    .fixedSize()
                    .accessibilityLabel("更多操作")
                }
            }
            .padding(.horizontal, 22)
            .frame(height: 52)
            .background(InterfaceStyle.material)

            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    field("命令名称") {
                        InterfaceTextField(placeholder: "例如：启动 Docker 服务", text: $draft.name, autoFocus: isNew)
                    }

                    field("命令内容") {
                        InterfaceTextEditor(
                            text: $draft.commandText,
                            height: 86,
                            onCommandReturn: onSave
                        )
                    }

                    HStack(alignment: .top, spacing: 12) {
                        field("分组") {
                            CommandGroupField(text: $draft.group, groups: groups)
                        }
                        .frame(width: 170)

                        field("工作目录") {
                            HStack(spacing: 6) {
                                InterfaceTextField(placeholder: "默认工作目录", text: $draft.workingDirectory)
                                Button("选择…") { chooseDirectory() }
                                    .buttonStyle(CompactQuietButtonStyle())
                            }
                            Text("支持 ~，留空使用默认目录。")
                                .font(.system(size: 10)).foregroundColor(InterfaceStyle.muted)
                                .frame(minHeight: 16, alignment: .leading)
                        }
                    }

                    option("打开面板时自动执行", detail: "每次打开都会运行", isOn: $draft.autoExecute)
                    option("直接执行", detail: "跳过 ~/.zshrc", isOn: $draft.directExecution)
                    option("手动执行完成后通知", isOn: $draft.notification)
                    option("在命令面板中隐藏", detail: "自动执行同时暂停", isOn: $draft.hidden)

                    if let autoPauseMessage {
                        HStack(alignment: .top, spacing: 6) {
                            Image(systemName: "eye.slash")
                                .font(.system(size: 10))
                                .foregroundColor(InterfaceStyle.muted)
                                .padding(.top, 2)
                            Text("自动执行暂不生效：\(autoPauseMessage)")
                                .font(.system(size: 11))
                                .foregroundColor(InterfaceStyle.muted)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                        .padding(.horizontal, 10)
                        .padding(.vertical, 8)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(InterfaceStyle.subtle)
                        .overlay(RoundedRectangle(cornerRadius: 7).stroke(InterfaceStyle.line, lineWidth: 1))
                        .cornerRadius(7)
                        .padding(.top, 8)
                    } else {
                        Text(draft.autoExecute
                             ? "自动执行每次打开都会运行，不计入历史、不通知。"
                             : "命令超过 30 秒会终止。")
                            .font(.system(size: 10)).foregroundColor(InterfaceStyle.muted)
                            .padding(.top, 8)
                    }
                }
                .padding(.horizontal, 22)
                .padding(.vertical, 16)
            }
            .background(InterfaceStyle.material)

            HStack(spacing: 6) {
                Button {
                    showingDryRun = true
                } label: {
                    Label("试跑", systemImage: "play.fill")
                }
                .buttonStyle(CompactQuietButtonStyle())
                .disabled(!draft.canSave)
                .popover(isPresented: $showingDryRun, arrowEdge: .top) {
                    CommandDryRunPopover(command: draft.makeCommand(notification: false, autoExecute: false)) {
                        showingDryRun = false
                    }
                }

                Button("复制副本") { onDuplicate() }
                    .buttonStyle(CompactQuietButtonStyle())
                    .disabled(original == nil)

                Spacer()

                Button("取消") { onCancel() }
                    .buttonStyle(InterfaceButtonStyle(height: 28))
                Button("保存更改") { onSave() }
                    .buttonStyle(InterfaceButtonStyle(prominent: true, height: 28))
                    .disabled(!draft.canSave)
            }
            .font(.system(size: 11))
            .padding(.horizontal, 20)
            .frame(height: 52)
            .background(InterfaceStyle.chrome)
        }
        .alert("删除命令？", isPresented: $showingDelete) {
            Button("取消", role: .cancel) {}
            Button("删除命令", role: .destructive) { onDelete() }
        } message: {
            Text("将删除「\(original?.name ?? title)」。此操作无法撤销。")
        }
    }

    private func field<Content: View>(_ title: String, @ViewBuilder content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title)
                .font(.system(size: 10.5, weight: .medium))
                .frame(minHeight: 15, alignment: .leading)
            content()
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.bottom, 12)
    }

    private func option(_ title: String, detail: String = "", isOn: Binding<Bool>) -> some View {
        HStack(spacing: 12) {
            HStack(spacing: 4) {
                Text(title).font(.system(size: 11.5))
                if !detail.isEmpty {
                    Text(detail)
                        .font(.system(size: 9.5))
                        .foregroundColor(InterfaceStyle.muted)
                        .lineLimit(1)
                }
            }
            Spacer(minLength: 8)
            Toggle("", isOn: isOn)
                .toggleStyle(.switch)
                .controlSize(.mini)
                .labelsHidden()
        }
        .frame(height: 30)
    }

    private func chooseDirectory() {
        let panel = NSOpenPanel()
        panel.title = "选择工作目录"
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = false
        if !draft.workingDirectory.isEmpty {
            panel.directoryURL = URL(fileURLWithPath: (draft.workingDirectory as NSString).expandingTildeInPath)
        }
        if panel.runModal() == .OK, let url = panel.url {
            draft.workingDirectory = url.path
        }
    }
}
