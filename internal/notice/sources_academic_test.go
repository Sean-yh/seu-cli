package notice

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// academicSourcesFile 是本批次登记的教务与研究生口通知源。
const academicSourcesFile = "sources/10-academic.json"

// academicFixtureDir 存放每个源裁剪过的列表页片段，测试全程离线。
const academicFixtureDir = "testdata/academic"

var academicDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// academicNavWords 是明显属于导航而不是通知的标题。
var academicNavWords = []string{"首页", "更多", "下一页", "上一页", "English", "中文", "登录", "退出"}

func readAcademicFile(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("sources", name))
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", name, err)
	}
	return raw
}

// academicSources 直接解码本批次 JSON，用于逐源离线核验。
func academicSources(t *testing.T) []Source {
	t.Helper()
	var file sourceFile
	decoder := json.NewDecoder(strings.NewReader(string(readAcademicFile(t, "10-academic.json"))))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		t.Fatalf("解析 %s 失败: %v", academicSourcesFile, err)
	}
	if file.Batch != "academic" {
		t.Fatalf("batch 应为 academic，实际为 %q", file.Batch)
	}
	if len(file.Sources) == 0 {
		t.Fatal("没有登记任何通知源。")
	}
	return file.Sources
}

// TestAcademicSourcesLoad 断言本批次 JSON 能通过 LoadSources 校验，
// 并且与已存在的 00-core.json 没有 ID 冲突。
func TestAcademicSourcesLoad(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"00-core.json", "10-academic.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), readAcademicFile(t, name), 0o600); err != nil {
			t.Fatalf("写入临时源文件 %s 失败: %v", name, err)
		}
	}
	loaded, err := LoadSources(dir)
	if err != nil {
		t.Fatalf("LoadSources 校验失败: %v", err)
	}
	if len(loaded) < len(academicSources(t)) {
		t.Fatalf("加载到的源数量 %d 少于本批次登记的 %d 个。", len(loaded), len(academicSources(t)))
	}

	// 本批次单独校验一遍，确认它自身是合法的。
	only := t.TempDir()
	if err := os.WriteFile(filepath.Join(only, "10-academic.json"), readAcademicFile(t, "10-academic.json"), 0o600); err != nil {
		t.Fatalf("写入临时源文件失败: %v", err)
	}
	solo, err := LoadSources(only)
	if err != nil {
		t.Fatalf("本批次单独 LoadSources 失败: %v", err)
	}
	if len(solo) != len(academicSources(t)) {
		t.Fatalf("本批次应加载 %d 个源，实际 %d 个。", len(academicSources(t)), len(solo))
	}
}

// TestAcademicSourcesRegistered 断言每个源都按规则登记：实测抓取过、分类在词表内、
// 域名是 seu.edu.cn、翻页模板含 {n}。
func TestAcademicSourcesRegistered(t *testing.T) {
	for _, source := range academicSources(t) {
		t.Run(source.ID, func(t *testing.T) {
			if source.Evidence != EvidenceRead {
				t.Fatalf("只登记实测抓到的源，evidence 应为 %s，实际为 %q", EvidenceRead, source.Evidence)
			}
			if strings.TrimSpace(source.Note) == "" {
				t.Fatal("note 不能为空。")
			}
			parsed, err := url.Parse(source.URL)
			if err != nil {
				t.Fatalf("url 无法解析: %v", err)
			}
			host := strings.ToLower(parsed.Hostname())
			if host != "seu.edu.cn" && !strings.HasSuffix(host, ".seu.edu.cn") {
				t.Fatalf("只登记 *.seu.edu.cn 的公开页面，实际为 %q", host)
			}
			if source.Pages > 1 {
				if !strings.Contains(source.PageTemplate, "{n}") {
					t.Fatalf("pages 大于 1 时 page_template 必须包含 {n}，实际为 %q", source.PageTemplate)
				}
				if !strings.HasPrefix(source.PageTemplate, "https://") && !strings.HasPrefix(source.PageTemplate, "http://") {
					t.Fatalf("page_template 必须是绝对地址，实际为 %q", source.PageTemplate)
				}
			}
			if source.Pages < 0 || source.Pages > 20 {
				t.Fatalf("pages 必须在 0 到 20 之间，实际为 %d", source.Pages)
			}
		})
	}
}

// TestAcademicSourcesExtract 用裁剪过的列表页片段离线核验解析结果：
// 至少 1 条、日期形如 YYYY-MM-DD、标题不是导航词、链接落在 seu.edu.cn。
func TestAcademicSourcesExtract(t *testing.T) {
	for _, source := range academicSources(t) {
		t.Run(source.ID, func(t *testing.T) {
			fixture := filepath.Join(academicFixtureDir, source.ID+".html")
			body, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatalf("读取 fixture %s 失败: %v", fixture, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("fixture %s 有 %d 字节，超过 30KB 上限。", fixture, len(body))
			}

			items, _, err := Extract(source.URL, body, source)
			if err != nil {
				t.Fatalf("从 %s 提取条目失败: %v", fixture, err)
			}
			if len(items) < 1 {
				t.Fatalf("%s 至少应提取到 1 条，实际 0 条。", fixture)
			}

			for _, item := range items {
				if !academicDate.MatchString(item.Date) {
					t.Errorf("日期应形如 YYYY-MM-DD，实际 %q（%s）", item.Date, item.Title)
				}
				if strings.TrimSpace(item.Title) == "" {
					t.Error("标题不能为空。")
				}
				for _, word := range academicNavWords {
					if strings.Contains(item.Title, word) {
						t.Errorf("标题 %q 含导航词 %q。", item.Title, word)
					}
				}
				parsed, err := url.Parse(item.URL)
				if err != nil {
					t.Errorf("条目链接无法解析: %v", err)
					continue
				}
				host := strings.ToLower(parsed.Hostname())
				if host != "seu.edu.cn" && !strings.HasSuffix(host, ".seu.edu.cn") {
					t.Errorf("条目链接应在 seu.edu.cn 域内，实际 %q（%s）", host, item.URL)
				}
				if item.Source != source.ID {
					t.Errorf("条目 source 应为 %q，实际 %q", source.ID, item.Source)
				}
				if item.Category != source.Category {
					t.Errorf("条目 category 应为 %q，实际 %q", source.Category, item.Category)
				}
			}
		})
	}
}

// TestAcademicFixtureCoversEverySource 断言每个登记的源都有对应 fixture，避免漏测。
func TestAcademicFixtureCoversEverySource(t *testing.T) {
	for _, source := range academicSources(t) {
		fixture := filepath.Join(academicFixtureDir, source.ID+".html")
		if _, err := os.Stat(fixture); err != nil {
			t.Errorf("缺少 %s 的 fixture: %v", source.ID, err)
		}
	}
}
