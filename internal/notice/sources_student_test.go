package notice

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// studentSourceFile 只用来在本测试里读出 20-student.json 登记的源 ID，
// 真正的校验仍然交给 LoadSources。
type studentSourceFile struct {
	Batch   string `json:"batch"`
	Sources []struct {
		ID       string `json:"id"`
		Category string `json:"category"`
		Evidence string `json:"evidence"`
	} `json:"sources"`
}

const studentSourcesPath = "sources/20-student.json"

var (
	studentDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	// 列表页里常见的导航词不应出现在通知标题里。
	studentNavWords = []string{"首页", "更多", "下一页", "上一页", "English", "返回"}
)

func readStudentSources(t *testing.T) studentSourceFile {
	t.Helper()
	raw, err := os.ReadFile(studentSourcesPath)
	if err != nil {
		t.Fatalf("读取 %s: %v", studentSourcesPath, err)
	}
	var file studentSourceFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("解析 %s: %v", studentSourcesPath, err)
	}
	if file.Batch != "student" {
		t.Fatalf("batch 应为 student，实际为 %q", file.Batch)
	}
	if len(file.Sources) == 0 {
		t.Fatal("20-student.json 没有登记任何通知源。")
	}
	return file
}

// copyToTemp 把仓库里的通知源文件拷到临时目录，让 LoadSources 只加载我们关心的批次。
func copyToTemp(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join("sources", name))
		if err != nil {
			t.Fatalf("读取 sources/%s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			t.Fatalf("写入临时目录 %s: %v", name, err)
		}
	}
}

func TestStudentSourcesLoad(t *testing.T) {
	file := readStudentSources(t)
	dir := t.TempDir()
	copyToTemp(t, dir, "20-student.json")

	sources, err := LoadSources(dir)
	if err != nil {
		t.Fatalf("LoadSources 校验 20-student.json 失败: %v", err)
	}
	if len(sources) != len(file.Sources) {
		t.Fatalf("LoadSources 返回 %d 个源，JSON 登记了 %d 个。", len(sources), len(file.Sources))
	}

	registered := map[string]bool{}
	for _, source := range sources {
		registered[source.ID] = true
		if source.Evidence != EvidenceRead {
			t.Errorf("源 %s 的 evidence 是 %q，只有实测抓到的源才能写 %s。", source.ID, source.Evidence, EvidenceRead)
		}
		if source.Note == "" {
			t.Errorf("源 %s 缺少中文 note。", source.ID)
		}
		if !strings.Contains(source.URL, ".seu.edu.cn/") {
			t.Errorf("源 %s 的地址不是 seu.edu.cn 子域: %s", source.ID, source.URL)
		}
		if source.Pages > 1 && !strings.Contains(source.PageTemplate, "{n}") {
			t.Errorf("源 %s 声明了翻页但 page_template 缺少 {n}。", source.ID)
		}
	}
	for _, entry := range file.Sources {
		if !registered[entry.ID] {
			t.Errorf("源 %s 没有通过 LoadSources。", entry.ID)
		}
	}

	// 与已有批次放在一起时 ID 不能重复。
	dir = t.TempDir()
	copyToTemp(t, dir, "00-core.json", "20-student.json")
	if _, err := LoadSources(dir); err != nil {
		t.Fatalf("与 00-core.json 一起加载失败（ID 可能重复）: %v", err)
	}
}

func TestStudentSourcesExtractFromFixtures(t *testing.T) {
	file := readStudentSources(t)
	dir := t.TempDir()
	copyToTemp(t, dir, "20-student.json")
	sources, err := LoadSources(dir)
	if err != nil {
		t.Fatalf("LoadSources: %v", err)
	}

	for _, source := range sources {
		t.Run(source.ID, func(t *testing.T) {
			path := filepath.Join("testdata", "student", source.ID+".html")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("读取 fixture %s: %v", path, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("fixture %s 有 %d 字节，超过 30KB 上限。", path, len(body))
			}
			items, undated, err := Extract(source.URL, body, source)
			if err != nil {
				t.Fatalf("Extract(%s) 失败: %v（另有 %d 条链接没有日期）", path, err, undated)
			}
			if len(items) < 1 {
				t.Fatalf("源 %s 至少应提取到 1 条，实际 0 条。", source.ID)
			}
			seen := map[string]bool{}
			for _, item := range items {
				if !studentDate.MatchString(item.Date) {
					t.Errorf("日期不是 YYYY-MM-DD: %q（%s）", item.Date, item.Title)
				}
				if _, err := time.Parse("2006-01-02", item.Date); err != nil {
					t.Errorf("日期无法解析: %q（%s）", item.Date, item.Title)
				}
				if item.DateSource != "text" && item.DateSource != "url" {
					t.Errorf("date_source 异常: %q（%s）", item.DateSource, item.Title)
				}
				for _, word := range studentNavWords {
					if strings.Contains(item.Title, word) {
						t.Errorf("标题含导航词 %q: %q", word, item.Title)
					}
				}
				parsed, err := url.Parse(item.URL)
				if err != nil {
					t.Fatalf("条目链接无法解析: %q", item.URL)
				}
				host := strings.ToLower(parsed.Hostname())
				if host != "seu.edu.cn" && !strings.HasSuffix(host, ".seu.edu.cn") {
					t.Errorf("条目链接不是 seu.edu.cn 域名: %s", item.URL)
				}
				if item.Source != source.ID || item.Category != source.Category || item.SourceName != source.Name {
					t.Errorf("条目来源字段与源不一致: %+v", item)
				}
				if seen[item.URL] {
					t.Errorf("条目链接重复: %s", item.URL)
				}
				seen[item.URL] = true
			}
		})
	}

	// 每个登记的源都必须有对应 fixture，避免漏测。
	for _, entry := range file.Sources {
		path := filepath.Join("testdata", "student", entry.ID+".html")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("源 %s 缺少 fixture %s: %v", entry.ID, path, err)
		}
	}
}
