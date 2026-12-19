package main

// 工具链与文档的一致性检查。把「文档里写死的版本号 / 路径 / 链接」变成测试。
//
// 这三类信息以前散在 AGENTS.md、README.md、app/README.md 里各写一遍，改一处忘一处
// 就会给出错指令，升级 mygo 时最容易踩。现在文档只留指针，数字由这里的测试盯着。

import (
	"encoding/binary"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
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
					t.Errorf("%s 写的是 mygo %s，go.mod 里是 %s；别手改单处，跑 ./scripts/bump-mygo.sh", path, got, want)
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

// TestWorkflowsShareTheSingleCheckEntry 保证所有 workflow 都只调 scripts/check.sh，
// 不自己拼 gofmt/vet/test。文档因此不必复述校验步骤：本地与 CI 是同一个入口。
// 顺带钉住各 workflow 该调的脚本，否则「发版跑 release.sh / 升级跑 bump-mygo.sh」
// 这类说法会悄悄过期。
func TestWorkflowsShareTheSingleCheckEntry(t *testing.T) {
	if _, err := os.Stat(filepath.Join(repoRoot, "scripts", "check.sh")); err != nil {
		t.Fatalf("scripts/check.sh 不存在：%v", err)
	}
	workflows := workflowFiles(t)
	callers := 0
	for _, path := range workflows {
		text := readRepo(t, path)
		for _, banned := range []string{"go vet ./...", "go test ./...", "gofmt -l"} {
			if strings.Contains(text, banned) {
				t.Errorf("%s 里手写了一遍 %q，改成只调 scripts/check.sh", path, banned)
			}
		}
		if strings.Contains(text, "scripts/check.sh") {
			callers++
		}
	}
	if callers != len(workflows) {
		t.Errorf("%d 个 workflow 里只有 %d 个调了 scripts/check.sh，本地与 CI 会漂移", len(workflows), callers)
	}
	wanted := []struct {
		file string
		call string
	}{
		{"release.yml", "scripts/check-version.sh --require-tag"},
		{"release.yml", "scripts/package.sh"},
		{"bump-mygo.yml", "scripts/bump-mygo.sh"},
		{"ci.yml", "go-version-file: app/go.mod"},
	}
	for _, w := range wanted {
		if !strings.Contains(readRepo(t, filepath.Join(".github", "workflows", w.file)), w.call) {
			t.Errorf("%s 没有调 %s：脚本是流程的唯一出处，workflow 不能另写一套", w.file, w.call)
		}
	}
}

// TestCheckScriptCallersInstallMygo 盯住「调 check.sh 就得先装 mygo CLI」这件事。
// check.sh 里要跑 mygo vet，找不到 CLI 直接退出 1；CI 上没人手动装，所以每个
// 调 check.sh 的 workflow 都得自己装，版本只从 scripts/mygo-version.sh 取。
func TestCheckScriptCallersInstallMygo(t *testing.T) {
	for _, path := range workflowFiles(t) {
		text := readRepo(t, path)
		if !strings.Contains(text, "scripts/check.sh") {
			continue
		}
		if !strings.Contains(text, "scripts/mygo-version.sh") {
			t.Errorf("%s 调了 scripts/check.sh 却没按 scripts/mygo-version.sh 装 mygo CLI，会卡在 mygo vet", path)
		}
	}
}

// workflowFiles 返回 .github/workflows 下的 workflow（相对仓库根）。
func workflowFiles(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(repoRoot, ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatalf("列 workflow 失败：%v", err)
	}
	if len(paths) < 3 {
		t.Fatalf("只找到 %d 个 workflow，扫描规则大概失效了", len(paths))
	}
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		rel, err := filepath.Rel(repoRoot, p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, rel)
	}
	return out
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

// TestEveryScriptAnswersHelp 保证 scripts/ 下每个入口脚本都答得上来 --help。
// 用法、flag、副作用只写在脚本头注释里，文档只说「跑 --help」：改脚本忘了改
// 文档，这里会红，而不是让人拿着错指令去执行。
func TestEveryScriptAnswersHelp(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repoRoot, "scripts", "*.sh"))
	if err != nil {
		t.Fatalf("列脚本失败：%v", err)
	}
	if len(paths) < 5 {
		t.Fatalf("只找到 %d 个脚本，扫描规则大概失效了", len(paths))
	}
	for _, path := range paths {
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			t.Fatal(err)
		}
		// 只读 --help，不触发脚本本体（它们会构建、发版、动用户的配置）。
		out, err := exec.Command("bash", path, "--help").CombinedOutput()
		if err != nil {
			t.Errorf("%s --help 退出非 0：%v\n%s", filepath.ToSlash(rel), err, out)
			continue
		}
		lines := 0
		for _, line := range strings.Split(string(out), "\n") {
			if strings.TrimSpace(line) != "" {
				lines++
			}
		}
		if lines < 3 {
			t.Errorf("%s --help 只说得出 %d 行；把用法写进脚本头注释（见 scripts/lib/help.sh）", filepath.ToSlash(rel), lines)
		}
	}
}

