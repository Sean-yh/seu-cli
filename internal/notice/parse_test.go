package notice

import (
	"net/url"
	"strings"
	"testing"
)

func mustSource(t *testing.T, source Source) Source {
	t.Helper()
	if err := source.validate(); err != nil {
		t.Fatalf("source %q: %v", source.ID, err)
	}
	return source
}

const sudyList = `<html><body>
<ul class="news_list">
  <li class="news n1 clearfix">
    <span class="news_title"><a href='/2026/0909/c28877a582638/page.htm' target='_blank' title='学位评定委员会会议公告'>学位评定委员会会议公告</a></span>
    <span class="news_meta">2026-09-09</span>
  </li>
  <li class="news n2 clearfix">
    <span class="news_title"><a href='/2026/0707/c28877a575860/page.htm' title='关于暑假期间办理学位论文盲审的通知'>关于暑假期间办理学位论文盲审的通知</a></span>
    <span class="news_meta">2026-07-07</span>
  </li>
  <li class="news n3 clearfix">
    <span class="news_title"><a href='/2026/0629/c28877a574348/page.htm'>第三篇通知标题</a></span>
    <span class="news_meta">2026-06-29</span>
  </li>
</ul>
<a href="/28877/list.htm">通知公告</a>
<a href="/main.htm">首页</a>
<a href="https://example.com/2026/0101/c1a1/page.htm">校外通知标题</a>
<a href="/2026/0909/c28877a582638/page.htm">更多</a>
</body></html>`

func TestExtractSudyList(t *testing.T) {
	source := mustSource(t, Source{
		ID: "seugs", Name: "研究生院", Category: "研究生",
		URL: "https://seugs.seu.edu.cn/28877/list.htm", Evidence: EvidenceRead,
	})
	items, undated, err := Extract(source.URL, []byte(sudyList), source)
	if err != nil {
		t.Fatal(err)
	}
	if undated != 0 || len(items) != 3 {
		t.Fatalf("want 3 items, got %d (undated %d): %+v", len(items), undated, items)
	}
	first := items[0]
	if first.Title != "学位评定委员会会议公告" || first.Date != "2026-09-09" || first.DateSource != "text" {
		t.Fatalf("unexpected first item: %+v", first)
	}
	if first.URL != "https://seugs.seu.edu.cn/2026/0909/c28877a582638/page.htm" {
		t.Fatal(first.URL)
	}
	if first.Source != "seugs" || first.SourceName != "研究生院" || first.Category != "研究生" {
		t.Fatal(first)
	}
	if first.ID == "" || first.ID == items[1].ID {
		t.Fatal("item ids must be stable and distinct")
	}
}

func TestExtractSkipsNavigationAndOtherSites(t *testing.T) {
	source := mustSource(t, Source{
		ID: "seugs", Name: "研究生院", Category: "研究生",
		URL: "https://seugs.seu.edu.cn/28877/list.htm", Evidence: EvidenceRead,
	})
	page := `<html><body><ul>
	  <li><a href="/28877/list.htm">通知公告</a></li>
	  <li><a href="/main.htm">首页</a></li>
	  <li><a href="javascript:void(0)">展开更多内容</a></li>
	  <li><a href="https://example.com/2026/0101/c1a1/page.htm">校外通知标题</a></li>
	  <li><a href="/2026/0909/c28877a582638/page.htm">更多</a></li>
	  <li><a href="/2026/0909/c28877a582638/page.htm">12345</a></li>
	</ul></body></html>`
	items, undated, err := Extract(source.URL, []byte(page), source)
	if err == nil {
		t.Fatalf("want ErrNoItems, got %d items", len(items))
	}
	if !strings.Contains(err.Error(), "没有提取到带日期的条目") || undated != 0 {
		t.Fatalf("unexpected failure: %v, undated %d", err, undated)
	}
}

func TestExtractSplitDateAndColumnDuplicates(t *testing.T) {
	source := mustSource(t, Source{
		ID: "bwc", Name: "保卫处", Category: "保卫",
		URL: "https://bwc.seu.edu.cn/3036/list.htm", Evidence: EvidenceRead,
	})
	page := `<html><body><ul class="news_list">
	  <a href="https://bwc.seu.edu.cn/2026/0428/c3036a565977/page.htm">
	    <li class="news n1">
	      <div class="news_metar"><div class="news_days">04-28</div><div class="news_year">2026</div></div>
	      <div class="news_title">关于校园交通管制的通告</div>
	    </li>
	  </a>
	  <a href="https://bwc.seu.edu.cn/2026/0428/c71422a565977/page.htm">
	    <li class="news n2">
	      <div class="news_metar"><div class="news_days">04-28</div><div class="news_year">2026</div></div>
	      <div class="news_title">关于校园交通管制的通告</div>
	    </li>
	  </a>
	</ul></body></html>`
	items, _, err := Extract(source.URL, []byte(page), source)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("same article in two columns must collapse: %+v", items)
	}
	if items[0].Date != "2026-04-28" || items[0].DateSource != "text" {
		t.Fatal(items[0])
	}
}

