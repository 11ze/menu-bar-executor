package main

// 工具链与文档的一致性检查。把「文档里写死的版本号 / 路径 / 链接」变成测试。
//
// 这三类信息以前散在 AGENTS.md、README.md、app/README.md 里各写一遍，改一处忘一处
// 就会给出错指令，升级 mygo 时最容易踩。现在文档只留指针，数字由这里的测试盯着。

import (
	"encoding/binary"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// repoRoot 是仓库根。测试的工作目录是 app/。
const repoRoot = ".."

// skipDirs 是不参与扫描的目录：版本库、构建产物、依赖。
var skipDirs = map[string]bool{
	".git":         true,
	".artideck":    true,
	"dist":         true,
	"node_modules": true,
	"Release":      true, // 里面是打好包的历史 .app
}

// repoFiles 返回相对仓库根的文本文件名（.md/.sh/.yml/.yaml/.json/go.mod）。
func repoFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDirs[d.Name()] || strings.HasSuffix(d.Name(), ".app") {
				return fs.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".md", ".sh", ".yml", ".yaml", ".json":
		case "":
			if filepath.Base(path) != "go.mod" {
				return nil
			}
		default:
			return nil
		}
		rel, relErr := filepath.Rel(repoRoot, path)
		if relErr != nil {
			return relErr
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("扫描仓库失败：%v", err)
	}
	if len(files) == 0 {
		t.Fatal("一个文件都没扫到，检查的路径是不是错了")
	}
	return files
}

// readRepo 读仓库内文件（path 相对仓库根）。
func readRepo(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot, path))
	if err != nil {
		t.Fatalf("读 %s 失败：%v", path, err)
	}
	return string(raw)
}

// goModRequire 取 go.mod 里某个模块的版本。
func goModRequire(t *testing.T, mod string) string {
	t.Helper()
	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(mod) + `\s+(v\S+)`)
	m := re.FindStringSubmatch(readRepo(t, "app/go.mod"))
	if m == nil {
		t.Fatalf("go.mod 里没有 %s", mod)
	}
	return strings.TrimPrefix(m[1], "v")
}

// TestMygoVersionConsistent 保证所有出现 mygo 版本号的地方都与 go.mod 一致。
// 升级 mygo 只改 go.mod 不够，脚本、workflow、文档里的 install 命令都得跟。
func TestMygoVersionConsistent(t *testing.T) {
	want := goModRequire(t, "github.com/egoist/mygo")
	patterns := []*regexp.Regexp{
		// 版本号只吃 [0-9A-Za-z.+-]，否则会把紧跟的中文也吞进匹配。
		regexp.MustCompile(`mygo/cmd/mygo@v?([0-9][0-9A-Za-z.+-]*)`),
		regexp.MustCompile(`egoist/mygo\s+v?([0-9][0-9A-Za-z.+-]*)`),
	}
	checked := 0
	for _, path := range repoFiles(t) {
		text := readRepo(t, path)
		for _, re := range patterns {
			for _, m := range re.FindAllStringSubmatch(text, -1) {
				checked++
				got := strings.TrimSuffix(strings.TrimPrefix(m[1], "v"), ".")
				if got != want {
					t.Errorf("%s 写的是 mygo %s，go.mod 里是 %s", path, got, want)
				}
			}
		}
	}
	if checked < 3 {
		t.Fatalf("只找到 %d 处 mygo 版本号，扫描规则大概失效了", checked)
	}
}

// TestGoVersionConsistent 保证文档里的 Go 版本与 go.mod 的 go 指令一致。
func TestGoVersionConsistent(t *testing.T) {
	m := regexp.MustCompile(`(?m)^go\s+(\d+\.\d+(?:\.\d+)?)$`).FindStringSubmatch(readRepo(t, "app/go.mod"))
	if m == nil {
		t.Fatal("go.mod 里没有 go 指令")
	}
	want := m[1]
	re := regexp.MustCompile(`Go\s+(\d+\.\d+\.\d+)`)
	checked := 0
	for _, path := range repoFiles(t) {
		if filepath.Ext(path) != ".md" {
			continue
		}
		for _, hit := range re.FindAllStringSubmatch(readRepo(t, path), -1) {
			checked++
			if hit[1] != want {
				rel, _ := filepath.Rel(repoRoot, path)
				t.Errorf("%s 写的是 Go %s，go.mod 里是 %s", filepath.ToSlash(rel), hit[1], want)
			}
		}
	}
	if checked == 0 {
		t.Log("文档里没有写具体 Go 版本（推荐这样，数字只在 go.mod 里）")
	}
}

