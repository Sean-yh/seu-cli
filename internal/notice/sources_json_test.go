package notice

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const jsonBatchFile = "sources/80-json.json"

var jsonDate = regexp.MustCompile(`^20\d{2}-\d{2}-\d{2}$`)

func loadJSONBatch(t *testing.T) []Source {
	t.Helper()
	raw, err := embeddedSources.ReadFile(jsonBatchFile)
	if err != nil {
		t.Fatalf("读取 %s: %v", jsonBatchFile, err)
	}
	var file sourceFile
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		t.Fatalf("解析 %s: %v", jsonBatchFile, err)
	}
	if file.Batch != "json" {
		t.Fatalf("batch 应为 json，实际为 %q", file.Batch)
	}
	sources := make([]Source, 0, len(file.Sources))
	for _, source := range file.Sources {
		if err := source.validate(); err != nil {
			t.Fatalf("通知源 %s: %v", source.ID, err)
		}
		if source.Format != "json" {
			t.Fatalf("源 %s 应为 json 源", source.ID)
		}
		sources = append(sources, source)
	}
	if len(sources) == 0 {
		t.Fatal("80-json.json 没有登记任何通知源")
	}
	return sources
}

func TestJSONSourcesLoad(t *testing.T) {
	dir := t.TempDir()
	raw, err := embeddedSources.ReadFile(jsonBatchFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "80-json.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSources(dir)
	if err != nil {
		t.Fatalf("LoadSources 拒绝 80-json.json: %v", err)
	}
	if len(loaded) != len(loadJSONBatch(t)) {
		t.Fatalf("LoadSources 返回 %d 个源，清单里是 %d 个", len(loaded), len(loadJSONBatch(t)))
	}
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
	for _, source := range loadJSONBatch(t) {
		if ids[source.ID] != 1 {
			t.Fatalf("通知源 ID %s 出现 %d 次", source.ID, ids[source.ID])
		}
		if owner, ok := urls[source.URL]; ok && owner != source.ID {
			t.Fatalf("源 %s 与 %s 登记了同一个地址 %s", source.ID, owner, source.URL)
		}
		if source.Evidence != EvidenceRead {
			t.Fatalf("源 %s 只有 %q", source.ID, source.Evidence)
		}
	}
}

func TestJSONSourcesExtractFromFixtures(t *testing.T) {
	for _, source := range loadJSONBatch(t) {
		t.Run(source.ID, func(t *testing.T) {
			path := filepath.Join("testdata", "json", source.ID+".json")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("缺少离线样例 %s: %v", path, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("样例 %s 有 %d 字节，超过 30KB 上限", path, len(body))
			}
			stats, err := extractJSON(source.URL, body, source)
			if err != nil {
				t.Fatalf("从 %s 提取失败: %v", path, err)
			}
			if len(stats.Items) < 1 {
				t.Fatalf("源 %s 至少要提取到 1 条", source.ID)
			}
			for _, item := range stats.Items {
				if !jsonDate.MatchString(item.Date) || item.DateSource != "text" {
					t.Fatalf("条目日期不对: %+v", item)
				}
				if len([]rune(item.Title)) < 4 {
					t.Fatalf("标题过短: %+v", item)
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
			}
		})
	}
}

func TestJSONSourcesEverySourceHasFixture(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("testdata", "json"))
	if err != nil {
		t.Fatal(err)
	}
	fixtures := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		fixtures[strings.TrimSuffix(entry.Name(), ".json")] = true
	}
	for _, source := range loadJSONBatch(t) {
		if !fixtures[source.ID] {
			t.Fatalf("源 %s 没有对应的离线样例", source.ID)
		}
		delete(fixtures, source.ID)
	}
	for id := range fixtures {
		t.Fatalf("样例 %s 没有对应的通知源", id)
	}
}

func TestExtractJSONFields(t *testing.T) {
	source := mustSource(t, Source{
		ID: "api", Name: "接口源", Category: "就业",
		URL: "https://api.seu.edu.cn/list", Evidence: EvidenceRead,
		Format: "json", ItemsPath: "object.rows", TitleField: "title", DateField: "releaseDate",
		URLField: "url", AllowHosts: []string{"mp.weixin.qq.com"},
	})
	body := []byte(`{"object":{"rows":[
	  {"title":"第一条通知标题","releaseDate":"2026-10-28 16:35","url":"/detail?id=1"},
	  {"title":"第二条通知标题","releaseDate":"2026-10-27","url":"https://mp.weixin.qq.com/s/abc"},
	  {"title":"没有日期的条目标题","url":"/detail?id=3"},
	  {"title":"没有链接的条目标题","releaseDate":"2026-10-26"},
	  {"title":"025-83792222","releaseDate":"2026-10-25","url":"/detail?id=5"},
	  {"title":"站外条目标题","releaseDate":"2026-10-24","url":"https://example.com/x"}
	]}}`)
	stats, err := extractJSON(source.URL, body, source)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Items) != 2 {
		t.Fatalf("只应保留两条合规条目: %+v", stats.Items)
	}
	if stats.Items[0].URL != "https://api.seu.edu.cn/detail?id=1" || stats.Items[0].Date != "2026-10-28" {
		t.Fatalf("相对链接或日期处理不对: %+v", stats.Items[0])
	}
	if stats.Undated != 2 || stats.TitleRejected != 2 {
		t.Fatalf("丢弃计数不对: %+v", stats)
	}
}

