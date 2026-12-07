package notice

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// universityBatchFile 是学校层面与职能处室批次的源文件。
const universityBatchFile = "60-university.json"

// universityFixtureDir 存放每个源裁剪过的列表页片段，测试完全离线。
const universityFixtureDir = "testdata/university"

// loadUniversityBatch 把批次文件单独拷到临时目录再校验，
// 这样既走 LoadSources 的完整校验，又不会和内嵌的其他批次混在一起。
func loadUniversityBatch(t *testing.T) []Source {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("sources", universityBatchFile))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, universityBatchFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	sources, err := LoadSources(dir)
	if err != nil {
		t.Fatalf("%s 未通过 LoadSources 校验: %v", universityBatchFile, err)
	}
	if len(sources) == 0 {
		t.Fatalf("%s 没有任何通知源", universityBatchFile)
	}
	return sources
}

func TestUniversityBatchPassesLoadSources(t *testing.T) {
	sources := loadUniversityBatch(t)
	for _, source := range sources {
		if source.Evidence != EvidenceRead {
			t.Errorf("源 %s 的 evidence 是 %s，本批次只登记实测抓得到的源", source.ID, source.Evidence)
		}
		if !strings.Contains(source.URL, "seu.edu.cn") {
			t.Errorf("源 %s 指向 seu.edu.cn 之外: %s", source.ID, source.URL)
		}
		if source.Note == "" {
			t.Errorf("源 %s 缺少 note 说明", source.ID)
		}
		if source.Pages > 1 && !strings.Contains(source.PageTemplate, "{n}") {
			t.Errorf("源 %s 的 page_template 缺少 {n}", source.ID)
		}
	}
}

// TestUniversityBatchIDsAreUniqueAcrossBatches 保证本批次不与内嵌的其他批次撞 ID。
func TestUniversityBatchIDsAreUniqueAcrossBatches(t *testing.T) {
	batch := loadUniversityBatch(t)
	others, err := LoadSources("")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, source := range others {
		known[source.ID] = true
	}
	for _, source := range batch {
		if !known[source.ID] {
			t.Errorf("源 %s 没有被内嵌的 sources 目录读到", source.ID)
		}
	}
	// 内嵌加载本身会拒绝重复 ID，这里再确认本批次的 ID 都在内嵌集合里且不重复。
	seen := map[string]bool{}
	for _, source := range batch {
		if seen[source.ID] {
			t.Errorf("批次内 ID 重复: %s", source.ID)
		}
		seen[source.ID] = true
	}
}

var (
	universityDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	// 明显的导航词：出现在标题里说明抓到了栏目入口而不是通知。
	universityNavWords = []string{"首页", "更多", "下一页", "上一页", "English", "返回", "登录", "退出"}
)

// TestUniversityFixturesExtract 用裁剪过的离线片段复现每个源的提取结果。
func TestUniversityFixturesExtract(t *testing.T) {
	sources := loadUniversityBatch(t)
	for _, source := range sources {
		t.Run(source.ID, func(t *testing.T) {
			path := filepath.Join(universityFixtureDir, source.ID+".html")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("缺少离线片段 %s: %v", path, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("片段 %s 有 %d 字节，超过 30KB 上限", path, len(body))
			}
			items, _, err := Extract(source.URL, body, source)
			if err != nil {
				t.Fatalf("片段 %s 提取失败: %v", path, err)
			}
			if len(items) < 1 {
				t.Fatalf("片段 %s 没有提取到任何条目", path)
			}
			for _, item := range items {
				if !universityDate.MatchString(item.Date) {
					t.Errorf("条目日期不是 YYYY-MM-DD: %q（%s）", item.Date, item.Title)
				}
				if item.DateSource != "text" && item.DateSource != "url" {
					t.Errorf("条目日期来源非法: %q（%s）", item.DateSource, item.Title)
				}
				for _, word := range universityNavWords {
					if strings.Contains(item.Title, word) {
						t.Errorf("标题含导航词 %q: %s", word, item.Title)
					}
				}
				parsed, err := url.Parse(item.URL)
				if err != nil {
					t.Fatalf("条目链接无法解析: %s", item.URL)
				}
				host := strings.ToLower(parsed.Hostname())
				if host != "seu.edu.cn" && !strings.HasSuffix(host, ".seu.edu.cn") {
					t.Errorf("条目链接不在 seu.edu.cn 域名下: %s", item.URL)
				}
				if item.Source != source.ID || item.Category != source.Category {
					t.Errorf("条目归属错误: %+v", item)
				}
			}
		})
	}
}

// TestUniversityFixturesCoverEverySource 保证每个登记的源都有一份离线片段，
// 也保证片段目录里没有多余的孤儿文件。
func TestUniversityFixturesCoverEverySource(t *testing.T) {
	sources := loadUniversityBatch(t)
	want := map[string]bool{}
	for _, source := range sources {
		want[source.ID+".html"] = true
	}
	entries, err := os.ReadDir(universityFixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !want[entry.Name()] {
			t.Errorf("片段目录里有未登记的文件: %s", entry.Name())
		}
		delete(want, entry.Name())
	}
	for name := range want {
		t.Errorf("缺少片段: %s", name)
	}
}
