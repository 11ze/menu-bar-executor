import Foundation

/// 执行模式：决定这次执行是否计入执行历史、是否发系统通知
enum ExecutionMode {
    /// 用户主动触发（Enter / ⌘N）
    case userInitiated
    /// ⚡ 打开面板时自动执行，结果只内联显示在面板
    case auto
}

/// 一次命令运行的结局
enum ExecutionResult {
    /// 命令正常结束（退出码 0）
    case success(String?)
    /// 命令运行了但以非零退出码结束
    case exitedAbnormally(code: Int32, output: String?)
    /// 无法正常完成：超时或启动失败
    case failed(AppError)
}

/// 执行副作用 seam：CommandExecutor 只依赖这两个窄接口，
/// 生产侧接 ExecutionHistory / NotificationManager，测试侧接内存假件
@MainActor
protocol ExecutionHistoryRecording: AnyObject {
    func addRecord(_ record: ExecutionRecord)
}

@MainActor
protocol ExecutionNotifying: AnyObject {
    func showSuccess(commandName: String, output: String?, recordID: UUID?)
    func showFailure(commandName: String, error: String, output: String?, recordID: UUID?)
}

extension ExecutionNotifying {
    func showSuccess(commandName: String, output: String?) {
        showSuccess(commandName: commandName, output: output, recordID: nil)
    }

    func showFailure(commandName: String, error: String, output: String?) {
        showFailure(commandName: commandName, error: error, output: output, recordID: nil)
    }
}

extension ExecutionHistory: ExecutionHistoryRecording {}
extension NotificationManager: ExecutionNotifying {}

@MainActor
final class CommandExecutor {
    static let shared = CommandExecutor()

    private let defaultTimeout: TimeInterval = 30
    private let history: ExecutionHistoryRecording
    private let notifier: ExecutionNotifying

    init(
        history: ExecutionHistoryRecording? = nil,
        notifier: ExecutionNotifying? = nil
    ) {
        self.history = history ?? ExecutionHistory.shared
        self.notifier = notifier ?? NotificationManager.shared
    }

    /// 副作用决策：是否落账执行历史、是否发系统通知
    nonisolated static func sideEffects(command: Command, mode: ExecutionMode) -> (record: Bool, notify: Bool) {
        switch mode {
        case .userInitiated:
            return (true, command.notification)
        case .auto:
            return (false, false)
        }
    }

    /// 异步预热 login shell 环境快照，避免用户首次触发直接执行命令时承担一次性启动开销
    nonisolated static func prewarmLoginEnvironment() {
        DispatchQueue.global(qos: .utility).async {
            _ = ProcessRunner.loginEnvironment()
        }
    }

    /// 启动参数决策：默认加载完整 shell 配置（~/.zshrc + ~/.zprofile），
    /// 保证终端里能跑的命令（含 zshrc 函数、alias、export）这里也能跑；
    /// 直接执行跳过 ~/.zshrc 换取 10ms 级启动，但保留 login（-l）——
    /// /etc/zprofile 的 path_helper 会重建 PATH，否则登录项自启的 App 只继承
    /// launchd 的系统默认 PATH，/usr/local/bin 等路径下的命令全部找不到
    nonisolated static func launchArguments(for command: Command) -> [String] {
        command.directExecution ? ["-l", "-c", command.command] : ["-i", "-l", "-c", command.command]
    }

    nonisolated private static let shellMetaBytes: Set<UInt8> = Set("|&;<>()$`\"'\\*?[]~#=%!\n\r".utf8)
    nonisolated private static let shellBuiltins: Set<String> = [
        "cd", "export", "unset", "alias", "unalias", "source", ".", "eval", "exec", "exit",
        "return", "set", "setopt", "shift", "trap", "umask", "wait", "jobs", "bg", "fg",
        "kill", "echo", "printf", "test", "[", "read", "type", "which", "command", "builtin",
        "local", "typeset", "declare", "readonly", "pushd", "popd", "dirs", "hash", "ulimit",
        "time", "true", "false"
    ]

