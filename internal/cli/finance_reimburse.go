package cli

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/spf13/cobra"
)

//go:embed browser/reimburse.js
var readReimburse string

const reimburseTimeout = 120 * time.Second

// 只有 ok 退出码为 0。no_records 也带着核验过的结构（服务端确实没有），
// 但按「没有数据」返回非零，和 finance bills 的 no_paid_records 一致。
var reimburseVerifiedStates = []string{"ok", "no_records"}

var errReimburseUnverified = errors.New("财务处综合信息平台结果无法核验。")

// Go 侧独立再核一次必需字段：脚本与 Go 各有一份，脚本改漏了这里会拦住。
var reimburseRequiredFields = map[string][]string{
	"reimbursements": {
		"bill_no", "business_category", "project_no", "filled_on", "summary", "total_amount",
		"status", "actual_reimburser", "appointment_date", "appointment_time", "appointment_window",
		"print_flag", "business_type",
	},
	"projects": {
		"project_code", "project_name", "owner", "opening_balance", "annual_income_budget",
		"annual_expense", "annual_adjustment", "budget_execution_rate", "project_balance",
		"frozen_amount", "available_balance", "execution_ratio_percent", "execution_share_percent",
		"created_at", "operation", "actual_available", "remark",
	},
}

// 「历史报销单」与「分批发放酬金查询」的表格列从未实测：只核验结构，字段名按列序生成。
var reimbursePositionalViews = map[string]bool{"reimbursements_history": true, "remuneration": true}

// addFinanceReimburse 只注册三个只读子命令；bills / invoices 的逻辑一行不动。
func addFinanceReimburse(group *cobra.Command, commands *registry) {
	reimbursements := &cobra.Command{
		Use: "reimbursements", Short: "查询财务处综合信息平台的报销单列表与状态（只读）", Args: cobra.NoArgs,
	}
	history := false
	reimbursements.Flags().BoolVar(&history, "history", false,
		"改读左侧菜单里的「历史报销单」；该页表格列未实测，只做结构核验")
	var reimbursementSession sessionFlags
	reimbursementSession.bind(reimbursements, "财务处综合信息查询")
	commands.add(group, reimbursements, "browser_session", "read", func(cmd *cobra.Command, _ []string) (result, error) {
		input := reimbursementSession.input(cmd)
		input["command"], input["history"] = "reimbursements", history
		return reimburseLookup(cmd, input)
	})

	remuneration := &cobra.Command{
		Use: "remuneration", Short: "查询财务处综合信息平台的酬金发放记录（只读，字段与筛选条件未实测）", Args: cobra.NoArgs,
	}
	var remunerationSession sessionFlags
	remunerationSession.bind(remuneration, "财务处综合信息查询")
	commands.add(group, remuneration, "browser_session", "read", func(cmd *cobra.Command, _ []string) (result, error) {
		input := remunerationSession.input(cmd)
		input["command"], input["history"] = "remuneration", false
		return reimburseLookup(cmd, input)
	})

	projects := &cobra.Command{
		Use: "projects", Short: "查询财务处综合信息平台的经费项目余额（只读，默认经费负责人查询）", Args: cobra.NoArgs,
	}
	function := ""
	year := ""
	projects.Flags().StringVar(&function, "function", "",
		"核对功能下拉当前所选项（如「经费负责人查询」）；只读不切换，不一致时报 unverified")
	projects.Flags().StringVar(&year, "year", "",
		"核对年度下拉当前所选项；只读不切换，不一致时报 unverified")
	var projectSession sessionFlags
	projectSession.bind(projects, "财务处综合信息查询")
	commands.add(group, projects, "browser_session", "read", func(cmd *cobra.Command, _ []string) (result, error) {
		input := projectSession.input(cmd)
		input["command"], input["history"] = "projects", false
		input["function"], input["year"] = function, year
		return reimburseLookup(cmd, input)
	})
}

func reimburseLookup(cmd *cobra.Command, input object) (result, error) {
	reply, err := callBrowser(cmd.Context(), campusBrowser+readReimburse, input, reimburseTimeout)
	if err != nil {
		return result{}, err
	}
	var newSpace bool
	_ = json.Unmarshal(reply["new_space"], &newSpace)
	delete(reply, "new_space")
	if !slices.Contains(reimburseVerifiedStates, reply.state()) {
		return reply.result("ok"), nil
	}
	body, err := reimburseDecode(reply)
	if err != nil {
		return result{}, err
	}
	if err := reimburseVerified(body); err != nil {
		return result{}, err
	}
	// 只在核验通过且空间是本次新建时收掉；登录待办等状态要把空间留给用户。
	if newSpace {
		finishLookup(cmd.Context(), reply)
	}
	return reply.result("ok"), nil
}

func reimburseDecode(reply browserReply) (map[string]any, error) {
	encoded, err := json.Marshal(map[string]json.RawMessage(reply))
	if err != nil {
		return nil, errReimburseUnverified
	}
	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		return nil, errReimburseUnverified
	}
	return body, nil
}

func reimburseNode(path string, value any) (map[string]any, error) {
	node, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%w：%s 缺失。", errReimburseUnverified, path)
	}
	if state, _ := node["state"].(string); state != "ok" {
		return nil, fmt.Errorf("%w：%s 的状态是 %v。", errReimburseUnverified, path, node["state"])
	}
	return node, nil
}

func reimburseString(path, value any) (string, error) {
	text, ok := value.(string)
	if !ok || text == "" {
		return "", fmt.Errorf("%w：%s 不是非空字符串。", errReimburseUnverified, path)
	}
	return text, nil
}

