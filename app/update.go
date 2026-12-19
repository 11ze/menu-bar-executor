package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"menubar-executor/internal/config"
)

func bindDefaultUpdater(d *sysDeps) {
	d.checkForUpdates = updater.CheckForUpdates
	d.automaticChecks = updater.AutomaticChecks
	d.setAutomaticChecks = updater.SetAutomaticChecks
	d.automaticDownloads = updater.AutomaticDownloads
	d.setAutomaticDownloads = updater.SetAutomaticDownloads
}

func currentVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "dev"
}

// updater 插件没有「首次迁移」概念，必须记 updatesMigrated 防止每次启动把旧值盖回用户新选择。
func (a *app) migrateUpdatePreferences() {
	cur := a.store.Current()
	if cur.UpdatesMigrated {
		return
	}
	if legacy := cur.LegacyAutoCheckUpdates(); legacy != nil {
		a.sys.setAutomaticChecks(*legacy)
	}
	if _, err := a.updateSettings(func(st *config.Settings) {
		st.UpdatesMigrated = true
	}); err != nil {
		log.Printf("写更新偏好迁移标记失败: %v", err)
	}
}