    /// 直接执行快路径：对不含 shell 元字符与内置命令的纯可执行调用，直接通过缓存的 login PATH
    /// 启动目标进程（省去 fork `/bin/zsh` 与 `/etc/zprofile` 开销）；含 shell 语法时退回 `zsh -f -c` + 缓存环境。
    nonisolated static func directExecPlan(
        for rawCommand: String,
        environment: [String: String]
    ) -> (executableURL: URL, arguments: [String])? {
        guard !rawCommand.utf8.contains(where: { shellMetaBytes.contains($0) }) else { return nil }
        let parts = rawCommand.split(whereSeparator: { $0 == " " || $0 == "\t" }).map(String.init)
        guard let first = parts.first, !first.isEmpty, !shellBuiltins.contains(first) else { return nil }
        guard let executableURL = ProcessRunner.resolveExecutable(first, in: environment) else { return nil }
        return (executableURL, Array(parts.dropFirst()))
    }

    @discardableResult
    func execute(
        command: Command,
        mode: ExecutionMode = .userInitiated,
        timeout customTimeout: TimeInterval? = nil,
        completion: (@MainActor (ExecutionResult) -> Void)? = nil
    ) -> ProcessHandle {
        let workingDirectory = command.workingDirectory.map {
            URL(fileURLWithPath: NSString(string: $0).expandingTildeInPath)
        }
        let timeout = customTimeout ?? defaultTimeout

        if command.directExecution {
            let env = ProcessRunner.loginEnvironment()
            if let plan = Self.directExecPlan(for: command.command, environment: env) {
                return ProcessRunner.run(
                    executableURL: plan.executableURL,
                    arguments: plan.arguments,
                    workingDirectory: workingDirectory,
                    environment: env,
                    timeout: timeout
                ) { result in
                    self.finish(command: command, mode: mode, result: result, completion: completion)
                }
            }
            return ProcessRunner.run(
                executableURL: URL(fileURLWithPath: "/bin/zsh"),
                arguments: ["-f", "-c", command.command],
                workingDirectory: workingDirectory,
                environment: env,
                timeout: timeout
            ) { result in
                self.finish(command: command, mode: mode, result: result, completion: completion)
            }
        }

        return ProcessRunner.run(
            executableURL: URL(fileURLWithPath: "/bin/zsh"),
            arguments: Self.launchArguments(for: command),
            workingDirectory: workingDirectory,
            timeout: timeout
        ) { result in
            self.finish(command: command, mode: mode, result: result, completion: completion)
        }
    }

    /// 回调与副作用统一出口（主线程）
    private func finish(
        command: Command,
        mode: ExecutionMode,
        result: ExecutionResult,
        completion: (@MainActor (ExecutionResult) -> Void)?
    ) {
        let effects = Self.sideEffects(command: command, mode: mode)
        var recordedID: UUID?

        if effects.record {
            let record = ExecutionRecord(command: command, success: isSuccessful(result), output: historyOutput(result))
            recordedID = record.id
            history.addRecord(record)
        }

        if effects.notify {
            switch result {
            case .success(let output):
                notifier.showSuccess(commandName: command.name, output: output, recordID: recordedID)
            case .exitedAbnormally(let code, let output):
                notifier.showFailure(
                    commandName: command.name, error: "退出码 \(code)", output: output, recordID: recordedID
                )
            case .failed(let error):
                notifier.showFailure(
                    commandName: command.name, error: error.localizedDescription, output: nil, recordID: recordedID
                )
            }
        }

        completion?(result)
    }

    private func isSuccessful(_ result: ExecutionResult) -> Bool {
        if case .success = result { return true }
        return false
    }

    /// 落账输出：成功与非零退出用命令输出，无法正常完成用错误消息
    private func historyOutput(_ result: ExecutionResult) -> String? {
        switch result {
        case .success(let output), .exitedAbnormally(_, let output):
            return output
        case .failed(let error):
            return error.localizedDescription
        }
    }
}