// TestCheckScriptIsolatesConfig 保证 check.sh 在跑测试之前把配置目录指到临时目录。
// 测试会读写设置与历史；指到真实目录就等于改用户自己的配置。
func TestCheckScriptIsolatesConfig(t *testing.T) {
	text := readRepo(t, filepath.Join("scripts", "check.sh"))
	isolate := strings.Index(text, "export MBE_CONFIG_DIR=")
	runTests := strings.Index(text, "go test ./...")
	if isolate < 0 {
		t.Error("check.sh 没有 export MBE_CONFIG_DIR：测试会写进 ~/.config/menu-bar-executor")
	}
	if runTests < 0 {
		t.Error("check.sh 没有跑 go test ./...")
	}
	if isolate >= 0 && runTests >= 0 && isolate > runTests {
		t.Error("MBE_CONFIG_DIR 要在 go test 之前设好，现在设晚了")
	}
}

// TestReleaseNotesSkipInternalTypes 盯住 release.sh 自动补更新说明时的过滤：
// 更新窗口给用户看，chore、docs、test、ci、build、style 这些内部提交不该出现在里面。
func TestReleaseNotesSkipInternalTypes(t *testing.T) {
	release := readRepo(t, filepath.Join("scripts", "release.sh"))
	want := `grep -Ev '^- (chore|docs|test|ci|build|style)(\([^)]*\))?!?:'`
	if !strings.Contains(release, want) {
		t.Errorf("release.sh 的更新说明没有过滤内部提交类型，缺 %s", want)
	}
}

// TestDemoGifIsBuildProduct 盯住演示动图这条链：动图由 render-demo.sh 从真实视图
// 渲染，README 引用它，发版时 release.sh 重渲并 git add。任何一环脱节，README
// 就会长期显示旧界面。
func TestDemoGifIsBuildProduct(t *testing.T) {
	gif := filepath.Join(repoRoot, "assets", "demo.gif")
	raw, err := os.ReadFile(gif)
	if err != nil {
		t.Fatalf("读不到 assets/demo.gif：%v", err)
	}
	if len(raw) < 24 || !(strings.HasPrefix(string(raw), "GIF87a") || strings.HasPrefix(string(raw), "GIF89a")) {
		t.Fatal("assets/demo.gif 不是 GIF")
	}
	if len(raw) < 50_000 {
		t.Errorf("assets/demo.gif 只有 %d 字节，像是没重渲或渲坏了；跑 ./scripts/render-demo.sh --gif", len(raw))
	}
	if !strings.Contains(readRepo(t, "README.md"), "assets/demo.gif") {
		t.Error("README.md 没有引用 assets/demo.gif")
	}
	if !strings.Contains(readRepo(t, filepath.Join("scripts", "render-demo.sh")), "--gif") {
		t.Error("render-demo.sh 不认 --gif：动图就出不来")
	}
	release := readRepo(t, filepath.Join("scripts", "release.sh"))
	for _, want := range []string{"render-demo.sh --gif", "git add assets/demo.gif"} {
		if !strings.Contains(release, want) {
			t.Errorf("release.sh 里没有 %q：发版不会把动图重渲并提交", want)
		}
	}
}

type uiBaseAllowance struct {
	file   string
	base   string
	reason string
}