func TestExtractJSONUsesURLTemplate(t *testing.T) {
	source := mustSource(t, Source{
		ID: "api", Name: "接口源", Category: "其他",
		URL: "https://api.seu.edu.cn/ajax/list", Evidence: EvidenceRead,
		Format: "json", ItemsPath: "notices.rows", TitleField: "title", DateField: "date",
		IDField: "id", URLTemplate: "https://api.seu.edu.cn/detail.action?id={id}",
	})
	body := []byte(`{"notices":{"rows":[{"id":"abc 1","title":"通知标题在此","date":"2026-04-03"}]}}`)
	stats, err := extractJSON(source.URL, body, source)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Items) != 1 || stats.Items[0].URL != "https://api.seu.edu.cn/detail.action?id=abc+1" {
		t.Fatalf("url_template 没生效: %+v", stats.Items)
	}
}

func TestExtractJSONRejectsBrokenResponses(t *testing.T) {
	source := mustSource(t, Source{
		ID: "api", Name: "接口源", Category: "其他",
		URL: "https://api.seu.edu.cn/list", Evidence: EvidenceRead,
		Format: "json", ItemsPath: "object.rows", TitleField: "title", DateField: "date", URLField: "url",
	})
	for name, body := range map[string]string{
		"不是 JSON": `<html></html>`,
		"路径不存在":   `{"object":{}}`,
		"不是数组":    `{"object":{"rows":{}}}`,
		"没有合规条目":  `{"object":{"rows":[{"title":"标题够长但没有日期","url":"/x"}]}}`,
	} {
		if _, err := extractJSON(source.URL, []byte(body), source); err == nil {
			t.Fatalf("%s: 应当报错", name)
		}
	}
}

func TestSourceRejectsBadJSONConfig(t *testing.T) {
	base := Source{ID: "a", Name: "n", Category: "就业", URL: "https://a.seu.edu.cn/list", Evidence: EvidenceRead}
	cases := map[string]func(*Source){
		"未知 format":    func(s *Source) { s.Format = "xml" },
		"未知 method":    func(s *Source) { s.Format, s.Method = "json", "PUT" },
		"缺 items_path": func(s *Source) { s.Format = "json" },
		"缺链接来源":        func(s *Source) { s.Format, s.ItemsPath, s.TitleField, s.DateField = "json", "rows", "title", "date" },
		"模板缺 id": func(s *Source) {
			s.Format, s.ItemsPath, s.TitleField, s.DateField, s.URLTemplate = "json", "rows", "title", "date", "https://a/x"
		},
		"模板缺 id_field": func(s *Source) {
			s.Format, s.ItemsPath, s.TitleField, s.DateField, s.URLTemplate = "json", "rows", "title", "date", "https://a/x?id={id}"
		},
		"json 不支持翻页": func(s *Source) {
			s.Format, s.ItemsPath, s.TitleField, s.DateField, s.URLField, s.Pages, s.PageTemplate = "json", "rows", "title", "date", "url", 2, "https://a/{n}"
		},
		"json 不支持 href": func(s *Source) {
			s.Format, s.ItemsPath, s.TitleField, s.DateField, s.URLField, s.HrefPattern = "json", "rows", "title", "date", "url", "x"
		},
		"html 源写了接口字段": func(s *Source) { s.ItemsPath = "rows" },
	}
	for name, mutate := range cases {
		source := base
		mutate(&source)
		if err := source.validate(); err == nil {
			t.Fatalf("%s: 应当被拒绝", name)
		}
	}
}

func TestFetchAllPostsFormForJSONSource(t *testing.T) {
	var received url.Values
	var method string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		_ = r.ParseForm()
		received = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"object":{"rows":[{"title":"接口返回的通知标题","releaseDate":"2026-10-28 16:35","url":"/detail?id=1"}]}}`))
	}))
	defer server.Close()
	source := mustSource(t, Source{
		ID: "api", Name: "接口源", Category: "就业", URL: server.URL + "/list", Evidence: EvidenceRead,
		Format: "json", Method: "POST", Form: map[string]string{"categoryId": "abc", "pageNo": "1"},
		ItemsPath: "object.rows", TitleField: "title", DateField: "releaseDate", URLField: "url",
	})
	results := FetchAll(context.Background(), Options{Sources: []Source{source}})
	if !results[0].OK() || results[0].Count != 1 {
		t.Fatalf("JSON 源抓取失败: %+v", results[0])
	}
	if method != http.MethodPost || received.Get("categoryId") != "abc" || received.Get("pageNo") != "1" {
		t.Fatalf("表单没有按配置发出: %s %v", method, received)
	}
}
