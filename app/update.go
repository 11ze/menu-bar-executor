// 更新检查：网络请求、自动检查调度与版本比较的共享入口。
//
// 旧实现：Sources/App/UpdateManager.swift、Sources/App/UpdateInfo.swift。
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/egoist/mygo"

	"menubar-executor/internal/update"
)

const (
	updaterRepo = "11ze/menu-bar-executor"
	appVersion  = "1.11.0"

	updateRequestTimeout = 15 * time.Second
	minCheckInterval     = 24 * time.Hour
)

// errRateLimited 对应旧版 UpdateError.apiRateLimited。
var errRateLimited = errors.New("GitHub API 限流，请稍后再试")

type releaseInfo struct {
	Tag  string
	URL  string
	Body string
}

// fetchLatestRelease 请求 GitHub 最新 release；15s 超时，403 视为限流。
func fetchLatestRelease() (releaseInfo, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/repos/"+updaterRepo+"/releases/latest", nil)
	if err != nil {
		return releaseInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", appName)
	client := &http.Client{Timeout: updateRequestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return releaseInfo{}, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden:
		return releaseInfo{}, errRateLimited
	case http.StatusNotFound:
		return releaseInfo{}, errors.New("没有找到 release")
	default:
		return releaseInfo{}, fmt.Errorf("GitHub 返回 %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return releaseInfo{}, err
	}
	var release struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
	}
	if err := json.Unmarshal(body, &release); err != nil {
		return releaseInfo{}, err
	}
	if release.TagName == "" {
		return releaseInfo{}, errors.New("release 缺少 tag_name")
	}
	return releaseInfo{Tag: update.Clean(release.TagName), URL: release.HTMLURL, Body: release.Body}, nil
}

// updateAvailable 判断 latest 是否高于当前版本。
func updateAvailable(latest string) bool {
	return update.Compare(latest, appVersion) > 0
}

// touchUpdateCheck 记录成功检查时间（旧版只在成功时 touch）。
func (a *app) touchUpdateCheck() {
	now := time.Now()
	a.settings.LastUpdateCheckDate = &now
	if a.settingsErr != nil {
		return
	}
	if err := a.saveSettings(a.settings); err != nil {
		log.Printf("写检查时间失败: %v", err)
	}
}

// autoCheckUpdates 复制旧版 performAutoCheck：启动 2s 后检查一次，
// 距上次成功检查不足 24h 则跳过；有新版且未被跳过时发通知，点击打开下载页。
func (a *app) autoCheckUpdates() {
	go func() {
		time.Sleep(2 * time.Second)
		// a.settings 归 UI 线程所有：先取快照，再做网络请求，结果回主线程落地。
		var enabled bool
		a.onMain(func() {
			enabled = a.settings.AutoCheckUpdates
			if last := a.settings.LastUpdateCheckDate; last != nil && time.Since(*last) < minCheckInterval {
				enabled = false
			}
		})
		if !enabled {
			return
		}
		release, err := fetchLatestRelease()
		if err != nil {
			log.Printf("自动检查更新失败: %v", err)
			return
		}
		var want bool
		// touchUpdateCheck 会改 a.settings 并写盘，同样只能在 UI 线程做。
		a.onMain(func() {
			a.touchUpdateCheck()
			skipped := a.settings.SkippedVersion != nil && *a.settings.SkippedVersion == release.Tag
			want = updateAvailable(release.Tag) && !skipped
		})
		if !want {
			return
		}
		a.notifyUpdate(release)
	}()
}

// notifyUpdate 发「发现新版本」通知；点击通知由 OnNotificationClick 打开下载页。
func (a *app) notifyUpdate(release releaseInfo) {
	if !mygo.NotificationsSupported() || release.URL == "" {
		return
	}
	mygo.NewNotification(mygo.NotificationOptions{
		ID:       "update:" + release.URL,
		Title:    appName,
		Subtitle: "发现新版本 " + release.Tag,
		Body:     "当前 " + appVersion + "，点击打开下载页",
	}).Show()
}
