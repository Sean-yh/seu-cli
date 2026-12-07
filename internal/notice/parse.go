package notice

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// ErrNoItems 表示页面里没有提取到任何带日期的条目。调用方必须把它当成失败，
// 而不是「今天没有通知」：页面改版和真的没通知在结果里必须能分开。
var ErrNoItems = errors.New("页面结构无法核验：没有提取到带日期的条目")

var (
	fullDate = regexp.MustCompile(`(20\d{2})\s*[-/.年]\s*(\d{1,2})\s*[-/.月]\s*(\d{1,2})`)
	yearOnly = regexp.MustCompile(`(?:^|[^0-9])(20\d{2})(?:[^0-9]|$)`)
	monthDay = regexp.MustCompile(`(?:^|[^0-9])(0?[1-9]|1[0-2])\s*[-/.]\s*(0?[1-9]|[12]\d|3[01])(?:[^0-9]|$)`)
	urlDate  = regexp.MustCompile(`/(20\d{2})/(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])/`)
	// 默认的文章链接判定：苏迪 CMS 的 /2026/0909/c28877a582638/page.htm、
	// /info/1011/1654.htm 这类详情页；列表页与首页都不匹配。
	articlePath = regexp.MustCompile(`(?i)(/20\d{2}/\d{4}/|/(?:info|content|news|detail|article|show|view)[/_-]?\d+|\d{4,}\.(?:html?|php|jsp|psp)$)`)
	// 同一篇文章常被挂在多个栏目下（c71422a591828 与 c68659a591828 是同一篇），
	// 只按完整链接去重会把它算成两条通知。
	sudyArticle  = regexp.MustCompile(`(?i)/(20\d{2}/\d{4})/c\d+a(\d+)/`)
	scriptWithID = regexp.MustCompile(`(?i)\.(?:php|jsp|asp|aspx)$`)
	idInQuery    = regexp.MustCompile(`(?i)(?:^|&)id=\d+`)
	spaceRuns    = regexp.MustCompile(`\s+`)
)

var navTitles = map[string]bool{
	"更多": true, "更多>>": true, "更多>": true, "下一页": true, "上一页": true,
	"首页": true, "返回": true, "返回顶部": true, "English": true, "中文": true,
	"学校主页": true, "网站首页": true, "登录": true, "退出": true,
}

// Extract 从一个列表页 HTML 中提取通知条目，返回条目与被丢弃的无日期链接数。
func Extract(pageURL string, body []byte, source Source) ([]Item, int, error) {
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil, 0, fmt.Errorf("列表页地址无法解析: %w", err)
	}
	document, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, 0, fmt.Errorf("页面无法解析: %w", err)
	}
	var items []Item
	seen := map[string]bool{}
	undated := 0
	walk(document, func(node *html.Node) {
		if node.Type != html.ElementNode || node.Data != "a" {
			return
		}
		href := strings.TrimSpace(attr(node, "href"))
		if href == "" || strings.HasPrefix(href, "#") {
			return
		}
		lower := strings.ToLower(href)
		if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") {
			return
		}
		target, err := base.Parse(href)
		if err != nil || (target.Scheme != "http" && target.Scheme != "https") {
			return
		}
		target.Fragment = ""
		if !sameCampus(target, base) {
			return
		}
		if !isArticle(target, source) {
			return
		}
		key := target.String()
		if key == base.String() || seen[identity(target)] {
			return
		}
		title := cleanTitle(attr(node, "title"))
		if title == "" {
			title = cleanTitle(text(node))
		}
		if !acceptableTitle(title) {
			return
		}
		date, origin := dateOf(node, target)
		if date == "" {
			undated++
			return
		}
		seen[identity(target)] = true
		items = append(items, Item{
			ID:         itemID(source.ID, key),
			Source:     source.ID,
			SourceName: source.Name,
			Category:   source.Category,
			Title:      title,
			URL:        key,
			Date:       date,
			DateSource: origin,
		})
	})
	if len(items) == 0 {
		return nil, undated, fmt.Errorf("%w（另有 %d 条链接没有日期）", ErrNoItems, undated)
	}
	return items, undated, nil
}

