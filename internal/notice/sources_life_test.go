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

// lifeSourceFile 是本批次（后勤、保卫与校园生活）登记的通知源文件。
const lifeSourceFile = "30-life.json"

// lifeNavTitles 是明显属于导航而不是通知的标题，fixture 里出现即说明提取错了链接。
var lifeNavTitles = []string{"首页", "更多", "下一页", "上一页", "尾页", "English", "中文", "返回", "登录"}

var (
	lifeDatePattern = regexp.MustCompile(`^20\d{2}-\d{2}-\d{2}$`)
	// 源 ID 必须是小写连字符，且不与 core 批次已有 ID 冲突。
	lifeIDPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// loadLifeSources 从仓库里直接读 30-life.json，避免测试依赖内嵌目录的加载顺序。
func loadLifeSources(t *testing.T) []Source {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("sources", lifeSourceFile))
	if err != nil {
		t.Fatalf("读取 %s: %v", lifeSourceFile, err)
	}
	var file sourceFile
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		t.Fatalf("解析 %s: %v", lifeSourceFile, err)
	}
	if file.Batch != "life" {
		t.Fatalf("batch 应为 life，实际为 %q", file.Batch)
	}
	if len(file.Sources) == 0 {
		t.Fatalf("%s 里没有任何通知源", lifeSourceFile)
	}
	for index := range file.Sources {
		if err := file.Sources[index].validate(); err != nil {
			t.Fatalf("通知源 %s: %v", file.Sources[index].ID, err)
		}
	}
	return file.Sources
}

// TestLifeSourcesFileLoads 断言 30-life.json 能通过 LoadSources 的整体校验：
// 拷到临时目录后单独加载，字段、分类、ID 唯一性与排序都必须站得住。
func TestLifeSourcesFileLoads(t *testing.T) {
	sources := loadLifeSources(t)

	directory := t.TempDir()
	raw, err := os.ReadFile(filepath.Join("sources", lifeSourceFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, lifeSourceFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSources(directory)
	if err != nil {
		t.Fatalf("LoadSources 拒绝 %s: %v", lifeSourceFile, err)
	}
	if len(loaded) != len(sources) {
		t.Fatalf("LoadSources 返回 %d 个源，文件里有 %d 个", len(loaded), len(sources))
	}

	coreIDs := map[string]bool{}
	core, err := os.ReadFile(filepath.Join("sources", "00-core.json"))
	if err != nil {
		t.Fatal(err)
	}
	var coreFile sourceFile
	if err := json.Unmarshal(core, &coreFile); err != nil {
		t.Fatal(err)
	}
	for _, source := range coreFile.Sources {
		coreIDs[source.ID] = true
	}

	seen := map[string]bool{}
	for _, source := range sources {
		if !lifeIDPattern.MatchString(source.ID) {
			t.Fatalf("源 ID %q 不是小写连字符形式", source.ID)
		}
		if seen[source.ID] {
			t.Fatalf("源 ID 重复: %s", source.ID)
		}
		seen[source.ID] = true
		if coreIDs[source.ID] {
			t.Fatalf("源 ID %s 与 00-core.json 已有源重复", source.ID)
		}
		if source.Evidence != EvidenceRead {
			t.Fatalf("源 %s 只有实测抓到的才能登记，实际 evidence 为 %q", source.ID, source.Evidence)
		}
		if source.Note == "" {
			t.Fatalf("源 %s 缺少中文 note", source.ID)
		}
		if source.Pages > 1 && !strings.Contains(source.PageTemplate, "{n}") {
			t.Fatalf("源 %s 的 page_template 缺少 {n}", source.ID)
		}
		if !strings.Contains(source.URL, "seu.edu.cn") {
			t.Fatalf("源 %s 指向 seu.edu.cn 之外: %s", source.ID, source.URL)
		}
	}
}

// TestLifeFixturesExtract 逐个源用裁剪过的列表页片段离线提取，断言条目、日期、标题和链接都合格。
func TestLifeFixturesExtract(t *testing.T) {
	for _, source := range loadLifeSources(t) {
		t.Run(source.ID, func(t *testing.T) {
			path := filepath.Join("testdata", "life", source.ID+".html")
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("缺少 fixture %s: %v", path, err)
			}
			if len(body) > 30*1024 {
				t.Fatalf("fixture %s 有 %d 字节，超过 30KB 上限", path, len(body))
			}
			items, _, err := Extract(source.URL, body, source)
			if err != nil {
				t.Fatalf("Extract(%s): %v", source.ID, err)
			}
			if len(items) < 1 {
				t.Fatalf("源 %s 没有提取到任何条目", source.ID)
			}
			for _, item := range items {
				if !lifeDatePattern.MatchString(item.Date) {
					t.Fatalf("源 %s 的条目日期不是 YYYY-MM-DD: %q（%s）", source.ID, item.Date, item.Title)
				}
				for _, nav := range lifeNavTitles {
					if item.Title == nav || strings.HasPrefix(item.Title, nav+" ") {
						t.Fatalf("源 %s 抓到了导航词 %q: %q", source.ID, nav, item.Title)
					}
				}
				parsed, err := url.Parse(item.URL)
				if err != nil {
					t.Fatalf("源 %s 的条目链接无法解析: %v", source.ID, err)
				}
				host := strings.ToLower(parsed.Hostname())
				if host != "seu.edu.cn" && !strings.HasSuffix(host, ".seu.edu.cn") {
					t.Fatalf("源 %s 的条目链接不在 seu.edu.cn: %s", source.ID, item.URL)
				}
				if item.Source != source.ID || item.Category != source.Category {
					t.Fatalf("源 %s 的条目归属不对: %+v", source.ID, item)
				}
			}
		})
	}
}

// TestLifeFixturesCoverEverySource 防止 fixture 与 JSON 漂移：登记了源就必须有对应片段。
func TestLifeFixturesCoverEverySource(t *testing.T) {
	sources := loadLifeSources(t)
	for _, source := range sources {
		path := filepath.Join("testdata", "life", source.ID+".html")
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("源 %s 没有 fixture: %v", source.ID, err)
		}
	}
}
