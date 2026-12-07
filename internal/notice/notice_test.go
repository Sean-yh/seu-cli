package notice

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadEmbeddedSources(t *testing.T) {
	sources, err := LoadSources("")
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) < 4 {
		t.Fatalf("embedded sources look truncated: %d", len(sources))
	}
	seen := map[string]bool{}
	urls := map[string]string{}
	for _, source := range sources {
		if seen[source.ID] {
			t.Fatalf("duplicate source id %q", source.ID)
		}
		seen[source.ID] = true
		if previous, duplicate := urls[source.URL]; duplicate {
			t.Fatalf("sources %q and %q register the same url %s", previous, source.ID, source.URL)
		}
		urls[source.URL] = source.ID
		if source.Name == "" || source.URL == "" || source.Evidence == "" {
			t.Fatalf("incomplete source: %+v", source)
		}
		if source.Note == "" {
			t.Fatalf("source %q must explain what it covers in note", source.ID)
		}
		if !strings.Contains(source.URL, "seu.edu.cn") {
			t.Fatalf("source %q points outside seu.edu.cn: %s", source.ID, source.URL)
		}
	}
	// 分类顺序即摘要分组顺序，源列表必须按分类、ID 稳定排序。
	for index := 1; index < len(sources); index++ {
		previous, current := sources[index-1], sources[index]
		if previous.Category > current.Category ||
			(previous.Category == current.Category && previous.ID >= current.ID) {
			t.Fatalf("sources are not sorted: %s then %s", previous.ID, current.ID)
		}
	}
}

func TestLoadSourcesFromDirectory(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.json", `{"batch":"a","sources":[
	  {"id":"one","name":"源一","category":"讲座","url":"https://a.seu.edu.cn/list.htm","evidence":"cli_read"}]}`)
	write("b.json", `{"batch":"b","sources":[
	  {"id":"two","name":"源二","category":"教务","url":"https://b.seu.edu.cn/list.htm","evidence":"entry_seen"}]}`)
	write("ignored.txt", `not json`)
	sources, err := LoadSources(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 2 || sources[0].ID != "two" || sources[1].ID != "one" {
		t.Fatalf("unexpected sources: %+v", sources)
	}
}

func TestLoadSourcesRejectsBadInput(t *testing.T) {
	cases := map[string]string{
		"未知字段":      `{"batch":"x","sources":[{"id":"a","name":"n","category":"讲座","url":"https://a.seu.edu.cn/","evidence":"cli_read","typo":1}]}`,
		"重复 ID":     `{"batch":"x","sources":[{"id":"a","name":"n","category":"讲座","url":"https://a.seu.edu.cn/","evidence":"cli_read"},{"id":"a","name":"m","category":"讲座","url":"https://b.seu.edu.cn/","evidence":"cli_read"}]}`,
		"未知分类":      `{"batch":"x","sources":[{"id":"a","name":"n","category":"八卦","url":"https://a.seu.edu.cn/","evidence":"cli_read"}]}`,
		"未知证据":      `{"batch":"x","sources":[{"id":"a","name":"n","category":"讲座","url":"https://a.seu.edu.cn/","evidence":"trusted"}]}`,
		"非 http 地址": `{"batch":"x","sources":[{"id":"a","name":"n","category":"讲座","url":"ftp://a.seu.edu.cn/","evidence":"cli_read"}]}`,
		"ID 大写":     `{"batch":"x","sources":[{"id":"Bad","name":"n","category":"讲座","url":"https://a.seu.edu.cn/","evidence":"cli_read"}]}`,
		"翻页缺模板":     `{"batch":"x","sources":[{"id":"a","name":"n","category":"讲座","url":"https://a.seu.edu.cn/","evidence":"cli_read","pages":3}]}`,
		"正则无效":      `{"batch":"x","sources":[{"id":"a","name":"n","category":"讲座","url":"https://a.seu.edu.cn/","evidence":"cli_read","href_pattern":"("}]}`,
	}
	for name, body := range cases {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "s.json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadSources(dir); err == nil {
			t.Fatalf("%s: accepted invalid source file", name)
		}
	}
	if _, err := LoadSources(t.TempDir()); err == nil {
		t.Fatal("accepted an empty source directory")
	}
	if _, err := LoadSources(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("accepted a missing source directory")
	}
}

func TestSelect(t *testing.T) {
	sources := []Source{
		{ID: "a", Name: "A", Category: "讲座"},
		{ID: "b", Name: "B", Category: "教务"},
		{ID: "c", Name: "C", Category: "讲座"},
	}
	all, err := Select(sources, nil, "")
	if err != nil || len(all) != 3 {
		t.Fatalf("unexpected selection: %+v, %v", all, err)
	}
	lectures, err := Select(sources, nil, "讲座")
	if err != nil || len(lectures) != 2 {
		t.Fatalf("unexpected category selection: %+v, %v", lectures, err)
	}
	one, err := Select(sources, []string{"b"}, "")
	if err != nil || len(one) != 1 || one[0].ID != "b" {
		t.Fatalf("unexpected id selection: %+v, %v", one, err)
	}
	none, err := Select(sources, []string{"b"}, "讲座")
	if err != nil || len(none) != 0 {
		t.Fatalf("id and category must both apply: %+v, %v", none, err)
	}
	if _, err := Select(sources, []string{"missing"}, ""); err == nil {
		t.Fatal("accepted an unknown source id")
	}
}

func TestSourceRejectsBadMaxItems(t *testing.T) {
	for _, limit := range []int{-1, 501} {
		source := Source{
			ID: "a", Name: "n", Category: "讲座",
			URL: "https://a.seu.edu.cn/list.htm", Evidence: EvidenceRead, MaxItems: limit,
		}
		if err := source.validate(); err == nil {
			t.Fatalf("accepted max_items %d", limit)
		}
	}
}