// uiBaseAllowlist 登记所有「无外观底座（ui.*Base）」的使用：框架有成品控件时直接用，
// 确实需要换外观才走底座，并写清理由。
var uiBaseAllowlist = []uiBaseAllowance{
	{
		file:   "library.go",
		base:   "ui.ButtonBase",
		reason: "图标按钮与固定高度按钮需要自控尺寸/内边距，原生 Button 不支持纯图标与自定义高度",
	},
	{
		file:   "main.go",
		base:   "ui.ButtonBase",
		reason: "自动执行结果胶囊需要 KeepFocus 与自定义态色，原生 Button 外观不适用",
	},
}

// TestNoHandDrawnFrameworkControls 拦住未经登记的 ui.*Base 自绘控件。
// 框架已提供 Switch/Dialog/Popover/Menu/Checkbox/Tabs/SearchField 等成品控件；
// 新增任何底座调用必须在此登记理由，删除调用后也要同步清掉登记。
func TestNoHandDrawnFrameworkControls(t *testing.T) {
	re := regexp.MustCompile(`\bui\.([A-Z][A-Za-z0-9]*Base)\b`)
	allow := make(map[string]uiBaseAllowance, len(uiBaseAllowlist))
	for _, a := range uiBaseAllowlist {
		key := a.file + "|" + a.base
		if strings.TrimSpace(a.reason) == "" {
			t.Errorf("uiBaseAllowlist 里 %s (%s) 没写理由", a.file, a.base)
		}
		allow[key] = a
	}

	used := map[string]bool{}
	for _, path := range goSources(t) {
		slash := filepath.ToSlash(path)
		src := stripCommentLines(readApp(t, path))
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			base := "ui." + m[1]
			key := slash + "|" + base
			used[key] = true
			if _, ok := allow[key]; !ok {
				t.Errorf("%s 用了 %s；优先用框架成品控件，确需自绘请在 uiBaseAllowlist 登记理由", slash, base)
			}
		}
	}
	for key, a := range allow {
		if !used[key] {
			t.Errorf("uiBaseAllowlist 里的 %s (%s) 已不再使用，删掉这条登记", a.file, a.base)
		}
	}
}

// 禁止在 package main 生产代码里声明包级可变函数变量作为隐式测试钩子，
// 包括 func 类型、func 字面量与 pkg.Fn 函数别名；外部副作用统一走 sysDeps 注入。
func TestNoPackageLevelMutableFuncHooks(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("列源文件失败：%v", err)
	}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		checkFileNoMutableFuncHooks(t, fset, path)
	}
}

func checkFileNoMutableFuncHooks(t *testing.T, fset *token.FileSet, path string) {
	t.Helper()
	parsed, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("解析 %s 失败：%v", path, err)
	}
	funcNames := map[string]bool{}
	for _, decl := range parsed.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
			funcNames[fn.Name.Name] = true
		}
	}
	for _, decl := range parsed.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		checkVarDeclNoFuncHook(t, fset, path, gd, funcNames)
	}
}

func checkVarDeclNoFuncHook(t *testing.T, fset *token.FileSet, path string, gd *ast.GenDecl, funcNames map[string]bool) {
	t.Helper()
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for i, name := range vs.Names {
			var val ast.Expr
			if i < len(vs.Values) {
				val = vs.Values[i]
			}
			if isPackageFuncHook(vs.Type, val, funcNames) {
				line := fset.Position(name.Pos()).Line
				t.Errorf("%s:%d 声明了包级函数变量 %s：请收口进 sysDeps 显式注入", path, line, name.Name)
			}
		}
	}
}

func isPackageFuncHook(typ ast.Expr, val ast.Expr, funcNames map[string]bool) bool {
	if _, ok := typ.(*ast.FuncType); ok {
		return true
	}
	switch v := val.(type) {
	case *ast.FuncLit:
		return true
	case *ast.SelectorExpr:
		return true
	case *ast.Ident:
		return funcNames[v.Name]
	}
	return false
}

// TestAgentsDocStaysTiny 给 AGENTS.md 定个硬上限：只留入口指针，规则放进测试与脚本 --help。
func TestAgentsDocStaysTiny(t *testing.T) {
	const limit = 200
	raw := readRepo(t, "AGENTS.md")
	if len(raw) > limit {
		t.Errorf("AGENTS.md 有 %d 字节，上限 %d：能自动化检查的别写进来，脚本用法写进脚本头注释", len(raw), limit)
	}
}