// pngSize 读 PNG 的宽高（只看 IHDR，不引第三方包）。
func pngSize(t *testing.T, path string) (int, int) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s 失败：%v", path, err)
	}
	if len(raw) < 24 || string(raw[1:4]) != "PNG" {
		t.Fatalf("%s 不是 PNG", path)
	}
	return int(binary.BigEndian.Uint32(raw[16:20])), int(binary.BigEndian.Uint32(raw[20:24]))
}

// TestIconMasterMatchesBundle 保证 app/resources/icon.png 与 assets/icons/AppIcon.png
// 是同一张 1024×1024 的图。构建用的是前者，后者是留档母版，换图标要一起换。
func TestIconMasterMatchesBundle(t *testing.T) {
	bundle := filepath.Join(repoRoot, "app", "resources", "icon.png")
	master := filepath.Join(repoRoot, "assets", "icons", "AppIcon.png")

	gotW, gotH := pngSize(t, bundle)
	if gotW != 1024 || gotH != 1024 {
		t.Errorf("app/resources/icon.png 是 %d×%d，mygo 要 1024×1024", gotW, gotH)
	}
	if w, h := pngSize(t, master); w != gotW || h != gotH {
		t.Errorf("assets/icons/AppIcon.png 是 %d×%d，与构建用的 %d×%d 不一致", w, h, gotW, gotH)
	}
	a, err := os.ReadFile(bundle)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(master)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Error("assets/icons/AppIcon.png 与 app/resources/icon.png 内容不同；换图标时两张一起换")
	}
}

// TestMarkdownLinksResolve 保证文档里的相对链接与图片都指向真实存在的文件。
func TestMarkdownLinksResolve(t *testing.T) {
	linkRe := regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
	for _, path := range repoFiles(t) {
		if filepath.Ext(path) != ".md" {
			continue
		}
		dir := filepath.Join(repoRoot, filepath.Dir(path))
		for _, m := range linkRe.FindAllStringSubmatch(readRepo(t, path), -1) {
			target := m[1]
			if strings.HasPrefix(target, "http") || strings.HasPrefix(target, "mailto:") ||
				strings.HasPrefix(target, "#") || strings.HasPrefix(target, "/") {
				continue
			}
			if i := strings.IndexAny(target, "#?"); i >= 0 {
				target = target[:i]
			}
			if target == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, target)); err != nil {
				t.Errorf("%s 里的链接 %q 指向不存在的文件", filepath.ToSlash(path), m[1])
			}
		}
	}
}

// TestCheckScriptIsSingleEntry 保证文档只指向一个校验入口，且 CI 跑的是同一个脚本。
// 文档写 gofmt/vet/test 三步就会和 CI 漂移。
func TestCheckScriptIsSingleEntry(t *testing.T) {
	if _, err := os.Stat(filepath.Join(repoRoot, "scripts", "check.sh")); err != nil {
		t.Fatalf("scripts/check.sh 不存在：%v", err)
	}
	ci := readRepo(t, filepath.Join(".github", "workflows", "ci.yml"))
	if !strings.Contains(ci, "scripts/check.sh") {
		t.Error("ci.yml 没有调用 scripts/check.sh，本地与 CI 会漂移")
	}
	if strings.Contains(ci, "go vet ./...") || strings.Contains(ci, "go test ./...") {
		t.Error("ci.yml 里又手写了一遍 vet/test，改成只调 scripts/check.sh")
	}
}