func TestExtractFallsBackToURLDate(t *testing.T) {
	source := mustSource(t, Source{
		ID: "site", Name: "某站点", Category: "其他",
		URL: "https://site.seu.edu.cn/list.htm", Evidence: EvidenceSeen,
	})
	page := `<html><body><table><tr><td>
	  <a href="/2026/1127/c21677a591057/page.htm" title="【讲座题目】从动态视角看制造">【讲座题目】从动态视角看制造</a>
	</td></tr></table></body></html>`
	items, undated, err := Extract(source.URL, []byte(page), source)
	if err != nil {
		t.Fatal(err)
	}
	if undated != 0 || len(items) != 1 || items[0].Date != "2026-11-27" || items[0].DateSource != "url" {
		t.Fatalf("unexpected items: %+v (undated %d)", items, undated)
	}
}

func TestExtractCountsUndatedLinks(t *testing.T) {
	source := mustSource(t, Source{
		ID: "site", Name: "某站点", Category: "其他",
		URL: "https://site.seu.edu.cn/list.htm", Evidence: EvidenceSeen,
	})
	page := `<html><body><ul>
	  <li><a href="/info/1011/1654.htm" title="没有日期的条目标题">没有日期的条目标题</a></li>
	  <li><a href="/info/1011/1655.htm" title="另一条没有日期的标题">另一条没有日期的标题</a></li>
	</ul></body></html>`
	items, undated, err := Extract(source.URL, []byte(page), source)
	if err == nil || len(items) != 0 || undated != 2 {
		t.Fatalf("want failure with 2 undated links, got %d items, %d undated, err %v", len(items), undated, err)
	}
}

func TestExtractHrefPatternOverride(t *testing.T) {
	source := mustSource(t, Source{
		ID: "lib", Name: "图书馆", Category: "讲座",
		URL: "https://lib.seu.edu.cn/list.php?fid=96", Evidence: EvidenceSeen,
		HrefPattern: `^/lecture/\d+\.html$`,
	})
	page := `<html><body><ul>
	  <li><span class="date">2026-10-20</span><a href="/lecture/2048.html">信息素养讲座：文献检索</a></li>
	  <li><span class="date">2026-10-21</span><a href="/2026/1021/c96a1/page.htm">被过滤掉的条目标题</a></li>
	</ul></body></html>`
	items, _, err := Extract(source.URL, []byte(page), source)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].URL != "https://lib.seu.edu.cn/lecture/2048.html" {
		t.Fatalf("href_pattern ignored: %+v", items)
	}
}

func TestExtractRejectsBadBase(t *testing.T) {
	source := Source{ID: "x", Name: "x", Category: "其他", URL: "https://x.seu.edu.cn/", Evidence: EvidenceSeen}
	if _, _, err := Extract("://not a url", []byte("<html></html>"), source); err == nil {
		t.Fatal("accepted an invalid page url")
	}
}

func TestIdentityCollapsesColumnsOnly(t *testing.T) {
	first, _ := url.Parse("https://jwc.seu.edu.cn/2026/1204/c71422a591828/page.htm")
	second, _ := url.Parse("https://jwc.seu.edu.cn/2026/1204/c68659a591828/page.htm")
	third, _ := url.Parse("https://jwc.seu.edu.cn/2026/1204/c71422a591829/page.htm")
	if identity(first) != identity(second) {
		t.Fatal("same article in two columns must share identity")
	}
	if identity(first) == identity(third) {
		t.Fatal("different articles must not share identity")
	}
}

func TestDateInText(t *testing.T) {
	cases := map[string]string{
		"发布于 2026-12-03": "2026-12-03",
		"2026年12月3日":     "2026-12-03",
		"2026/12/03":     "2026-12-03",
		"2026 12-03":     "2026-12-03",
		"04-28 2026":     "2026-04-28",
		"13-45 2026":     "",
		"2026-13-01":     "",
		"没有任何日期":         "",
	}
	for content, want := range cases {
		if got := dateInText(content); got != want {
			t.Fatalf("%q: want %q, got %q", content, want, got)
		}
	}
}

func TestExtractAcceptsScriptDetailLinks(t *testing.T) {
	source := mustSource(t, Source{
		ID: "lib", Name: "图书馆", Category: "讲座",
		URL: "https://lib.seu.edu.cn/list.php?fid=662", Evidence: EvidenceRead,
	})
	page := `<html><body><ul>
	  <li><span class="item-time">2026-11-20</span><a href="bencandy.php?fid=662&id=12159" title="讲座预告：文献检索">讲座预告：文献检索</a></li>
	  <li><span class="item-time">2026-11-19</span><a href="list.php?fid=662&page=2">下一页</a></li>
	  <li><span class="item-time">2026-11-18</span><a href="list.php?fid=662">栏目首页</a></li>
	</ul></body></html>`
	items, undated, err := Extract(source.URL, []byte(page), source)
	if err != nil {
		t.Fatal(err)
	}
	if undated != 0 || len(items) != 1 {
		t.Fatalf("only the detail link with an id may count: %+v (undated %d)", items, undated)
	}
	if items[0].URL != "https://lib.seu.edu.cn/bencandy.php?fid=662&id=12159" || items[0].Date != "2026-11-20" {
		t.Fatal(items[0])
	}
}