func setupReleaseTestRepo(t *testing.T, ahead bool) string {
	t.Helper()
	base := t.TempDir()
	origin := filepath.Join(base, "origin.git")
	repo := filepath.Join(base, "repo")
	binDir := filepath.Join(base, "bin")

	run := func(dir string, name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		if dir != "" {
			cmd.Dir = dir
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v 失败：%v\n%s", name, args, err, out)
		}
	}
	writeAt := func(root, rel, content string, perm os.FileMode) {
		t.Helper()
		dst := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(content), perm); err != nil {
			t.Fatal(err)
		}
	}
	write := func(rel, content string, perm os.FileMode) {
		t.Helper()
		writeAt(repo, rel, content, perm)
	}
	copyScript := func(rel string) {
		t.Helper()
		write(rel, readRepo(t, rel), 0o755)
	}

	writeAt(binDir, "ffmpeg", "#!/usr/bin/env bash\nexit 0\n", 0o755)
	writeAt(binDir, "ffprobe", "#!/usr/bin/env bash\nexit 0\n", 0o755)

	run("", "git", "init", "--bare", "-b", "main", origin)
	run("", "git", "init", "-b", "main", repo)
	run(repo, "git", "config", "user.name", "Test User")
	run(repo, "git", "config", "user.email", "test@example.com")
	run(repo, "git", "remote", "add", "origin", origin)

	copyScript(filepath.Join("scripts", "release.sh"))
	copyScript(filepath.Join("scripts", "lib", "help.sh"))
	copyScript(filepath.Join("scripts", "check-version.sh"))
	write(filepath.Join("scripts", "check.sh"), "#!/usr/bin/env bash\nexit 0\n", 0o755)
	write(filepath.Join("scripts", "render-demo.sh"), "#!/usr/bin/env bash\nprintf 'new-gif\\n' > assets/demo.gif\n", 0o755)

	write(filepath.Join("app", "mygo.json"), "{\n  \"version\": \"1.0.0\"\n}\n", 0o644)
	write("CHANGELOG.md", "# 更新日志\n\n## 1.0.0 (2026-01-01)\n\n- init\n", 0o644)
	write(filepath.Join("assets", "demo.gif"), "old-gif\n", 0o644)

	run(repo, "git", "add", ".")
	run(repo, "git", "commit", "-m", "chore: init")
	run(repo, "git", "tag", "-a", "v1.0.0", "-m", "v1.0.0")
	run(repo, "git", "push", "origin", "main", "v1.0.0")

	write("feature.txt", "ok\n", 0o644)
	run(repo, "git", "add", "feature.txt")
	run(repo, "git", "commit", "-m", "feat: test feature")
	if !ahead {
		run(repo, "git", "push", "origin", "main")
	}
	return repo
}

