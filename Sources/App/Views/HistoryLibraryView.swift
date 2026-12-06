import SwiftUI

struct HistoryLibraryView: View {
    @ObservedObject private var history = ExecutionHistory.shared
    @ObservedObject private var navigation = LibraryNavigationState.shared

    @State private var selectedID: UUID?
    @State private var searchText = ""
    @State private var onlyFailed = false
    @State private var showingClearConfirmation = false
    @State private var copiedOutput = false
    @State private var copiedCommand = false
    @State private var rerunningRecordID: UUID?
    @State private var scrollTargetID: UUID?

    private var records: [ExecutionRecord] {
        history.records.filter {
            (!onlyFailed || !$0.success) && CommandSearchMatcher.matches($0.commandName, query: searchText)
        }
    }

    private var selectedRecord: ExecutionRecord? {
        records.first(where: { $0.id == selectedID }) ?? records.first
    }

    var body: some View {
        HSplitView {
            listColumn
                .frame(minWidth: 300, idealWidth: 340, maxWidth: 400)
            detail
                .frame(minWidth: 380, idealWidth: 500)
        }
        .onAppear { consumeRequestedRecord() }
        .onChange(of: navigation.requestedHistoryRecordID) { consumeRequestedRecord() }
        .onChange(of: selectedRecord?.id) {
            copiedOutput = false
            copiedCommand = false
        }
        .alert("确认清空", isPresented: $showingClearConfirmation) {
            Button("清空", role: .destructive) { history.clearHistory() }
            Button("取消", role: .cancel) {}
        } message: {
            Text("确定要清空所有执行记录吗？")
        }
    }