func TestExtractHrefPatternStillWins(t *testing.T) {
	source := mustSource(t, Source{
		ID: "lib", Name: "图书馆", Category: "讲座",
		URL: "https://lib.seu.edu.cn/list.php?fid=686", Evidence: EvidenceRead,
		HrefPattern: `^/xskb/\d{4}-\d+\.pdf$`,
	})
	page := `<html><body><ul>
	  <li><span class="item-time">2026-11-20</span><a href="/xskb/2026-31.pdf">学术快报第三十一期</a></li>
	  <li><span class="item-time">2026-11-19</span><a href="bencandy.php?fid=686&id=99" title="被模式排除的条目标题">被模式排除的条目标题</a></li>
	</ul></body></html>`
	items, _, err := Extract(source.URL, []byte(page), source)
	if err != nil || len(items) != 1 || !strings.HasSuffix(items[0].URL, "/xskb/2026-31.pdf") {
		t.Fatalf("href_pattern must override the default rule: %+v, %v", items, err)
	}
}

func TestExtractPrefersInnerTitleElement(t *testing.T) {
	source := mustSource(t, Source{
		ID: "bwc", Name: "保卫处", Category: "保卫",
		URL: "https://bwc.seu.edu.cn/3026/list.htm", Evidence: EvidenceSeen,
	})
	page := `<html><body><ul>
	  <a href="/2026/1203/c3026a591706/page.htm">
	    <div class="news_con">
	      <div class="news_title">党建领航筑同心 参观践学启新思</div>
	      <div class="news_intro">党委保卫部党支部组织党员前往纪念馆开展主题党日活动，实地参观学习并交流心得体会，本次活动共有三十余名党员参加，内容丰富、安排紧凑。</div>
	      <div class="news_timer">2026-12-03</div>
	    </div>
	  </a>
	</ul></body></html>`
	items, undated, err := Extract(source.URL, []byte(page), source)
	if err != nil {
		t.Fatal(err)
	}
	if undated != 0 || len(items) != 1 {
		t.Fatalf("摘要不该把条目挤掉: %+v (undated %d)", items, undated)
	}
	if items[0].Title != "党建领航筑同心 参观践学启新思" || items[0].Date != "2026-12-03" {
		t.Fatalf("标题或日期不对: %+v", items[0])
	}
}

func TestExtractRejectsContactTitles(t *testing.T) {
	source := mustSource(t, Source{
		ID: "bwc", Name: "保卫处", Category: "保卫",
		URL: "https://bwc.seu.edu.cn/62534/list.htm", Evidence: EvidenceSeen,
	})
	page := `<html><body><ul>
	  <li><span class="news_meta">2025-08-14</span><a href="/2025/0814/c62304a536389/page.htm" title="025-83792222">025-83792222</a></li>
	  <li><span class="news_meta">2025-08-15</span><a href="/2025/0815/c62304a536390/page.htm" title="bwc@seu.edu.cn">bwc@seu.edu.cn</a></li>
	</ul></body></html>`
	if _, _, err := Extract(source.URL, []byte(page), source); err == nil {
		t.Fatal("页脚联系方式不该被当成通知")
	}
}

func TestDateInTextDayThenYearMonth(t *testing.T) {
	cases := map[string]string{
		"10 2026-11": "2026-11-10",
		"10 2026-11 计划于2026年11月18日22:00进行": "2026-11-10",
		"2026-11-18 计划于 10 2026-11":        "2026-11-18",
		"31 2026-02":                       "",
	}
	for content, want := range cases {
		if got := dateInText(content); got != want {
			t.Fatalf("%q: want %q, got %q", content, want, got)
		}
	}
}

func TestExtractAllowHosts(t *testing.T) {
	page := `<html><body><ul>
	  <li><span class="date">2026-11-20</span><a href="https://mp.weixin.qq.com/s/abcdef" title="微电学术沙龙：集成电路前沿">微电学术沙龙：集成电路前沿</a></li>
	</ul></body></html>`
	plain := mustSource(t, Source{
		ID: "electronic", Name: "电子学院", Category: "讲座",
		URL: "https://electronic.seu.edu.cn/54635/list.htm", Evidence: EvidenceSeen,
	})
	if _, _, err := Extract(plain.URL, []byte(page), plain); err == nil {
		t.Fatal("默认不该收站外链接")
	}
	allowed := mustSource(t, Source{
		ID: "electronic", Name: "电子学院", Category: "讲座",
		URL: "https://electronic.seu.edu.cn/54635/list.htm", Evidence: EvidenceSeen,
		AllowHosts: []string{"mp.weixin.qq.com"},
	})
	items, _, err := Extract(allowed.URL, []byte(page), allowed)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].URL != "https://mp.weixin.qq.com/s/abcdef" || items[0].Date != "2026-11-20" {
		t.Fatalf("allow_hosts 没生效: %+v", items)
	}
}