func identity(target *url.URL) string {
	if match := sudyArticle.FindStringSubmatch(target.Path); match != nil {
		return "sudy:" + strings.ToLower(target.Hostname()) + ":" + match[1] + ":" + match[2]
	}
	return target.String()
}

func sameCampus(target, base *url.URL) bool {
	host := strings.ToLower(target.Hostname())
	if host == strings.ToLower(base.Hostname()) {
		return true
	}
	return host == "seu.edu.cn" || strings.HasSuffix(host, ".seu.edu.cn")
}

func isArticle(target *url.URL, source Source) bool {
	if source.href != nil {
		return source.href.MatchString(target.Path) || source.href.MatchString(target.String())
	}
	if articlePath.MatchString(target.Path) {
		return true
	}
	// PHP/JSP 站的详情页靠查询参数区分，例如 bencandy.php?fid=662&id=12345；
	// 列表页 list.php?fid=662 没有 id，不会被当成文章。
	return scriptWithID.MatchString(target.Path) && idInQuery.MatchString(target.RawQuery)
}

func acceptableTitle(title string) bool {
	if utf8.RuneCountInString(title) < 4 || utf8.RuneCountInString(title) > 200 {
		return false
	}
	if navTitles[title] {
		return false
	}
	digits := 0
	for _, r := range title {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	return digits < utf8.RuneCountInString(title)
}

func cleanTitle(raw string) string {
	return strings.TrimSpace(spaceRuns.ReplaceAllString(raw, " "))
}

// dateOf 先在锚点自身及其近层容器里找页面文字日期，再退回链接路径里的日期。
// 容器一旦太大就停止向上找，避免把整张列表的日期安到第一条上。
func dateOf(anchor *html.Node, target *url.URL) (string, string) {
	for node, depth := anchor, 0; node != nil && depth <= 4; node, depth = node.Parent, depth+1 {
		if node.Type != html.ElementNode && node.Type != html.DocumentNode {
			continue
		}
		content := text(node)
		if len(content) > 1200 {
			break
		}
		if date := dateInText(content); date != "" {
			return date, "text"
		}
	}
	if match := urlDate.FindStringSubmatch(target.Path); match != nil {
		return match[1] + "-" + match[2] + "-" + match[3], "url"
	}
	return "", ""
}

func dateInText(content string) string {
	if match := fullDate.FindStringSubmatch(content); match != nil {
		return normalized(match[1], match[2], match[3])
	}
	// 有些站点把年月日拆成两块（例如 05-09 与 2026）。
	year := yearOnly.FindStringSubmatch(content)
	day := monthDay.FindStringSubmatch(content)
	if year != nil && day != nil {
		return normalized(year[1], day[1], day[2])
	}
	return ""
}

func normalized(year, month, day string) string {
	m, err := strconv.Atoi(month)
	if err != nil || m < 1 || m > 12 {
		return ""
	}
	d, err := strconv.Atoi(day)
	if err != nil || d < 1 || d > 31 {
		return ""
	}
	return fmt.Sprintf("%s-%02d-%02d", year, m, d)
}

func walk(node *html.Node, visit func(*html.Node)) {
	visit(node)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		walk(child, visit)
	}
}

func attr(node *html.Node, name string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == name {
			return attribute.Val
		}
	}
	return ""
}

func text(node *html.Node) string {
	var builder strings.Builder
	var collect func(*html.Node)
	collect = func(current *html.Node) {
		if current.Type == html.TextNode {
			builder.WriteString(current.Data)
			builder.WriteString(" ")
			return
		}
		if current.Type == html.ElementNode && (current.Data == "script" || current.Data == "style") {
			return
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			collect(child)
		}
	}
	collect(node)
	return builder.String()
}
