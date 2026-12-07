package notice

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// 采集结果状态。失败必须能被区分：抓不到、页面变了、超时不是一回事。
const (
	StateOK           = "ok"
	StateHTTPError    = "http_error"
	StateNetworkError = "network_error"
	StateTimeout      = "timeout"
	StateParseEmpty   = "parse_empty"
	StateBadSource    = "bad_source"
)

const (
	defaultUserAgent   = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
	defaultTimeout     = 20 * time.Second
	defaultConcurrency = 4
	maxBodyBytes       = 5 << 20
	pagePause          = 300 * time.Millisecond
)

// Options 控制一次采集。
type Options struct {
	Sources     []Source
	Concurrency int
	Timeout     time.Duration
	UserAgent   string
	Client      *http.Client
}

// Result 是一个通知源的采集结果。
type Result struct {
	SourceID   string `json:"source"`
	SourceName string `json:"source_name"`
	Category   string `json:"category"`
	State      string `json:"state"`
	Message    string `json:"message,omitempty"`
	Pages      int    `json:"pages"`
	Count      int    `json:"count"`
	Undated    int    `json:"undated_dropped,omitempty"`
	Items      []Item `json:"items,omitempty"`
}

// OK 表示该源本次采集成功。
func (r Result) OK() bool { return r.State == StateOK }

// FetchAll 并发采集多个通知源，返回顺序与传入顺序一致。
func FetchAll(ctx context.Context, options Options) []Result {
	sources := options.Sources
	results := make([]Result, len(sources))
	concurrency := options.Concurrency
	if concurrency <= 0 {
		concurrency = defaultConcurrency
	}
	if concurrency > len(sources) {
		concurrency = len(sources)
	}
	client := options.Client
	if client == nil {
		timeout := options.Timeout
		if timeout <= 0 {
			timeout = defaultTimeout
		}
		client = &http.Client{Timeout: timeout}
	}
	agent := options.UserAgent
	if agent == "" {
		agent = defaultUserAgent
	}
	queue := make(chan int)
	var group sync.WaitGroup
	for worker := 0; worker < concurrency; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for index := range queue {
				results[index] = fetchSource(ctx, client, agent, sources[index])
			}
		}()
	}
	for index := range sources {
		select {
		case queue <- index:
		case <-ctx.Done():
			results[index] = Result{
				SourceID: sources[index].ID, SourceName: sources[index].Name,
				Category: sources[index].Category, State: StateTimeout, Message: "采集已取消。",
			}
		}
	}
	close(queue)
	group.Wait()
	return results
}

func fetchSource(ctx context.Context, client *http.Client, agent string, source Source) Result {
	result := Result{SourceID: source.ID, SourceName: source.Name, Category: source.Category}
	pages, err := pageURLs(source)
	if err != nil {
		result.State = StateBadSource
		result.Message = err.Error()
		return result
	}
	result.Pages = len(pages)
	var items []Item
	seen := map[string]bool{}
	undated := 0
	var failure *Result
	for index, page := range pages {
		if index > 0 {
			select {
			case <-time.After(pagePause):
			case <-ctx.Done():
			}
		}
		body, contentType, err := get(ctx, client, agent, page)
		if err != nil {
			if failure == nil {
				failed := result
				failed.State, failed.Message = classify(err)
				failure = &failed
			}
			continue
		}
		found, dropped, err := Extract(page, decode(body, contentType, source.Encoding), source)
		undated += dropped
		if err != nil {
			if failure == nil {
				failed := result
				failed.State, failed.Message = StateParseEmpty, err.Error()
				failure = &failed
			}
			continue
		}
		for _, item := range found {
			if seen[item.URL] {
				continue
			}
			seen[item.URL] = true
			items = append(items, item)
		}
	}
	result.Undated = undated
	if len(items) == 0 {
		if failure != nil {
			result.State, result.Message = failure.State, failure.Message
			return result
		}
		result.State = StateParseEmpty
		result.Message = fmt.Sprintf("%s（另有 %d 条链接没有日期）", ErrNoItems.Error(), undated)
		return result
	}
	slices.SortFunc(items, func(a, b Item) int {
		if a.Date != b.Date {
			return strings.Compare(b.Date, a.Date)
		}
		return strings.Compare(a.Title, b.Title)
	})
	if source.MaxItems > 0 && len(items) > source.MaxItems {
		items = items[:source.MaxItems]
	}
	result.State = StateOK
	result.Count = len(items)
	result.Items = items
	return result
}

func pageURLs(source Source) ([]string, error) {
	pages := []string{source.URL}
	if source.Pages <= 1 {
		return pages, nil
	}
	for number := 2; number <= source.Pages; number++ {
		page := strings.ReplaceAll(source.PageTemplate, "{n}", strconv.Itoa(number))
		parsed, err := url.Parse(page)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return nil, fmt.Errorf("第 %d 页地址无效: %s", number, page)
		}
		pages = append(pages, page)
	}
	return pages, nil
}

func get(ctx context.Context, client *http.Client, agent, page string) ([]byte, string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, page, nil)
	if err != nil {
		return nil, "", err
	}
	request.Header.Set("User-Agent", agent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	response, err := client.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, "", fmt.Errorf("HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBodyBytes))
	if err != nil {
		return nil, "", err
	}
	return body, response.Header.Get("Content-Type"), nil
}

func classify(err error) (string, string) {
	message := err.Error()
	if strings.Contains(message, "context deadline exceeded") || strings.Contains(message, "Client.Timeout") {
		return StateTimeout, "请求超时"
	}
	if strings.HasPrefix(message, "HTTP ") {
		return StateHTTPError, message
	}
	return StateNetworkError, message
}

var metaCharset = regexp.MustCompile(`(?i)<meta[^>]+charset=["']?([a-z0-9_-]+)`)

// decode 按响应头、页面 meta 或源配置还原字符集。老站点仍有 GBK 页面。
func decode(body []byte, contentType, forced string) []byte {
	charset := strings.ToLower(strings.TrimSpace(forced))
	if charset == "" {
		if index := strings.Index(strings.ToLower(contentType), "charset="); index >= 0 {
			charset = strings.Trim(strings.ToLower(contentType[index+len("charset="):]), " \"';")
		}
	}
	if charset == "" {
		head := body
		if len(head) > 2048 {
			head = head[:2048]
		}
		if match := metaCharset.FindSubmatch(head); match != nil {
			charset = strings.ToLower(string(match[1]))
		}
	}
	switch charset {
	case "gbk", "gb2312", "gb18030", "cp936":
		decoded, _, err := transform.Bytes(simplifiedchinese.GBK.NewDecoder(), body)
		if err == nil {
			return decoded
		}
	}
	return body
}
