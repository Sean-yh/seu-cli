package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// noticeFixture 起一个本地站点，日期按上海时间今天往前排，覆盖窗口筛选。
func noticeFixture(t *testing.T) (*httptest.Server, string, string) {
	t.Helper()
	shanghai, err := time.LoadLocation(campusTimezone)
	if err != nil {
		t.Fatal(err)
	}
	today := time.Now().In(shanghai)
	day := func(offset int) string { return today.AddDate(0, 0, -offset).Format("2006-01-02") }
	lecture := day(1)
	notice := day(3)
	old := day(40)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/lectures.htm":
			fmt.Fprintf(w, `<html><body><ul>
			  <li><span class="news_meta">%s</span><a href="/2026/1201/c1a11/page.htm" title="本周学术讲座预告">本周学术讲座预告</a></li>
			  <li><span class="news_meta">%s</span><a href="/2026/1101/c1a12/page.htm" title="很久以前的讲座预告">很久以前的讲座预告</a></li>
			</ul></body></html>`, lecture, old)
		case "/notices.htm":
			fmt.Fprintf(w, `<html><body><ul>
			  <li><span class="news_meta">%s</span><a href="/2026/1202/c2a21/page.htm" title="关于期末考试安排的通知">关于期末考试安排的通知</a></li>
			</ul></body></html>`, notice)
		case "/broken.htm":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	dir := t.TempDir()
	body := fmt.Sprintf(`{"batch":"test","sources":[
	  {"id":"test-lectures","name":"测试 讲座栏目","category":"讲座","url":"%s/lectures.htm","evidence":"cli_read"},
	  {"id":"test-notices","name":"测试 通知栏目","category":"教务","url":"%s/notices.htm","evidence":"cli_read"},
	  {"id":"test-broken","name":"测试 坏源","category":"其他","url":"%s/broken.htm","evidence":"entry_seen"}
	]}`, server.URL, server.URL, server.URL)
	if err := os.WriteFile(filepath.Join(dir, "sources.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return server, dir, day(0)
}

func TestNoticeSources(t *testing.T) {
	_, dir, _ := noticeFixture(t)
	all := readResult(t, 0, "notices", "sources", "--sources-dir", dir)
	if all["count"] != float64(3) || all["total"] != float64(3) {
		t.Fatalf("unexpected source listing: %v", all)
	}
	categories, ok := all["categories"].([]any)
	if !ok || len(categories) < 5 || categories[0] != "讲座" {
		t.Fatalf("categories must be exposed for agents: %v", all["categories"])
	}
	filtered := readResult(t, 0, "notices", "sources", "--sources-dir", dir, "--category", "讲座")
	if filtered["count"] != float64(1) {
		t.Fatalf("category filter ignored: %v", filtered)
	}
	keyword := readResult(t, 0, "notices", "sources", "坏源", "--sources-dir", dir)
	if keyword["count"] != float64(1) {
		t.Fatalf("keyword filter ignored: %v", keyword)
	}
	miss := readResult(t, 0, "notices", "sources", "不存在的源", "--sources-dir", dir)
	if miss["count"] != float64(0) {
		t.Fatalf("unknown keyword must return nothing: %v", miss)
	}
	if code, _, _ := invoke("notices", "sources", "--sources-dir", dir, "--category", "八卦"); code != 2 {
		t.Fatal("accepted an unknown category")
	}
	if code, _, _ := invoke("notices", "sources", "--sources-dir", filepath.Join(dir, "missing")); code != 1 {
		t.Fatal("missing source directory must fail")
	}
}

func TestNoticeSchema(t *testing.T) {
	group := readResult(t, 0, "schema", "notices")
	commands := group["commands"].([]any)
	if len(commands) != 5 {
		t.Fatalf("unexpected notices subcommands: %v", commands)
	}
	fetch := readResult(t, 0, "schema", "notices", "fetch")
	if fetch["authentication"] != "none" || fetch["effect"] != "read" {
		t.Fatalf("public notices must not need a session: %v", fetch)
	}
	sync := readResult(t, 0, "schema", "notices", "sync")
	if sync["effect"] != "write_local_state" || sync["authentication"] != "none" {
		t.Fatalf("sync must declare its local write: %v", sync)
	}
}

func TestNoticeFetchFiltersAndReportsFailures(t *testing.T) {
	_, dir, today := noticeFixture(t)
	all := readResult(t, 0, "notices", "fetch", "--sources-dir", dir, "--source", "test-lectures", "--source", "test-notices")
	if all["state"] != "ok" || all["count"] != float64(3) {
		t.Fatalf("unexpected fetch: state %v count %v", all["state"], all["count"])
	}
	items := all["items"].([]any)
	first := object(items[0].(map[string]any))
	if first["category"] != "讲座" || first["date_source"] != "text" || first["id"] == "" {
		t.Fatalf("unexpected first item: %v", first)
	}

	week := readResult(t, 0, "notices", "fetch", "--sources-dir", dir, "--source", "test-lectures", "--days", "7")
	if week["count"] != float64(1) {
		t.Fatalf("date window ignored: %v", week["count"])
	}
	window := week["window"].(map[string]any)
	if window["to"] != today || window["timezone"] != campusTimezone {
		t.Fatalf("unexpected window: %v", window)
	}

	keyword := readResult(t, 0, "notices", "fetch", "--sources-dir", dir, "--keyword", "期末考试")
	if keyword["count"] != float64(1) {
		t.Fatalf("keyword filter ignored: %v", keyword)
	}

	limited := readResult(t, 0, "notices", "fetch", "--sources-dir", dir, "--source", "test-lectures", "--limit", "1")
	if limited["count"] != float64(1) {
		t.Fatalf("limit ignored: %v", limited)
	}

	partial := readResult(t, 0, "notices", "fetch", "--sources-dir", dir)
	if partial["state"] != "partial" {
		t.Fatalf("a failing source must degrade the state: %v", partial["state"])
	}
	failures := partial["errors"].([]any)
	if len(failures) != 1 || object(failures[0].(map[string]any))["source"] != "test-broken" {
		t.Fatalf("failing source not reported: %v", failures)
	}
	if object(failures[0].(map[string]any))["state"] != "http_error" {
		t.Fatalf("unexpected failure state: %v", failures[0])
	}

	broken := readResult(t, 1, "notices", "fetch", "--sources-dir", dir, "--source", "test-broken")
	if broken["state"] != "error" || broken["count"] != float64(0) {
		t.Fatalf("a source that yields nothing must not look successful: %v", broken)
	}
}

func TestNoticeFetchRejectsBadFlags(t *testing.T) {
	_, dir, _ := noticeFixture(t)
	if code, _, _ := invoke("notices", "fetch", "--sources-dir", dir, "--days", "-1"); code != 2 {
		t.Fatal("accepted a negative window")
	}
	if code, _, _ := invoke("notices", "fetch", "--sources-dir", dir, "--since", "2026-13-01"); code != 2 {
		t.Fatal("accepted an invalid date")
	}
	if code, _, _ := invoke("notices", "fetch", "--sources-dir", dir, "--since", "2026-12-01", "--days", "3"); code != 2 {
		t.Fatal("accepted both --since and --days")
	}
	if code, _, _ := invoke("notices", "fetch", "--sources-dir", dir, "--source", "missing"); code != 1 {
		t.Fatal("accepted an unknown source id")
	}
	if code, _, _ := invoke("notices", "fetch", "--sources-dir", dir, "--concurrency", "99"); code != 2 {
		t.Fatal("accepted an unreasonable concurrency")
	}
}

func TestNoticeSyncListAndDigest(t *testing.T) {
	_, dir, _ := noticeFixture(t)
	state := t.TempDir()

	empty := readResult(t, 0, "notices", "list", "--state-dir", state)
	if empty["count"] != float64(0) || empty["note"] == nil {
		t.Fatalf("empty state must explain itself: %v", empty)
	}

	first := readResult(t, 0, "notices", "sync", "--sources-dir", dir, "--state-dir", state,
		"--source", "test-lectures", "--source", "test-notices")
	if first["new_count"] != float64(3) || first["stored_count"] != float64(3) {
		t.Fatalf("unexpected first sync: new %v stored %v", first["new_count"], first["stored_count"])
	}
	stateFile := first["state_file"].(string)
	if _, err := os.Stat(stateFile); err != nil {
		t.Fatalf("sync must write state: %v", err)
	}

	second := readResult(t, 0, "notices", "sync", "--sources-dir", dir, "--state-dir", state,
		"--source", "test-lectures", "--source", "test-notices")
	if second["new_count"] != float64(0) || len(second["new_items"].([]any)) != 0 {
		t.Fatalf("repeat sync must report nothing new: %v", second["new_count"])
	}

	stored := readResult(t, 0, "notices", "list", "--state-dir", state, "--days", "7")
	if stored["scope"] != "stored" || stored["count"] != float64(2) {
		t.Fatalf("stored list ignored the window: %v", stored)
	}
	byCategory := readResult(t, 0, "notices", "list", "--state-dir", state, "--category", "讲座")
	if byCategory["count"] != float64(2) {
		t.Fatalf("stored list ignored the category: %v", byCategory)
	}

	digest := readResult(t, 0, "notices", "digest", "--sources-dir", dir, "--source", "test-lectures", "--source", "test-notices")
	if digest["scope"] != "live_digest" || digest["total"] != float64(2) {
		t.Fatalf("digest must default to a 7 day window: %v", digest)
	}
	groups := digest["groups"].([]any)
	if len(groups) != 2 {
		t.Fatalf("digest must group by category: %v", groups)
	}
	lectureGroup := object(groups[0].(map[string]any))
	if lectureGroup["category"] != "讲座" || lectureGroup["count"] != float64(1) {
		t.Fatalf("unexpected first group: %v", lectureGroup)
	}
	sources := lectureGroup["sources"].([]any)
	if len(sources) != 1 || object(sources[0].(map[string]any))["source"] != "test-lectures" {
		t.Fatalf("group must name its source: %v", sources)
	}

	storedDigest := readResult(t, 0, "notices", "digest", "--stored", "--state-dir", state)
	if storedDigest["scope"] != "stored_digest" || storedDigest["total"] != float64(2) {
		t.Fatalf("stored digest unexpected: %v", storedDigest)
	}
	if code, _, _ := invoke("notices", "digest", "--stored", "--state-dir", state, "--category", "八卦"); code != 2 {
		t.Fatal("accepted an unknown category")
	}
}

func TestNoticeStateIsPrivate(t *testing.T) {
	_, dir, _ := noticeFixture(t)
	state := filepath.Join(t.TempDir(), "state")
	readResult(t, 0, "notices", "sync", "--sources-dir", dir, "--state-dir", state, "--source", "test-notices")
	info, err := os.Stat(filepath.Join(state, "notices.json"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("notice state must stay owner-only: %v", info.Mode().Perm())
	}
	raw, err := os.ReadFile(filepath.Join(state, "notices.json"))
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["version"] != float64(1) {
		t.Fatalf("unexpected state version: %v", decoded["version"])
	}
}
