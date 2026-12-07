package notice

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

const listPage = `<html><body><ul>
  <li><span class="news_title"><a href="/2026/1201/c1a11/page.htm" title="第一篇通知标题">第一篇通知标题</a></span><span class="news_meta">2026-12-01</span></li>
  <li><span class="news_title"><a href="/2026/1130/c1a10/page.htm" title="第二篇通知标题">第二篇通知标题</a></span><span class="news_meta">2026-11-30</span></li>
</ul></body></html>`

const secondPage = `<html><body><ul>
  <li><span class="news_title"><a href="/2026/1120/c1a9/page.htm" title="第三篇通知标题">第三篇通知标题</a></span><span class="news_meta">2026-11-20</span></li>
</ul></body></html>`

func TestFetchAllCollectsPagesInOrder(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Path == "/list2.htm" {
			fmt.Fprint(w, secondPage)
			return
		}
		fmt.Fprint(w, listPage)
	}))
	defer server.Close()

	source := mustSource(t, Source{
		ID: "site", Name: "测试站点", Category: "教务",
		URL: server.URL + "/list.htm", Evidence: EvidenceRead,
		Pages: 2, PageTemplate: server.URL + "/list{n}.htm",
	})
	results := FetchAll(context.Background(), Options{Sources: []Source{source}, Concurrency: 2})
	if len(results) != 1 || !results[0].OK() {
		t.Fatalf("unexpected results: %+v", results)
	}
	result := results[0]
	if result.Pages != 2 || result.Count != 3 || requests.Load() != 2 {
		t.Fatalf("unexpected page handling: %+v (requests %d)", result, requests.Load())
	}
	if result.Items[0].Date != "2026-12-01" || result.Items[2].Date != "2026-11-20" {
		t.Fatalf("items must be newest first: %+v", result.Items)
	}
}

func TestFetchAllReportsFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/broken.htm":
			w.WriteHeader(http.StatusInternalServerError)
		case "/empty.htm":
			fmt.Fprint(w, `<html><body><a href="/list.htm">通知公告</a></body></html>`)
		case "/list.htm":
			fmt.Fprint(w, listPage)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	sources := []Source{
		mustSource(t, Source{ID: "broken", Name: "报错源", Category: "其他", URL: server.URL + "/broken.htm", Evidence: EvidenceSeen}),
		mustSource(t, Source{ID: "empty", Name: "空源", Category: "其他", URL: server.URL + "/empty.htm", Evidence: EvidenceSeen}),
		mustSource(t, Source{ID: "good", Name: "正常源", Category: "其他", URL: server.URL + "/list.htm", Evidence: EvidenceRead}),
	}
	results := FetchAll(context.Background(), Options{Sources: sources, Concurrency: 3})
	if len(results) != 3 {
		t.Fatalf("result order must follow sources: %+v", results)
	}
	if results[0].State != StateHTTPError || !strings.Contains(results[0].Message, "500") {
		t.Fatalf("http failure not reported: %+v", results[0])
	}
	if results[1].State != StateParseEmpty || results[1].Count != 0 {
		t.Fatalf("empty page must be a failure, not an empty list: %+v", results[1])
	}
	if !results[2].OK() || results[2].Count != 2 {
		t.Fatalf("good source failed: %+v", results[2])
	}
}

func TestFetchAllReportsTimeoutAndBadSource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		fmt.Fprint(w, listPage)
	}))
	defer server.Close()

	sources := []Source{
		mustSource(t, Source{ID: "slow", Name: "慢源", Category: "其他", URL: server.URL + "/list.htm", Evidence: EvidenceSeen}),
		mustSource(t, Source{
			ID: "bad", Name: "坏模板", Category: "其他", URL: server.URL + "/list.htm",
			Evidence: EvidenceSeen, Pages: 2, PageTemplate: "/relative/{n}.htm",
		}),
	}
	results := FetchAll(context.Background(), Options{Sources: sources, Timeout: 50 * time.Millisecond})
	if results[0].State != StateTimeout {
		t.Fatalf("want timeout, got %+v", results[0])
	}
	if results[1].State != StateBadSource || !strings.Contains(results[1].Message, "第 2 页") {
		t.Fatalf("want bad_source, got %+v", results[1])
	}
}

