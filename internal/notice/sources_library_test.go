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

// libraryBatchFile 是本批次通知源清单。测试直接读包内嵌文件，保证离线可跑。
const libraryBatchFile = "sources/40-library.json"

var libraryDate = regexp.MustCompile(`^20\d{2}-\d{2}-\d{2}$`)

// libraryNavWords 是列表页里不该被当成通知标题的导航词。
var libraryNavWords = []string{"首页", "更多", "下一页", "上一页", "English", "中文", "返回", "登录"}

func loadLibraryBatch(t *testing.T) []Source {
	t.Helper()
	raw, err := embeddedSources.ReadFile(libraryBatchFile)
	if err != nil {
		t.Fatalf("读取 %s: %v", libraryBatchFile, err)
	}
	var file sourceFile
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		t.Fatalf("解析 %s: %v", libraryBatchFile, err)
	}
	if file.Batch != "library" {
		t.Fatalf("batch 应为 library，实际为 %q", file.Batch)
	}
	if len(file.Sources) == 0 {
		t.Fatal("40-library.json 没有登记任何通知源")
	}
	sources := make([]Source, 0, len(file.Sources))
	for _, source := range file.Sources {
		if err := source.validate(); err != nil {
			t.Fatalf("通知源 %s: %v", source.ID, err)
		}
		sources = append(sources, source)
	}
	return sources
}

func TestLibrarySourcesLoadFromDirectory(t *testing.T) {
	raw, err := embeddedSources.ReadFile(libraryBatchFile)
	if err != nil {
		t.Fatalf("读取 %s: %v", libraryBatchFile, err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "40-library.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	sources, err := LoadSources(dir)
	if err != nil {
		t.Fatalf("LoadSources 拒绝 40-library.json: %v", err)
	}
	if len(sources) != len(loadLibraryBatch(t)) {
		t.Fatalf("LoadSources 返回 %d 个源，清单里是 %d 个", len(sources), len(loadLibraryBatch(t)))
	}
	for _, source := range sources {
		if source.Evidence != EvidenceRead {
			t.Fatalf("源 %s 只有 %q，登记进清单的源必须实测抓取过", source.ID, source.Evidence)
		}
		if !strings.Contains(source.URL, "seu.edu.cn") {
			t.Fatalf("源 %s 指向 seu.edu.cn 之外: %s", source.ID, source.URL)
		}
	}
}

func TestLibrarySourcesDoNotCollideWithOtherBatches(t *testing.T) {
	all, err := LoadSources("")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	urls := map[string]string{}
	for _, source := range all {
		counts[source.ID]++
		urls[source.URL] = source.ID
	}
	for _, source := range loadLibraryBatch(t) {
		if counts[source.ID] != 1 {
			t.Fatalf("通知源 ID %s 在内置清单里出现 %d 次，必须全局唯一", source.ID, counts[source.ID])
		}
		if owner, ok := urls[source.URL]; ok && owner != source.ID {
			t.Fatalf("源 %s 与 %s 登记了同一个列表页 %s", source.ID, owner, source.URL)
		}
	}
}

func TestLibrarySourcesExtractFromFixtures(t *testing.T) {
	for _, source := range loadLibraryBatch(t) {
		t.Run(source.ID, func(t *testing.T) {
			path := filepath.Join("testdata", "library", source.ID+".html")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("缺少离线样例 %s: %v", path, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("样例 %s 有 %d 字节，超过 30KB 上限", path, len(body))
			}
			items, undated, err := Extract(source.URL, body, source)
			if err != nil {
				t.Fatalf("从 %s 提取失败（丢弃无日期链接 %d 条）: %v", path, undated, err)
			}
			if len(items) < 1 {
				t.Fatalf("源 %s 至少要提取到 1 条，实际 %d 条", source.ID, len(items))
			}
			seen := map[string]bool{}
			for _, item := range items {
				if !libraryDate.MatchString(item.Date) {
					t.Fatalf("条目日期不是 YYYY-MM-DD: %+v", item)
				}
				if item.DateSource != "text" && item.DateSource != "url" {
					t.Fatalf("条目日期来源不明: %+v", item)
				}
				for _, word := range libraryNavWords {
					if strings.Contains(item.Title, word) {
						t.Fatalf("标题里混进了导航词 %q: %+v", word, item)
					}
				}
				parsed, err := url.Parse(item.URL)
				if err != nil {
					t.Fatalf("条目链接无法解析: %+v", item)
				}
				host := strings.ToLower(parsed.Hostname())
				if host != "seu.edu.cn" && !strings.HasSuffix(host, ".seu.edu.cn") {
					t.Fatalf("条目链接不在 seu.edu.cn 域内: %+v", item)
				}
				if item.Source != source.ID || item.Category != source.Category || item.SourceName != source.Name {
					t.Fatalf("条目没有带上源信息: %+v", item)
				}
				if seen[item.URL] {
					t.Fatalf("同一链接被提取了两次: %s", item.URL)
				}
				seen[item.URL] = true
			}
		})
	}
}

func TestLibrarySourcesEverySourceHasFixture(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("testdata", "library"))
	if err != nil {
		t.Fatal(err)
	}
	fixtures := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".html") {
			continue
		}
		fixtures[strings.TrimSuffix(entry.Name(), ".html")] = true
	}
	for _, source := range loadLibraryBatch(t) {
		if !fixtures[source.ID] {
			t.Fatalf("源 %s 没有对应的离线样例", source.ID)
		}
		delete(fixtures, source.ID)
	}
	for id := range fixtures {
		t.Fatalf("样例 %s 没有对应的通知源", id)
	}
}
