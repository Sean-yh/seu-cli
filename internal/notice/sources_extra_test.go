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

// extraBatchFile 是解析器补强后新增的一批源：标题子元素、「日 + 年-月」日期、
// 以及只发在微信公众号的学院讲座。
const extraBatchFile = "sources/70-extra.json"

var (
	extraDate     = regexp.MustCompile(`^20\d{2}-\d{2}-\d{2}$`)
	extraNavWords = []string{"首页", "更多", "下一页", "上一页", "English", "中文", "返回", "登录"}
)

func loadExtraBatch(t *testing.T) []Source {
	t.Helper()
	raw, err := embeddedSources.ReadFile(extraBatchFile)
	if err != nil {
		t.Fatalf("读取 %s: %v", extraBatchFile, err)
	}
	var file sourceFile
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		t.Fatalf("解析 %s: %v", extraBatchFile, err)
	}
	if file.Batch != "extra" {
		t.Fatalf("batch 应为 extra，实际为 %q", file.Batch)
	}
	sources := make([]Source, 0, len(file.Sources))
	for _, source := range file.Sources {
		if err := source.validate(); err != nil {
			t.Fatalf("通知源 %s: %v", source.ID, err)
		}
		sources = append(sources, source)
	}
	if len(sources) == 0 {
		t.Fatal("70-extra.json 没有登记任何通知源")
	}
	return sources
}

func TestExtraSourcesLoad(t *testing.T) {
	dir := t.TempDir()
	raw, err := embeddedSources.ReadFile(extraBatchFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "70-extra.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSources(dir)
	if err != nil {
		t.Fatalf("LoadSources 拒绝 70-extra.json: %v", err)
	}
	if len(loaded) != len(loadExtraBatch(t)) {
		t.Fatalf("LoadSources 返回 %d 个源，清单里是 %d 个", len(loaded), len(loadExtraBatch(t)))
	}
}

func TestExtraSourcesDoNotCollide(t *testing.T) {
	all, err := LoadSources("")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]int{}
	urls := map[string]string{}
	for _, source := range all {
		ids[source.ID]++
		urls[source.URL] = source.ID
	}
	for _, source := range loadExtraBatch(t) {
		if ids[source.ID] != 1 {
			t.Fatalf("通知源 ID %s 出现 %d 次", source.ID, ids[source.ID])
		}
		if owner, ok := urls[source.URL]; ok && owner != source.ID {
			t.Fatalf("源 %s 与 %s 登记了同一个列表页 %s", source.ID, owner, source.URL)
		}
		if source.Evidence != EvidenceRead {
			t.Fatalf("源 %s 只有 %q", source.ID, source.Evidence)
		}
	}
}

func TestExtraSourcesExtractFromFixtures(t *testing.T) {
	for _, source := range loadExtraBatch(t) {
		t.Run(source.ID, func(t *testing.T) {
			path := filepath.Join("testdata", "extra", source.ID+".html")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("缺少离线样例 %s: %v", path, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("样例 %s 有 %d 字节，超过 30KB 上限", path, len(body))
			}
			items, undated, err := Extract(source.URL, body, source)
			if err != nil {
				t.Fatalf("从 %s 提取失败（无日期 %d 条）: %v", path, undated, err)
			}
			if len(items) < 3 {
				t.Fatalf("源 %s 至少要提取到 3 条，实际 %d 条", source.ID, len(items))
			}
			seen := map[string]bool{}
			for _, item := range items {
				if !extraDate.MatchString(item.Date) {
					t.Fatalf("条目日期不是 YYYY-MM-DD: %+v", item)
				}
				if item.DateSource != "text" && item.DateSource != "url" {
					t.Fatalf("条目日期来源不明: %+v", item)
				}
				if utf8Len(item.Title) < 4 || utf8Len(item.Title) > 200 {
					t.Fatalf("标题长度不合规: %+v", item)
				}
				for _, word := range extraNavWords {
					if strings.Contains(item.Title, word) {
						t.Fatalf("标题里混进了导航词 %q: %+v", word, item)
					}
				}
				parsed, err := url.Parse(item.URL)
				if err != nil {
					t.Fatalf("条目链接无法解析: %+v", item)
				}
				host := strings.ToLower(parsed.Hostname())
				campus := host == "seu.edu.cn" || strings.HasSuffix(host, ".seu.edu.cn")
				if !campus && !hostAllowed(parsed, source) {
					t.Fatalf("条目链接既不在 seu.edu.cn 也不在 allow_hosts: %+v", item)
				}
				if seen[item.URL] {
					t.Fatalf("同一链接被提取了两次: %s", item.URL)
				}
				seen[item.URL] = true
			}
		})
	}
}

func TestExtraSourcesEverySourceHasFixture(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("testdata", "extra"))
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
	for _, source := range loadExtraBatch(t) {
		if !fixtures[source.ID] {
			t.Fatalf("源 %s 没有对应的离线样例", source.ID)
		}
		delete(fixtures, source.ID)
	}
	for id := range fixtures {
		t.Fatalf("样例 %s 没有对应的通知源", id)
	}
}

// TestExtraWechatSourcesNeedAllowHosts 保证放行站外域名是显式选择：放行后确实抓到公众号链接，
// 不放行时一条都不能有。
func TestExtraWechatSourcesNeedAllowHosts(t *testing.T) {
	for _, source := range loadExtraBatch(t) {
		if len(source.AllowHosts) == 0 {
			continue
		}
		body, err := os.ReadFile(filepath.Join("testdata", "extra", source.ID+".html"))
		if err != nil {
			t.Fatal(err)
		}
		items, _, err := Extract(source.URL, body, source)
		if err != nil {
			t.Fatalf("源 %s 放行了 allow_hosts 却提取失败: %v", source.ID, err)
		}
		wechat := 0
		for _, item := range items {
			if strings.Contains(item.URL, "mp.weixin.qq.com") {
				wechat++
			}
		}
		if wechat == 0 {
			t.Fatalf("源 %s 放行了微信公众号却一条都没抓到", source.ID)
		}
		plain := source
		plain.AllowHosts = nil
		plainItems, _, _ := Extract(plain.URL, body, plain)
		for _, item := range plainItems {
			if strings.Contains(item.URL, "mp.weixin.qq.com") {
				t.Fatalf("源 %s 不放行 allow_hosts 时不该抓到微信公众号链接: %s", source.ID, item.URL)
			}
		}
	}
}

func utf8Len(value string) int { return len([]rune(value)) }
