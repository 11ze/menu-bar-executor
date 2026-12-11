// 更新：检查、下载与安装都交给 mygo 的 updater 插件（Sparkle 式的更新窗口），
// 菜单栏「检查更新」与设置分区共用同一套入口。这里只放显示用的版本号、
// 旧偏好的迁移，以及成组可替换的插件入口（测试用）。
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

// 插件的入口集中在这几个变量：测试里替换掉，就不必为了跑一次开关
// 真去读写 updater.json。
var (
	checkForUpdates       = updater.CheckForUpdates
	automaticChecks       = updater.AutomaticChecks
	setAutomaticChecks    = updater.SetAutomaticChecks
	automaticDownloads    = updater.AutomaticDownloads
	setAutomaticDownloads = updater.SetAutomaticDownloads
)

// currentVersion 是打包时写进 app 的版本；go run 与测试里为空，回落成 dev，
// 界面上不至于显示空白。
func currentVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "dev"
}

// migrateUpdatePreferences 把旧版存在 settings.json 里的 autoCheckUpdates 搬进
// 插件的 updater.json，只搬一次。插件自己没有「首次迁移」概念，所以这里记一个
// updatesMigrated 标记，免得每次启动都把旧值盖回去。
func (a *app) migrateUpdatePreferences() {
	if a.settings.UpdatesMigrated {
		return
	}
	if legacy := a.settings.LegacyAutoCheckUpdates(); legacy != nil {
		setAutomaticChecks(*legacy)
	}
	a.settings.UpdatesMigrated = true
	if a.settingsErr != nil {
		// 设置文件解析不了时不写回，保护原文件。
		return
	}
	if err := a.saveSettings(a.settings); err != nil {
		log.Printf("写更新偏好迁移标记失败: %v", err)
	}
}