func reimburseVerified(body map[string]any) error {
	command, _ := body["command"].(string)
	view, err := reimburseString("view", body["view"])
	if err != nil {
		return err
	}
	switch command {
	case "reimbursements":
		if view != "reimbursements" && view != "reimbursements_history" {
			return fmt.Errorf("%w：%s 的视图是 %v。", errReimburseUnverified, command, view)
		}
	case "remuneration":
		if view != "remuneration" {
			return fmt.Errorf("%w：%s 的视图是 %v。", errReimburseUnverified, command, view)
		}
	case "projects":
		if view != "projects" {
			return fmt.Errorf("%w：%s 的视图是 %v。", errReimburseUnverified, command, view)
		}
	default:
		return fmt.Errorf("%w：未知的命令 %v。", errReimburseUnverified, body["command"])
	}
	if _, err := reimburseString("entry", body["entry"]); err != nil {
		return err
	}
	if _, err := reimburseString("menu_code", body["menu_code"]); err != nil {
		return err
	}
	if frame, err := reimburseNode("frame", body["frame"]); err != nil {
		return err
	} else if _, err := reimburseString("frame.path", frame["path"]); err != nil {
		return err
	}
	// 拿不准的必须如实声明，不许悄悄给个像样的值。
	for _, key := range []string{"amount_unit", "pagination_semantics"} {
		if value, _ := body[key].(string); value != "unverified" {
			return fmt.Errorf("%w：%s 必须是 unverified。", errReimburseUnverified, key)
		}
	}
	notes, ok := body["notes"].([]any)
	if !ok || len(notes) == 0 {
		return fmt.Errorf("%w：notes 缺失。", errReimburseUnverified)
	}
	for index, note := range notes {
		if _, err := reimburseString(fmt.Sprintf("notes[%d]", index), note); err != nil {
			return err
		}
	}
	table, err := reimburseNode("table", body["table"])
	if err != nil {
		return err
	}
	return reimburseTableVerified(command, view, table)
}

func reimburseTableVerified(command, view string, table map[string]any) error {
	source, err := reimburseString("table.columns_source", table["columns_source"])
	if err != nil {
		return err
	}
	positional := reimbursePositionalViews[view]
	if positional && source != "page_headers_unverified" {
		return fmt.Errorf("%w：%s 的列来源必须是 page_headers_unverified。", errReimburseUnverified, view)
	}
	if !positional && source != "expected_labels" {
		return fmt.Errorf("%w：%s 的列来源必须是 expected_labels。", errReimburseUnverified, view)
	}
	columns, ok := table["columns"].([]any)
	if !ok || len(columns) == 0 {
		return fmt.Errorf("%w：table.columns 不是非空列表。", errReimburseUnverified)
	}
	fields := make([]string, 0, len(columns))
	seen := map[string]bool{}
	for index, entry := range columns {
		path := fmt.Sprintf("table.columns[%d]", index)
		column, ok := entry.(map[string]any)
		if !ok {
			return fmt.Errorf("%w：%s 不是对象。", errReimburseUnverified, path)
		}
		field, err := reimburseString(path+".field", column["field"])
		if err != nil {
			return err
		}
		if _, ok := column["label"].(string); !ok {
			return fmt.Errorf("%w：%s.label 不是字符串。", errReimburseUnverified, path)
		}
		if seen[field] {
			return fmt.Errorf("%w：%s 的字段重复。", errReimburseUnverified, field)
		}
		seen[field] = true
		if positional && (len(field) < 5 || field[:4] != "col_") {
			return fmt.Errorf("%w：%s 的字段名必须是按列序生成的 col_<列序>。", errReimburseUnverified, view)
		}
		fields = append(fields, field)
	}
	// 只有核验过列名的视图才要求必需字段；按列序生成的视图无从核对。
	if !positional {
		for _, required := range reimburseRequiredFields[command] {
			if !seen[required] {
				return fmt.Errorf("%w：%s 缺少必需字段 %q。", errReimburseUnverified, command, required)
			}
		}
	}
	rows, ok := table["rows"].([]any)
	if !ok {
		return fmt.Errorf("%w：table.rows 不是列表。", errReimburseUnverified)
	}
	empty, _ := table["empty"].(bool)
	if len(rows) == 0 {
		// 空表必须带着页面自己的空标记，否则就是「结构没读对」，绝不能当成没有记录。
		if !empty {
			return fmt.Errorf("%w：table 为空但没有声明 empty。", errReimburseUnverified)
		}
		if _, err := reimburseString("table.empty_marker", table["empty_marker"]); err != nil {
			return err
		}
		return nil
	}
	if empty {
		return fmt.Errorf("%w：table 声明为空却有 %d 行。", errReimburseUnverified, len(rows))
	}
	for index, entry := range rows {
		row, ok := entry.(map[string]any)
		if !ok {
			return fmt.Errorf("%w：table.rows[%d] 不是对象。", errReimburseUnverified, index)
		}
		if len(row) != len(fields) {
			return fmt.Errorf("%w：table.rows[%d] 的列数是 %d，应为 %d。", errReimburseUnverified, index, len(row), len(fields))
		}
		for _, field := range fields {
			value, present := row[field]
			if !present {
				return fmt.Errorf("%w：table.rows[%d] 缺少字段 %q。", errReimburseUnverified, index, field)
			}
			if _, ok := value.(string); !ok {
				return fmt.Errorf("%w：table.rows[%d].%s 不是字符串。", errReimburseUnverified, index, field)
			}
		}
	}
	return nil
}
