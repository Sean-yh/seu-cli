package notice

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestStoreLoadMissingAndRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested")
	store := Open(dir)
	empty, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(empty.Items) != 0 || empty.Sources == nil {
		t.Fatalf("missing state must load as empty: %+v", empty)
	}
	empty.Items = append(empty.Items, Item{ID: "a", Source: "s", Title: "标题", URL: "https://x.seu.edu.cn/a", Date: "2026-12-01", DateSource: "text"})
	if err := store.Save(empty); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("state file must be owner-only: %v", info.Mode().Perm())
		}
	}
	directory, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if directory.Mode().Perm() != 0o700 {
			t.Fatalf("state directory must be owner-only: %v", directory.Mode().Perm())
		}
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Items) != 1 || loaded.Items[0].ID != "a" || loaded.Updated == "" {
		t.Fatalf("round trip lost data: %+v", loaded)
	}
}

func TestStoreLoadRejectsCorruptState(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, stateFileName), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir).Load(); err == nil {
		t.Fatal("accepted a corrupt state file")
	}
}

func TestStateDirHonoursEnvironment(t *testing.T) {
	t.Setenv("SEU_CLI_STATE_DIR", "/tmp/seu-cli-state-test")
	if got := StateDir(); got != "/tmp/seu-cli-state-test" {
		t.Fatalf("unexpected state dir: %s", got)
	}
	if got := Open("").Path(); got != filepath.Join("/tmp/seu-cli-state-test", stateFileName) {
		t.Fatalf("unexpected state path: %s", got)
	}
}

func TestMergeAddsAndUpdates(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	current := &state{Version: stateVersion, Sources: map[string]sourceState{}}
	first := Result{
		SourceID: "s", SourceName: "源", Category: "讲座", State: StateOK, Count: 2,
		Items: []Item{
			{ID: "1", Source: "s", SourceName: "源", Category: "讲座", Title: "旧标题", URL: "https://x.seu.edu.cn/1", Date: "2026-12-01", DateSource: "text"},
			{ID: "2", Source: "s", SourceName: "源", Category: "讲座", Title: "第二条", URL: "https://x.seu.edu.cn/2", Date: "2026-12-02", DateSource: "text"},
		},
	}
	added := current.Merge([]Result{first}, now)
	if len(added) != 2 || len(current.Items) != 2 {
		t.Fatalf("unexpected merge: added %d, stored %d", len(added), len(current.Items))
	}
	if current.Items[0].FirstSeen == "" {
		t.Fatal("new items must record first_seen")
	}
	if current.Sources["s"].State != StateOK || current.Sources["s"].Count != 2 {
		t.Fatalf("source state not recorded: %+v", current.Sources)
	}

	second := Result{
		SourceID: "s", SourceName: "源", Category: "讲座", State: StateOK, Count: 2,
		Items: []Item{
			{ID: "1", Source: "s", SourceName: "源", Category: "讲座", Title: "新标题", URL: "https://x.seu.edu.cn/1", Date: "2026-12-03", DateSource: "text"},
			{ID: "3", Source: "s", SourceName: "源", Category: "讲座", Title: "第三条", URL: "https://x.seu.edu.cn/3", Date: "2026-12-04", DateSource: "text"},
		},
	}
	added = current.Merge([]Result{second}, now.Add(time.Hour))
	if len(added) != 1 || added[0].ID != "3" {
		t.Fatalf("only genuinely new items may be reported: %+v", added)
	}
	if len(current.Items) != 3 {
		t.Fatalf("unexpected stored count: %d", len(current.Items))
	}
	for _, item := range current.Items {
		if item.ID == "1" && (item.Title != "新标题" || item.Date != "2026-12-03") {
			t.Fatalf("known item not refreshed: %+v", item)
		}
	}
	if current.Items[0].Date != "2026-12-04" {
		t.Fatalf("stored items must stay newest first: %+v", current.Items)
	}
}

func TestMergeRecordsFailures(t *testing.T) {
	now := time.Now()
	current := &state{Version: stateVersion, Sources: map[string]sourceState{}}
	current.Merge([]Result{{
		SourceID: "broken", SourceName: "坏源", Category: "其他",
		State: StateParseEmpty, Message: "页面结构无法核验",
	}}, now)
	recorded := current.Sources["broken"]
	if recorded.State != StateParseEmpty || recorded.Message == "" || recorded.LastSync == "" {
		t.Fatalf("failure not recorded: %+v", recorded)
	}
}

func TestPruneDropsOldItems(t *testing.T) {
	now := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	stale := now.AddDate(0, 0, -(retentionDays + 30)).Format("2006-01-02")
	current := &state{
		Version: stateVersion,
		Sources: map[string]sourceState{},
		Items: []Item{
			{ID: "old", Source: "s", Title: "旧", URL: "https://x.seu.edu.cn/old", Date: stale, FirstSeen: stale + "T00:00:00Z"},
			{ID: "fresh", Source: "s", Title: "新", URL: "https://x.seu.edu.cn/new", Date: "2026-12-01", FirstSeen: "2026-12-01T00:00:00Z"},
		},
	}
	current.Merge(nil, now)
	if len(current.Items) != 1 || current.Items[0].ID != "fresh" {
		t.Fatalf("stale item not pruned: %+v", current.Items)
	}
}

func TestPruneKeepsRecentItemsWithoutDate(t *testing.T) {
	now := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	current := &state{
		Version: stateVersion,
		Sources: map[string]sourceState{},
		Items:   []Item{{ID: "undated", Source: "s", Title: "无日期", URL: "https://x.seu.edu.cn/u", FirstSeen: now.Format(time.RFC3339)}},
	}
	current.Merge(nil, now)
	if len(current.Items) != 1 {
		t.Fatalf("recently seen items must survive pruning: %+v", current.Items)
	}
}

func TestSavedStateIsReadableJSON(t *testing.T) {
	dir := t.TempDir()
	store := Open(dir)
	current, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	current.Merge([]Result{{
		SourceID: "s", SourceName: "源", Category: "讲座", State: StateOK, Count: 1,
		Items: []Item{{ID: "1", Source: "s", SourceName: "源", Category: "讲座", Title: "标题", URL: "https://x.seu.edu.cn/1", Date: "2026-12-01", DateSource: "text"}},
	}}, time.Now())
	if err := store.Save(current); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["version"] != float64(stateVersion) || decoded["updated"] == "" {
		t.Fatalf("unexpected state file: %v", decoded)
	}
}
