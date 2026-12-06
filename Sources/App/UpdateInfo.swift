import Foundation

/// 版本更新信息
struct UpdateInfo {
    /// 当前版本号
    let currentVersion: String

    /// 最新版本号
    let latestVersion: String

    /// GitHub Release 页面链接
    let releaseURL: URL

    /// 更新说明
    let releaseNotes: String?

    /// 是否有新版本
    var hasUpdate: Bool {
        Self.compareVersions(currentVersion, latestVersion) == .orderedAscending
    }
}

// MARK: - 版本比较

extension UpdateInfo {
    /// 比较两个 SemVer 版本号（含预发布后缀单调性）
    /// - Returns: .orderedAscending 如果 v1 < v2
    static func compareVersions(_ v1: String, _ v2: String) -> ComparisonResult {
        let p1 = parseComponents(v1)
        let p2 = parseComponents(v2)

        for (a, b) in [(p1.major, p2.major), (p1.minor, p2.minor), (p1.patch, p2.patch)] where a != b {
            return a < b ? .orderedAscending : .orderedDescending
        }

        switch (p1.prerelease, p2.prerelease) {
        case (nil, nil): return .orderedSame
        case (nil, .some): return .orderedDescending
        case (.some, nil): return .orderedAscending
        case let (pre1?, pre2?):
            let ids1 = pre1.split(separator: ".")
            let ids2 = pre2.split(separator: ".")
            for (s1, s2) in zip(ids1, ids2) where s1 != s2 {
                switch (Int(s1), Int(s2)) {
                case let (n1?, n2?): return n1 < n2 ? .orderedAscending : .orderedDescending
                case (.some, nil): return .orderedAscending
                case (nil, .some): return .orderedDescending
                case (nil, nil): return s1 < s2 ? .orderedAscending : .orderedDescending
                }
            }
            if ids1.count != ids2.count {
                return ids1.count < ids2.count ? .orderedAscending : .orderedDescending
            }
            return .orderedSame
        }
    }

    /// 解析 SemVer 版本号
    /// - Parameter version: 版本字符串，如 "1.2.3"、"v1.2.3" 或 "1.2.3-beta.1"
    /// - Returns: (major, minor, patch) 元组
    static func parseVersion(_ version: String) -> (major: Int, minor: Int, patch: Int) {
        let parsed = parseComponents(version)
        return (parsed.major, parsed.minor, parsed.patch)
    }

    private static func parseComponents(_ version: String) -> (major: Int, minor: Int, patch: Int, prerelease: String?) {
        let withoutBuild = version.cleanVersionString.split(separator: "+", maxSplits: 1).first ?? ""
        let dashSplit = withoutBuild.split(separator: "-", maxSplits: 1)
        let core = dashSplit.first ?? ""
        let prerelease = dashSplit.count > 1 ? String(dashSplit[1]) : nil
        let parts = core.split(separator: ".").map { Int($0) ?? 0 }
        return (
            parts.count > 0 ? parts[0] : 0,
            parts.count > 1 ? parts[1] : 0,
            parts.count > 2 ? parts[2] : 0,
            prerelease
        )
    }
}