func TestFetchAllDecodesGBK(t *testing.T) {
	body := `<html><head><meta charset="gbk"></head><body><ul>
	  <li><span class="news_meta">2026-12-02</span><a href="/2026/1202/c1a12/page.htm" title="中文标题不乱码">中文标题不乱码</a></li>
	</ul></body></html>`
	encoded, _, err := transform.Bytes(simplifiedchinese.GBK.NewEncoder(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write(encoded)
	}))
	defer server.Close()
	source := mustSource(t, Source{ID: "gbk", Name: "GBK 源", Category: "其他", URL: server.URL + "/list.htm", Evidence: EvidenceSeen})
	results := FetchAll(context.Background(), Options{Sources: []Source{source}})
	if !results[0].OK() || len(results[0].Items) != 1 {
		t.Fatalf("gbk page not parsed: %+v", results[0])
	}
	if results[0].Items[0].Title != "中文标题不乱码" || results[0].Items[0].Date != "2026-12-02" {
		t.Fatalf("unexpected item: %+v", results[0].Items[0])
	}
}

func TestDecodeUsesForcedEncoding(t *testing.T) {
	if got := string(decode([]byte("plain"), "text/html", "")); got != "plain" {
		t.Fatalf("utf-8 body must pass through: %q", got)
	}
	if got := string(decode([]byte("plain"), "text/html; charset=GB2312", "")); got != "plain" {
		t.Fatalf("ascii body must survive gbk decode: %q", got)
	}
}

func TestFetchAllHonoursCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		fmt.Fprint(w, listPage)
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	source := mustSource(t, Source{ID: "site", Name: "站点", Category: "其他", URL: server.URL + "/list.htm", Evidence: EvidenceSeen})
	results := FetchAll(ctx, Options{Sources: []Source{source}})
	if results[0].OK() {
		t.Fatalf("cancelled fetch must not report ok: %+v", results[0])
	}
}

func TestFetchAllHonoursMaxItems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, listPage)
	}))
	defer server.Close()
	source := mustSource(t, Source{
		ID: "capped", Name: "受限源", Category: "其他",
		URL: server.URL + "/list.htm", Evidence: EvidenceRead, MaxItems: 1,
	})
	results := FetchAll(context.Background(), Options{Sources: []Source{source}})
	if !results[0].OK() || results[0].Count != 1 || len(results[0].Items) != 1 {
		t.Fatalf("max_items ignored: %+v", results[0])
	}
	if results[0].Items[0].Date != "2026-12-01" {
		t.Fatalf("max_items must keep the newest item: %+v", results[0].Items[0])
	}
}

func TestFetchAllDropsFutureDates(t *testing.T) {
	future := time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	page := fmt.Sprintf(`<html><body><ul>
	  <li><span class="news_meta">%s</span><a href="/2026/1201/c1a11/page.htm" title="标题里的年份把日期带到未来">标题里的年份把日期带到未来</a></li>
	  <li><span class="news_meta">%s</span><a href="/2099/0101/c1a12/page.htm" title="路径也在未来的条目标题">路径也在未来的条目标题</a></li>
	  <li><span class="news_meta">2026-12-01</span><a href="/2026/1201/c1a13/page.htm" title="正常条目的标题">正常条目的标题</a></li>
	</ul></body></html>`, future, future)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	}))
	defer server.Close()
	source := mustSource(t, Source{ID: "site", Name: "站点", Category: "其他", URL: server.URL + "/list.htm", Evidence: EvidenceRead})
	results := FetchAll(context.Background(), Options{Sources: []Source{source}})
	result := results[0]
	if !result.OK() || result.Count != 2 || result.FutureDropped != 1 {
		t.Fatalf("未来日期处理不对: %+v", result)
	}
	for _, item := range result.Items {
		if item.Date > campusToday() {
			t.Fatalf("不该留下未来日期: %+v", item)
		}
	}
	var fallback bool
	for _, item := range result.Items {
		if item.URL == server.URL+"/2026/1201/c1a11/page.htm" {
			fallback = item.Date == "2026-12-01" && item.DateSource == "url"
		}
	}
	if !fallback {
		t.Fatalf("文字日期在未来时应改用路径日期: %+v", result.Items)
	}
}
