package notice

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// extractJSON 从 JSON 接口响应里提取通知条目。
// 就业办、大型仪器平台这类站点把列表放在接口返回里，页面本身没有条目。
func extractJSON(pageURL string, body []byte, source Source) (Stats, error) {
	base, err := url.Parse(pageURL)
	if err != nil {
		return Stats{}, fmt.Errorf("接口地址无法解析: %w", err)
	}
	var root any
	if err := json.Unmarshal(body, &root); err != nil {
		return Stats{}, fmt.Errorf("接口响应不是合法 JSON: %w", err)
	}
	rows, err := jsonRows(root, source.ItemsPath)
	if err != nil {
		return Stats{}, err
	}
	stats := Stats{}
	seen := map[string]bool{}
	for _, row := range rows {
		object, ok := row.(map[string]any)
		if !ok {
			stats.TitleRejected++
			continue
		}
		title := cleanTitle(stringField(object, source.TitleField))
		if !acceptableTitle(title) {
			stats.TitleRejected++
			continue
		}
		raw := stringField(object, source.DateField)
		date := dateInText(raw)
		if date == "" {
			stats.Undated++
			continue
		}
		link := stringField(object, source.URLField)
		if link == "" && source.URLTemplate != "" {
			identifier := stringField(object, source.IDField)
			if identifier == "" {
				stats.Undated++
				continue
			}
			link = strings.ReplaceAll(source.URLTemplate, "{id}", url.QueryEscape(identifier))
		}
		if link == "" {
			stats.Undated++
			continue
		}
		target, err := base.Parse(link)
		if err != nil || (target.Scheme != "http" && target.Scheme != "https") {
			stats.TitleRejected++
			continue
		}
		target.Fragment = ""
		if !sameCampus(target, base, source) {
			stats.TitleRejected++
			continue
		}
		key := target.String()
		if seen[identity(target)] {
			continue
		}
		seen[identity(target)] = true
		stats.Items = append(stats.Items, Item{
			ID:         itemID(source.ID, key),
			Source:     source.ID,
			SourceName: source.Name,
			Category:   source.Category,
			Title:      title,
			URL:        key,
			Date:       date,
			DateSource: "text",
		})
	}
	if len(stats.Items) == 0 {
		return stats, fmt.Errorf("%w（另有 %d 条没有日期或链接，%d 条标题不合规）",
			ErrNoItems, stats.Undated, stats.TitleRejected)
	}
	return stats, nil
}

// jsonRows 按点号路径取出条目数组，例如 notices.rows 或 object.newsPage.list。
func jsonRows(root any, path string) ([]any, error) {
	current := root
	for _, segment := range strings.Split(path, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("接口结构无法核验：%s 不是对象", path)
		}
		next, present := object[segment]
		if !present {
			return nil, fmt.Errorf("接口结构无法核验：找不到 %s", path)
		}
		current = next
	}
	rows, ok := current.([]any)
	if !ok {
		return nil, fmt.Errorf("接口结构无法核验：%s 不是数组", path)
	}
	return rows, nil
}

func stringField(object map[string]any, field string) string {
	if field == "" {
		return ""
	}
	value, present := object[field]
	if !present || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	case json.Number:
		return typed.String()
	default:
		return ""
	}
}
