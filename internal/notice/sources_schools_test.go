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

const schoolsFile = "sources/50-schools.json"

// schoolSourceFile 是 50-schools.json 的磁盘结构，只在测试里用来逐源核对。
type schoolSourceFile struct {
	Batch   string   `json:"batch"`
	Sources []Source `json:"sources"`
}

func loadSchoolFile(t *testing.T) schoolSourceFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("sources", "50-schools.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file schoolSourceFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if file.Batch != "schools" {
		t.Fatalf("batch 应为 schools，实际为 %q", file.Batch)
	}
	if len(file.Sources) == 0 {
		t.Fatal("50-schools.json 里没有任何通知源。")
	}
	return file
}

var (
	isoDate     = regexp.MustCompile(`^20\d{2}-\d{2}-\d{2}$`)
	schoolNavs  = []string{"首页", "更多", "下一页", "上一页", "English", "返回", "登录", "学校主页", "网站首页"}
	schoolHosts = []string{"seu.edu.cn"}
)

// TestSchoolSourcesLoad 断言 50-schools.json 能通过 LoadSources 校验，
// 并且与包内嵌的其他批次没有 ID 冲突。
func TestSchoolSourcesLoad(t *testing.T) {
	dir := t.TempDir()
	raw, err := os.ReadFile(filepath.Join("sources", "50-schools.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "50-schools.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSources(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != len(loadSchoolFile(t).Sources) {
		t.Fatalf("LoadSources 读到 %d 个源，文件里有 %d 个。", len(loaded), len(loadSchoolFile(t).Sources))
	}
	embedded, err := LoadSources("")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, source := range embedded {
		known[source.ID] = true
	}
	for _, source := range loaded {
		if !known[source.ID] {
			t.Fatalf("内嵌源里找不到 %s，LoadSources 没有收录 50-schools.json。", source.ID)
		}
		if source.Evidence != EvidenceRead {
			t.Fatalf("%s 的 evidence 应为 %s。", source.ID, EvidenceRead)
		}
		if source.Category != "学院" && source.Category != "讲座" {
			t.Fatalf("%s 的分类应为学院或讲座，实际为 %q。", source.ID, source.Category)
		}
		if strings.TrimSpace(source.Note) == "" {
			t.Fatalf("%s 缺少中文 note。", source.ID)
		}
		if source.Pages > 1 && !strings.Contains(source.PageTemplate, "{n}") {
			t.Fatalf("%s 的 page_template 必须含 {n}。", source.ID)
		}
	}
}

// TestSchoolSourcesExtract 用离线 fixture 逐源核对提取结果，不联网。
func TestSchoolSourcesExtract(t *testing.T) {
	for _, source := range loadSchoolFile(t).Sources {
		t.Run(source.ID, func(t *testing.T) {
			if err := source.validate(); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", "schools", source.ID+".html")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("缺少 fixture %s: %v", path, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("fixture %s 有 %d 字节，超过 30KB 上限。", path, len(body))
			}
			items, _, err := Extract(source.URL, body, source)
			if err != nil {
				t.Fatal(err)
			}
			if len(items) == 0 {
				t.Fatal("没有提取到任何条目。")
			}
			for _, item := range items {
				if !isoDate.MatchString(item.Date) {
					t.Fatalf("日期不是 YYYY-MM-DD: %q（%s）", item.Date, item.Title)
				}
				for _, nav := range schoolNavs {
					if strings.Contains(item.Title, nav) {
						t.Fatalf("标题含导航词 %q: %q", nav, item.Title)
					}
				}
				parsed, err := url.Parse(item.URL)
				if err != nil {
					t.Fatalf("链接无法解析: %q", item.URL)
				}
				host := strings.ToLower(parsed.Hostname())
				ok := false
				for _, suffix := range schoolHosts {
					if host == suffix || strings.HasSuffix(host, "."+suffix) {
						ok = true
					}
				}
				if !ok {
					t.Fatalf("链接不是 seu.edu.cn 域名: %q", item.URL)
				}
				if item.Source != source.ID || item.Category != source.Category {
					t.Fatalf("条目来源或分类不对: %+v", item)
				}
			}
		})
	}
}

// TestSchoolSourcesFixturesCoverEverySource 断言每个登记的源都有一份 fixture，
// 避免以后新增源时忘记补离线样本。
func TestSchoolSourcesFixturesCoverEverySource(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("testdata", "schools"))
	if err != nil {
		t.Fatal(err)
	}
	fixtures := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".html") {
			fixtures[strings.TrimSuffix(entry.Name(), ".html")] = true
		}
	}
	for _, source := range loadSchoolFile(t).Sources {
		if !fixtures[source.ID] {
			t.Fatalf("源 %s 没有对应的 fixture。", source.ID)
		}
		delete(fixtures, source.ID)
	}
	for name := range fixtures {
		t.Fatalf("fixture %s.html 没有对应的登记源。", name)
	}
}