// TestShellVarsBeforeCJKUseBraces 拦住 $var 紧跟全角字符的写法。
// macOS 自带的 bash 3.2 在 UTF-8 locale 下会把全角字符的首字节并进变量名，
// "$arch（" 于是成了未定义变量，脚本以 127 退出。本地 shell 常是 C locale，
// 看不出这个错，CI 上必炸。
func TestShellVarsBeforeCJKUseBraces(t *testing.T) {
	bad := regexp.MustCompile(`\$[A-Za-z_][A-Za-z0-9_]*[^\x00-\x7F]`)
	scanned := 0
	for _, path := range repoFiles(t) {
		switch filepath.Ext(path) {
		case ".sh", ".yml", ".yaml":
		default:
			continue
		}
		scanned++
		for i, line := range strings.Split(readRepo(t, path), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			if hit := bad.FindString(line); hit != "" {
				t.Errorf("%s:%d 的 %q 后面紧跟全角字符；变量名要包成 ${...} 再跟全角字符", filepath.ToSlash(path), i+1, hit)
			}
		}
	}
	if scanned == 0 {
		t.Fatal("没扫到任何 shell 或 workflow 文件，扫描规则失效了")
	}
}

// TestExitTrapKeepsStatus 要求 EXIT trap 把退出码原样带出去。
// bash 3.2 里 trap 'rm -rf "$work"' EXIT 会把退出码改写成 0，于是脚本中途
// 崩掉、CI 的 Package 步骤没出包却判成功，直到下一步才发现。
func TestExitTrapKeepsStatus(t *testing.T) {
	for _, path := range repoFiles(t) {
		if filepath.Ext(path) != ".sh" {
			continue
		}
		for i, line := range strings.Split(readRepo(t, path), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			if !strings.Contains(line, "trap") || !strings.Contains(line, "EXIT") {
				continue
			}
			if !strings.Contains(line, "$?") {
				t.Errorf("%s:%d 的 EXIT trap 没保留退出码，失败会被吞成 0：%s", filepath.ToSlash(path), i+1, strings.TrimSpace(line))
			}
		}
	}
}

// TestMinimumMacOSVersionConsistent 保证文档里写的 macOS 版本与本机部署清单一致。
// 升最低系统要求只改 app/mygo.json，README 里的「macOS 14.0+」会静默说过期的话。
func TestMinimumMacOSVersionConsistent(t *testing.T) {
	var manifest struct {
		MacOS struct {
			MinimumSystemVersion string `json:"minimumSystemVersion"`
		} `json:"macos"`
	}
	if err := json.Unmarshal([]byte(readRepo(t, filepath.Join("app", "mygo.json"))), &manifest); err != nil {
		t.Fatalf("解析 app/mygo.json 失败：%v", err)
	}
	want := manifest.MacOS.MinimumSystemVersion
	if want == "" {
		t.Fatal("app/mygo.json 里没有 macos.minimumSystemVersion")
	}
	re := regexp.MustCompile(`macOS\s+(\d+\.\d+)`)
	checked := 0
	for _, path := range repoFiles(t) {
		if filepath.Ext(path) != ".md" {
			continue
		}
		for _, m := range re.FindAllStringSubmatch(readRepo(t, path), -1) {
			checked++
			if m[1] != want {
				t.Errorf("%s 写的是 macOS %s，mygo.json 里是 %s", filepath.ToSlash(path), m[1], want)
			}
		}
	}
	if checked == 0 {
		t.Log("文档里没有写具体 macOS 版本（推荐这样，数字只在 mygo.json 里）")
	}
}