    private var listColumn: some View {
        VStack(spacing: 0) {
            VStack(alignment: .leading, spacing: 3) {
                HStack {
                    Text("执行历史")
                        .font(.system(size: 15, weight: .semibold))
                    Spacer()
                    Button("清空") { showingClearConfirmation = true }
                        .buttonStyle(.plain)
                        .font(.system(size: 10.5))
                        .foregroundColor(InterfaceStyle.muted)
                        .contentShape(Rectangle())
                        .disabled(history.records.isEmpty)
                }
                Text("最近 100 条 · 自动执行不计入")
                    .font(.system(size: 10))
                    .foregroundColor(InterfaceStyle.muted)
            }
            .padding(.horizontal, 16)
            .padding(.top, 14)
            .frame(height: 56, alignment: .top)

            ToolbarSearchField(placeholder: "搜索命令名称", text: $searchText)
                .padding(.horizontal, 16)
                .padding(.bottom, 8)
                .frame(height: 38)

            HStack(spacing: 6) {
                Toggle("仅失败", isOn: $onlyFailed)
                    .toggleStyle(InterfaceCheckboxToggleStyle())
                    .font(.system(size: 10.5))
                    .foregroundColor(InterfaceStyle.muted)
                Spacer()
            }
            .padding(.horizontal, 16)
            .frame(height: 28)

            if records.isEmpty {
                VStack(spacing: 8) {
                    Text(history.records.isEmpty ? "暂无执行记录" : "没有匹配的记录")
                        .font(.system(size: 13, weight: .medium))
                    if !searchText.isEmpty || onlyFailed {
                        Button("清除筛选") {
                            searchText = ""
                            onlyFailed = false
                        }
                        .buttonStyle(CompactQuietButtonStyle())
                    }
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollViewReader { proxy in
                    ScrollView {
                        LazyVStack(spacing: 0) {
                            ForEach(Array(records.enumerated()), id: \.element.id) { index, record in
                                if index == 0 || dayLabel(record) != dayLabel(records[index - 1]) {
                                    dayHeader(dayLabel(record))
                                }
                                historyRow(record)
                            }
                        }
                    }
                    .onChange(of: scrollTargetID) { _, target in
                        guard let target else { return }
                        DispatchQueue.main.async {
                            proxy.scrollTo(target)
                            scrollTargetID = nil
                        }
                    }
                }
            }
        }
        .background(InterfaceStyle.surface)
    }

    private func dayHeader(_ title: String) -> some View {
        Text(title)
            .font(.system(size: 9.5, weight: .semibold))
            .tracking(0.8)
            .foregroundColor(InterfaceStyle.muted)
            .padding(.horizontal, 16)
            .frame(maxWidth: .infinity, alignment: .leading)
            .frame(height: 24, alignment: .bottomLeading)
    }

    private func historyRow(_ record: ExecutionRecord) -> some View {
        let selected = record.id == selectedRecord?.id
        return Button {
            selectedID = record.id
            copiedOutput = false
            copiedCommand = false
        } label: {
            HStack(spacing: 9) {
                Circle()
                    .fill(record.success ? InterfaceStyle.success : InterfaceStyle.failure)
                    .frame(width: 6, height: 6)
                VStack(alignment: .leading, spacing: 3) {
                    HStack(spacing: 5) {
                        Text(record.commandName)
                            .font(.system(size: 12.5, weight: selected ? .medium : .regular))
                            .foregroundColor(selected ? InterfaceStyle.selectedRowText : InterfaceStyle.text)
                            .lineLimit(1)
                        if !record.success {
                            Text("失败")
                                .font(.system(size: 9))
                                .foregroundColor(InterfaceStyle.failure)
                        }
                    }
                    Text(record.formattedExecutedAt)
                        .font(.system(size: 10, design: .monospaced))
                        .foregroundColor(selected ? InterfaceStyle.selectedRowText : InterfaceStyle.muted)
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16)
            .frame(height: 58)
            .background(selected ? InterfaceStyle.selection : .clear)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .id(record.id)
    }

    @ViewBuilder
    private var detail: some View {
        if let record = selectedRecord {
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    HStack(alignment: .top, spacing: 12) {
                        VStack(alignment: .leading, spacing: 5) {
                            Text(record.commandName)
                                .font(.system(size: 19, weight: .semibold))
                                .textSelection(.enabled)
                            HStack(spacing: 8) {
                                Text(record.success ? "执行成功" : "执行失败")
                                    .foregroundColor(record.success ? InterfaceStyle.success : InterfaceStyle.failure)
                                Text(record.formattedExecutedAt)
                                Text("手动执行")
                            }
                            .font(.system(size: 10.5))
                            .foregroundColor(InterfaceStyle.muted)
                        }
                        Spacer(minLength: 8)
                        Button {
                            rerun(record)
                        } label: {
                            Label(rerunningRecordID == record.id ? "执行中…" : "重新执行", systemImage: "arrow.clockwise")
                        }
                        .font(.system(size: 11))
                        .buttonStyle(InterfaceButtonStyle(height: 28))
                        .disabled(rerunningRecordID != nil)
                        .fixedSize()
                    }

                    sectionLabel("执行内容", copyTitle: copiedCommand ? "已复制" : "复制命令") {
                        NSPasteboard.copyString(record.commandText)
                        copiedCommand = true
                    }
                    Text(record.commandText)
                        .font(.system(size: 11, design: .monospaced))
                        .textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .padding(11)
                        .background(InterfaceStyle.subtle)
                        .overlay(RoundedRectangle(cornerRadius: 7).stroke(InterfaceStyle.line, lineWidth: 1))
                        .cornerRadius(7)

                    sectionLabel("输出结果", copyTitle: copiedOutput ? "已复制" : "复制输出") {
                        NSPasteboard.copyString(record.output ?? "")
                        copiedOutput = true
                    }
                    ScrollView {
                        Text(record.output.flatMap { $0.isEmpty ? nil : $0 } ?? "（无输出）")
                            .font(.system(size: 11, design: .monospaced))
                            .lineSpacing(5)
                            .textSelection(.enabled)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(11)
                    }
                    .frame(maxHeight: 260)
                    .background(InterfaceStyle.subtle)
                    .overlay(RoundedRectangle(cornerRadius: 7).stroke(InterfaceStyle.line, lineWidth: 1))
                    .cornerRadius(7)

                    Text("每条记录最多保存 500 字符输出。")
                        .font(.system(size: 9.5))
                        .foregroundColor(InterfaceStyle.muted)
                        .padding(.top, 6)

                    HStack(spacing: 7) {
                        Text("来源")
                            .font(.system(size: 10))
                            .foregroundColor(InterfaceStyle.muted)
                        let command = ExecutionHistory.resolveCommand(for: record, in: CommandsManager.shared.commands)
                        Button("命令库 · \(command.group ?? "未分组")") {
                            LibraryWindowController.shared.show(route: .commands, commandID: command.id)
                        }
                        .buttonStyle(.plain)
                        .font(.system(size: 10))
                        .foregroundColor(InterfaceStyle.selectedText)
                        .contentShape(Rectangle())
                    }
                    .padding(.top, 18)
                }
                .padding(22)
            }
            .background(InterfaceStyle.surface)
        } else {
            VStack(spacing: 10) {
                Text("执行之后，记录会显示在这里")
                    .font(.system(size: 13, weight: .medium))
                Text("手动执行的命令会记录时间、原文、成败与输出。")
                    .font(.system(size: 11))
                    .foregroundColor(InterfaceStyle.muted)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(InterfaceStyle.surface)
        }
    }

    private func sectionLabel(_ title: String, copyTitle: String, copy: @escaping () -> Void) -> some View {
        HStack {
            Text(title)
                .font(.system(size: 10, weight: .semibold))
                .tracking(0.6)
                .foregroundColor(InterfaceStyle.muted)
            Spacer()
            Button(copyTitle, action: copy)
                .buttonStyle(CompactQuietButtonStyle())
                .font(.system(size: 10))
        }
        .padding(.top, 18)
        .padding(.bottom, 7)
    }

    private static let dayLabelFormatter: DateFormatter = {
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "zh_CN")
        formatter.dateFormat = "M月d日"
        return formatter
    }()

    private func dayLabel(_ record: ExecutionRecord) -> String {
        let calendar = Calendar.current
        if calendar.isDateInToday(record.executedAt) { return "今天" }
        if calendar.isDateInYesterday(record.executedAt) { return "昨天" }
        return Self.dayLabelFormatter.string(from: record.executedAt)
    }

    private func revealRecord(_ record: ExecutionRecord) {
        let next = ExecutionHistory.filtersEnsuringVisibility(
            of: record,
            searchText: searchText,
            onlyFailed: onlyFailed
        )
        searchText = next.searchText
        onlyFailed = next.onlyFailed
        selectedID = record.id
        scrollTargetID = record.id
    }

    private func consumeRequestedRecord() {
        guard let id = navigation.requestedHistoryRecordID else { return }
        navigation.requestedHistoryRecordID = nil
        guard let record = history.records.first(where: { $0.id == id }) else { return }
        revealRecord(record)
    }

    private func rerun(_ record: ExecutionRecord) {
        guard rerunningRecordID == nil else { return }
        rerunningRecordID = record.id
        let command = ExecutionHistory.resolveCommand(for: record, in: CommandsManager.shared.commands)
        CommandExecutor.shared.execute(command: command, mode: .userInitiated) { _ in
            rerunningRecordID = nil
            if let newest = history.records.first {
                revealRecord(newest)
            }
        }
    }
}
