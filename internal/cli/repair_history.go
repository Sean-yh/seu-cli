package cli

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

//go:embed browser/repair_history.js
var readRepairHistory string

// 只读取当前可见批次，不滚动、不翻页，也不代表全量记录。
const repairHistoryScope = "visible_batch"

var repairHistoryStatuses = []string{"待受理", "办理中", "待评价", "已评价", "已取消"}

var repairHistoryCodePattern = regexp.MustCompile(`^诉求编号：\s*(\S+)$`)

// 现场「反馈日期」的真实格式为 YYYY/MM/DD HH:mm:ss，保留时分秒。
const repairHistoryDateLayout = "2006/01/02 15:04:05"

type repairHistoryRecord struct {
	Code     string            `json:"code"`
	CodeText string            `json:"code_text"`
	Fields   map[string]string `json:"fields"`
}

func repairHistoryStatus(raw string) (string, error) {
	status := strings.TrimSpace(raw)
	if !slices.Contains(repairHistoryStatuses, status) {
		return "", fmt.Errorf("--status 必须是 %s 之一。", strings.Join(repairHistoryStatuses, "、"))
	}
	return status, nil
}

// summarizeRepairHistory 只保留能核对的字段：单号、反馈日期、状态，以及非空的服务组和服务分类。
func summarizeRepairHistory(status string, records []repairHistoryRecord) (object, error) {
	seen := map[string]bool{}
	rows := make([]object, 0, len(records))
	for _, record := range records {
		match := repairHistoryCodePattern.FindStringSubmatch(strings.TrimSpace(record.CodeText))
		if match == nil || record.Code == "" || match[1] != record.Code {
			return nil, errors.New("诉求编号无法核验。")
		}
		if seen[record.Code] {
			return nil, errors.New("诉求编号重复，无法核验。")
		}
		seen[record.Code] = true
		date := strings.TrimSpace(record.Fields["反馈日期"])
		parsed, err := time.Parse(repairHistoryDateLayout, date)
		if err != nil || parsed.Format(repairHistoryDateLayout) != date {
			return nil, errors.New("反馈日期无法核验。")
		}
		row := object{"code": record.Code, "status": status, "date": date}
		for _, field := range []struct{ key, label string }{
			{"service_group", "服务组"},
			{"category", "服务分类"},
		} {
			if value := strings.TrimSpace(record.Fields[field.label]); value != "" {
				row[field.key] = value
			}
		}
		rows = append(rows, row)
	}
	return object{
		"status": status, "count": len(rows), "scope": repairHistoryScope, "records": rows,
	}, nil
}

func unverifiedRepairHistory(status, reason string) result {
	return result{
		body: object{"state": "records_unverified", "status": status, "reason": reason},
		code: 1,
	}
}

func addRepairHistory(group *cobra.Command, commands *registry) {
	cmd := &cobra.Command{Use: "history", Short: "查询本人的报修记录", Args: cobra.NoArgs}
	var status string
	cmd.Flags().StringVar(&status, "status", repairHistoryStatuses[0],
		"诉求状态："+strings.Join(repairHistoryStatuses, "、")+"，默认待受理")
	cmd.PreRunE = func(_ *cobra.Command, _ []string) error {
		_, err := repairHistoryStatus(status)
		return err
	}
	var session sessionFlags
	session.bind(cmd, "报修记录查询")
	commands.add(group, cmd, "browser_session", "read", func(cmd *cobra.Command, _ []string) (result, error) {
		wanted, err := repairHistoryStatus(status)
		if err != nil {
			return result{}, err
		}
		input := session.input(cmd)
		input["url"], input["status"] = repairPortal, wanted
		reply, err := callBrowser(cmd.Context(), campusBrowser+readRepairHistory, input, 90*time.Second)
		if err != nil {
			return result{}, err
		}
		state := reply.state()
		if state != "ok" && state != "empty" {
			return reply.result("ok", "empty"), nil
		}
		var selected string
		if err := json.Unmarshal(reply["status"], &selected); err != nil || selected != wanted {
			return unverifiedRepairHistory(wanted, "页面状态与查询条件不一致。"), nil
		}
		var records []repairHistoryRecord
		if err := json.Unmarshal(reply["records"], &records); err != nil || records == nil {
			return unverifiedRepairHistory(wanted, "记录结构无法核验。"), nil
		}
		if (state == "empty") != (len(records) == 0) {
			return unverifiedRepairHistory(wanted, "空列表标记与记录数量不一致。"), nil
		}
		report, err := summarizeRepairHistory(wanted, records)
		if err != nil {
			return unverifiedRepairHistory(wanted, err.Error()), nil
		}
		report["state"], report["service"] = state, repairService
		if raw, present := reply["space"]; present {
			report["space"] = raw
		}
		return result{body: report}, nil
	})
}