func runRelease(t *testing.T, repo, stdin string, args ...string) (string, error) {
	t.Helper()
	cmdArgs := append([]string{filepath.Join(repo, "scripts", "release.sh")}, args...)
	cmd := exec.Command("bash", cmdArgs...)
	cmd.Dir = repo
	cmd.Stdin = strings.NewReader(stdin)
	binDir := filepath.Join(filepath.Dir(repo), "bin")
	cmd.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func gitOutput(t *testing.T, repo string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v 失败：%v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestReleaseScriptConfirmations(t *testing.T) {
	t.Run("enter_and_yes_proceed", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			stdin string
		}{
			{"enter", "\n\n"},
			{"yes_and_Y", "yes\nY\n"},
			{"y_and_YES", "y\nYES\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := setupReleaseTestRepo(t, true)
				out, err := runRelease(t, repo, tc.stdin, "1.1.0")
				if err != nil {
					t.Fatalf("期望成功，实际失败：%v\n%s", err, out)
				}
				if got := strings.Count(out, "[Y/n]"); got != 2 {
					t.Errorf("期望两处 [Y/n] 提示，实际 %d 处：\n%s", got, out)
				}
				if tag := gitOutput(t, repo, "tag", "-l", "v1.1.0"); tag != "v1.1.0" {
					t.Errorf("期望创建 tag v1.1.0，实际 %q\n%s", tag, out)
				}
				if remoteTag := gitOutput(t, repo, "ls-remote", "--tags", "origin", "refs/tags/v1.1.0"); remoteTag == "" {
					t.Errorf("期望已推送 tag v1.1.0 到 origin：\n%s", out)
				}
				gif, readErr := os.ReadFile(filepath.Join(repo, "assets", "demo.gif"))
				if readErr != nil {
					t.Fatal(readErr)
				}
				if string(gif) != "new-gif\n" {
					t.Errorf("期望 assets/demo.gif 更新为 new-gif，实际 %q", string(gif))
				}
			})
		}
	})

	t.Run("non_yes_cancels_at_precheck", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			stdin string
		}{
			{"n", "n\n"},
			{"other", "x\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := setupReleaseTestRepo(t, true)
				out, err := runRelease(t, repo, tc.stdin, "1.1.0")
				if err == nil {
					t.Fatalf("期望取消并退出非 0，实际成功：\n%s", out)
				}
				if !strings.Contains(out, "已取消，没有改动任何文件。") {
					t.Errorf("缺少预期取消提示：\n%s", out)
				}
				if status := gitOutput(t, repo, "status", "--porcelain"); status != "" {
					t.Errorf("期望工作区干净，实际：%s", status)
				}
			})
		}
	})

	t.Run("non_yes_cancels_and_reverts_final", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			stdin string
		}{
			{"n", "n\n"},
			{"other", "x\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := setupReleaseTestRepo(t, false)
				out, err := runRelease(t, repo, tc.stdin, "1.1.0")
				if err == nil {
					t.Fatalf("期望取消并退出非 0，实际成功：\n%s", out)
				}
				if !strings.Contains(out, "已取消，改动已还原。") {
					t.Errorf("缺少预期取消提示：\n%s", out)
				}
				if status := gitOutput(t, repo, "status", "--porcelain"); status != "" {
					t.Errorf("期望暂存区与工作区均干净，实际：%s", status)
				}
				raw, readErr := os.ReadFile(filepath.Join(repo, "app", "mygo.json"))
				if readErr != nil {
					t.Fatal(readErr)
				}
				if !strings.Contains(string(raw), `"version": "1.0.0"`) {
					t.Errorf("期望 app/mygo.json 还原到 1.0.0，实际：%s", raw)
				}
				gif, gifErr := os.ReadFile(filepath.Join(repo, "assets", "demo.gif"))
				if gifErr != nil {
					t.Fatal(gifErr)
				}
				if string(gif) != "old-gif\n" {
					t.Errorf("期望 assets/demo.gif 还原到 old-gif，实际 %q", string(gif))
				}
				if tag := gitOutput(t, repo, "tag", "-l", "v1.1.0"); tag != "" {
					t.Errorf("取消后不应创建 tag v1.1.0，实际：%q", tag)
				}
			})
		}
	})

	t.Run("eof_aborts_and_reverts_final", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			ahead bool
		}{
			{"precheck", true},
			{"final", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := setupReleaseTestRepo(t, tc.ahead)
				out, err := runRelease(t, repo, "", "1.1.0")
				if err == nil {
					t.Fatalf("期望 EOF 报错退出，实际成功：\n%s", out)
				}
				if !strings.Contains(out, "需要交互输入确认，或加 --yes 跳过。") {
					t.Errorf("缺少预期 EOF 提示：\n%s", out)
				}
				if status := gitOutput(t, repo, "status", "--porcelain"); status != "" {
					t.Errorf("期望暂存区与工作区均干净，实际：%s", status)
				}
			})
		}
	})

	t.Run("removed_flags_rejected", func(t *testing.T) {
		for _, flag := range []string{"--skip-demo", "--no-push"} {
			t.Run(strings.TrimPrefix(flag, "--"), func(t *testing.T) {
				repo := setupReleaseTestRepo(t, false)
				out, err := runRelease(t, repo, "", flag, "--dry-run")
				if err == nil {
					t.Fatalf("期望参数 %s 被拒绝，实际成功：\n%s", flag, out)
				}
				if !strings.Contains(out, "不认识的参数") {
					t.Errorf("缺少预期报错「不认识的参数」：\n%s", out)
				}
			})
		}
	})
}
