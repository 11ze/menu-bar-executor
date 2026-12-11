// 执行历史：已并入命令库窗口的「执行历史」分区（P60），这里只保留入口与格式化工具。
package main

import (
	"time"

	"menubar-executor/internal/history"
)

func (a *app) openHistory() {
	a.openSettingsSection("history")
}

// openHistoryRecord 打开历史分区并选中那条记录：点执行通知进来时，
// 只打开分区会停在空白详情上，用户还得自己在列表里找。
func (a *app) openHistoryRecord(recordID string) {
	a.openSettingsSection("history")
	if a.settingsUI != nil {
		a.settingsUI.selectHistoryRecord(recordID)
	}
}

func recordsEqual(x, y []history.Record) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// formatExecutedAt 把 ISO8601 UTC 执行时间转成紧凑中文时间：今天/昨天显示到秒，
// 同年显示月日时分，跨年补年份（与被删的 Swift ExecutionHistory 一致）。
// 解析失败时原样返回，旧记录被手改过也不能显示空白。
func formatExecutedAt(v string) string {
	return formatExecutedAtAt(v, time.Now())
}

func formatExecutedAtAt(v string, now time.Time) string {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return v
	}
	t, now = t.Local(), now.Local()
	y, m, d := t.Date()
	ny, nm, nd := now.Date()
	if y == ny && m == nm && d == nd {
		return "今天 " + t.Format("15:04:05")
	}
	if yy, ym, yd := now.AddDate(0, 0, -1).Date(); y == yy && m == ym && d == yd {
		return "昨天 " + t.Format("15:04:05")
	}
	if y == ny {
		return t.Format("1月2日 15:04")
	}
	return t.Format("2006年1月2日 15:04")
}