// TestBacktickedPathsExist 保证文档里反引号写的仓库路径真实存在。
// 文档删到只剩指针之后，指针指向不存在的东西就等于没写。
func TestBacktickedPathsExist(t *testing.T) {
	codeRe := regexp.MustCompile("`([^`\n]+)`")
	prefixes := []string{"./", "app/", "assets/", ".github/"}
	checked := 0
	for _, path := range repoFiles(t) {
		if filepath.Ext(path) != ".md" {
			continue
		}
		dir := filepath.Dir(path)
		for _, m := range codeRe.FindAllStringSubmatch(readRepo(t, path), -1) {
			fields := strings.Fields(m[1])
			if len(fields) == 0 {
				continue
			}
			tok := fields[0]
			ok := false
			for _, p := range prefixes {
				if strings.HasPrefix(tok, p) {
					ok = true
				}
			}
			// 带占位符或通配的路径没法静态检查，跳过。
			if !ok || strings.ContainsAny(tok, "<>*$~") {
				continue
			}
			checked++
			found := false
			for _, base := range []string{repoRoot, filepath.Join(repoRoot, dir)} {
				if _, err := os.Stat(filepath.Join(base, tok)); err == nil {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s 里的 `%s` 指向不存在的路径", filepath.ToSlash(path), tok)
			}
		}
	}
	if checked == 0 {
		t.Fatal("文档里没扫到反引号路径，扫描规则大概失效了")
	}
}

// goSources 返回 app 下的非测试 Go 文件（相对 app/），用来盯着「有没有自己再实现
// 一遍框架已经给了的东西」。目录跳过构建产物与依赖。
func goSources(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "build", "node_modules":
				return fs.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatalf("扫描 app 失败：%v", err)
	}
	if len(files) == 0 {
		t.Fatal("一个 .go 文件都没扫到，检查的路径是不是错了")
	}
	return files
}

// TestUpdateDelegatedToMygo 盯住检查更新这一条链：请求 release、比较版本、下载与
// 安装都归 mygo 的 updater 插件，仓库里不能再自己写一份。
//
// 之前 app 里手写过 GitHub API 请求 + 版本比较 + 通知，发版脚本也得跟着自己拼
// update-darwin-*.json；换成原生之后这些都消失了，但代码放回去了不会有人发现，
// 所以这里把「不许回来」写成测试。
func TestUpdateDelegatedToMygo(t *testing.T) {
	// 正面证据：确实在用原生的 updater，而不是删干净了事。
	if got := readRepo(t, "app/update.go"); !strings.Contains(got, "plugins/updater") {
		t.Error("app/update.go 没有用 mygo 的 plugins/updater：检查更新又变成自研了？")
	}
	if got := readRepo(t, "app/main.go"); !strings.Contains(got, "mygo.Updater.ConfirmStart()") {
		t.Error("app/main.go 没有调 mygo.Updater.ConfirmStart()：菜单栏应用没有窗口，不确认启动会被当成崩溃回滚")
	}

	// 反面证据：手写实现的痕迹不许回来。
	banned := []struct {
		pattern string
		why     string
	}{
		{`api\.github\.com`, "自己请求 GitHub release API（应交给 mygo.Updater）"},
		{`func Compare\(`, "自己写版本比较（mygo 在 updater 内部比较）"},
		{`func ParseVersion\(`, "自己解析版本号（mygo 在 updater 内部解析）"},
	}
	checked := 0
	for _, path := range goSources(t) {
		text := readApp(t, path)
		for _, b := range banned {
			checked++
			if regexp.MustCompile(b.pattern).MatchString(text) {
				t.Errorf("%s 里有%s，改回原生实现", filepath.ToSlash(path), b.why)
			}
		}
	}
	if checked == 0 {
		t.Fatal("没扫到任何候选文件，扫描规则大概失效了")
	}

	// 版本号只有 app/mygo.json 一处：脚本与 workflow 不许再引用 Go 里的副本。
	for _, path := range repoFiles(t) {
		switch {
		case strings.HasPrefix(path, "scripts/"), strings.HasPrefix(path, filepath.Join(".github", "workflows")):
		default:
			continue
		}
		if strings.Contains(readRepo(t, path), "appVersion") {
			t.Errorf("%s 引用了 appVersion：版本号只该读 app/mygo.json", filepath.ToSlash(path))
		}
	}
}

// readApp 读 app 内的文件（path 相对 app/，即测试的工作目录）。
func readApp(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读 %s 失败：%v", path, err)
	}
	return string(raw)
}
