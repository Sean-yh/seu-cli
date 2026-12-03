package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// 全部为合成测试数据，不来自任何真实账户页面。
func stubRepairHistoryBrowser(t *testing.T, reply string) string {
	t.Helper()
	bin := t.TempDir()
	calls := filepath.Join(bin, "browser-input")
	driver := "#!/bin/sh\n" +
		"IFS= read -r input\n" +
		"printf '%s\\n' \"$input\" > \"$SEU_CLI_TEST_HISTORY_INPUT\"\n" +
		"/bin/cat > /dev/null\n" +
		"printf 'SEU_CLI_RESULT %s\\n' \"$(/bin/cat \"$SEU_CLI_TEST_HISTORY_REPLY\")\"\n"
	if err := os.WriteFile(filepath.Join(bin, "ego-browser"), []byte(driver), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "reply"), []byte(reply), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SEU_CLI_TEST_HISTORY_INPUT", calls)
	t.Setenv("SEU_CLI_TEST_HISTORY_REPLY", filepath.Join(bin, "reply"))
	t.Setenv("PATH", bin)
	return calls
}

func TestRepairHistorySchema(t *testing.T) {
	schema := readResult(t, 0, "schema", "repair", "history")
	if schema["authentication"] != "browser_session" || schema["effect"] != "read" {
		t.Fatal(schema)
	}
	flags := map[string]object{}
	for _, parameter := range schema["parameters"].([]any) {
		flag := object(parameter.(map[string]any))
		flags[flag["name"].(string)] = flag
	}
	if len(flags) != 3 || flags["status"]["default"] != "待受理" || flags["status"]["type"] != "string" ||
		flags["status"]["required"] != false || flags["space"]["default"] != nil ||
		flags["resume"]["type"] != "boolean" {
		t.Fatal(flags)
	}
	group := readResult(t, 0, "schema", "repair")
	var paths []string
	for _, command := range group["commands"].([]any) {
		var parts []string
		for _, part := range object(command.(map[string]any))["command"].([]any) {
			parts = append(parts, part.(string))
		}
		paths = append(paths, strings.Join(parts, " "))
	}
	if !slices.Contains(paths, "repair history") || len(paths) != 5 {
		t.Fatal(paths)
	}
}

func TestRepairHistoryStatusFlag(t *testing.T) {
	for _, test := range []struct {
		name         string
		flags        []string
		status, wire string
	}{
		{"default", nil, "待受理", `{"resume":false,"space":null,"status":"待受理","url":"https://jsjb.seu.edu.cn/h5/"}`},
		{"explicit", []string{"--status", "已取消"}, "已取消", `{"resume":false,"space":null,"status":"已取消","url":"https://jsjb.seu.edu.cn/h5/"}`},
		{"resume", []string{"--status=待评价", "--resume", "--space", "08"}, "待评价", `{"resume":true,"space":8,"status":"待评价","url":"https://jsjb.seu.edu.cn/h5/"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := stubRepairHistoryBrowser(t, `{"state":"empty","status":"`+test.status+`","records":[]}`)
			reply := readResult(t, 0, append([]string{"repair", "history"}, test.flags...)...)
			if reply["state"] != "empty" || reply["status"] != test.status || reply["count"] != float64(0) ||
				reply["scope"] != "visible_batch" || len(reply["records"].([]any)) != 0 {
				t.Fatal(reply)
			}
			wire, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			if want := "const input = " + test.wire + ";\n"; string(wire) != want {
				t.Fatalf("browser input = %q, want %q", wire, want)
			}
		})
	}
}

func TestRepairHistoryStatusUsage(t *testing.T) {
	calls := stubRepairHistoryBrowser(t, `{"state":"empty","records":[]}`)
	for _, test := range []struct {
		name, flag, diagnostic string
	}{
		{"unknown", "--status=已归档", "--status"},
		{"empty", "--status=", "--status"},
		{"wrong case", "--status=待受理。", "--status"},
		{"resume without space", "--resume", "--space"},
		{"zero space", "--space=0", "正整数"},
	} {
		t.Run(test.name, func(t *testing.T) {
			code, output, stderr := invoke("repair", "history", test.flag)
			if code != 2 || output != "" || !strings.Contains(stderr, test.diagnostic) {
				t.Fatalf("status %d, stdout %q, stderr %q", code, output, stderr)
			}
			if _, err := os.Stat(calls); !os.IsNotExist(err) {
				t.Fatalf("browser was called for a usage error: %v", err)
			}
		})
	}
	if _, err := repairHistoryStatus(" 办理中 "); err != nil {
		t.Fatal(err)
	}
}

func TestRepairHistoryRecords(t *testing.T) {
	const firstJSON = `{"code":"JY000000000001","code_text":"诉求编号：JY000000000001","fields":{"反馈日期":"2026/01/01 08:09:10","服务组":"测试服务组","服务分类":"测试分类","诉求内容：":"测试内容","设施地点":"测试地点"}}`
	const secondJSON = `{"code":"BX000000000002","code_text":"诉求编号：BX000000000002","fields":{"反馈日期":"2026/01/02 23:59:59","服务组":"","服务分类":"  "}}`
	stubRepairHistoryBrowser(t, `{"state":"ok","status":"办理中","space":8,"records":[`+firstJSON+`,`+secondJSON+`]}`)
	body := readResult(t, 0, "repair", "history", "--status", "办理中")
	if body["state"] != "ok" || body["count"] != float64(2) || body["scope"] != "visible_batch" ||
		body["service"] != repairService || body["space"] != float64(8) {
		t.Fatal(body)
	}
	records := body["records"].([]any)
	first := object(records[0].(map[string]any))
	if len(first) != 5 || first["code"] != "JY000000000001" || first["status"] != "办理中" ||
		first["date"] != "2026/01/01 08:09:10" || first["service_group"] != "测试服务组" || first["category"] != "测试分类" {
		t.Fatal(first)
	}
	second := object(records[1].(map[string]any))
	if len(second) != 3 || second["code"] != "BX000000000002" || second["date"] != "2026/01/02 23:59:59" {
		t.Fatal(second)
	}
}

func TestRepairHistoryUnverified(t *testing.T) {
	const record = `{"code":"JY000000000001","code_text":"诉求编号：JY000000000001","fields":{"反馈日期":"2026/01/01 08:09:10"}}`
	for _, test := range []struct{ name, fields, reason string }{
		{"duplicate code", `"state":"ok","records":[` + record + `,` + record + `]`, "诉求编号重复"},
		{"code mismatch", `"state":"ok","records":[{"code":"BX1","code_text":"诉求编号：BX2","fields":{"反馈日期":"2026/01/01 08:09:10"}}]`, "诉求编号无法核验"},
		{"missing code", `"state":"ok","records":[{"code":"","code_text":"诉求编号：","fields":{"反馈日期":"2026/01/01 08:09:10"}}]`, "诉求编号无法核验"},
		{"unlabeled code", `"state":"ok","records":[{"code":"BX1","code_text":"编号 BX1","fields":{"反馈日期":"2026/01/01 08:09:10"}}]`, "诉求编号无法核验"},
		{"date only", `"state":"ok","records":[{"code":"BX1","code_text":"诉求编号：BX1","fields":{"反馈日期":"2026-01-01"}}]`, "反馈日期无法核验"},
		{"invalid date", `"state":"ok","records":[{"code":"BX1","code_text":"诉求编号：BX1","fields":{"反馈日期":"2026/13/45 08:09:10"}}]`, "反馈日期无法核验"},
		{"unpadded date", `"state":"ok","records":[{"code":"BX1","code_text":"诉求编号：BX1","fields":{"反馈日期":"2026/1/2 3:04:05"}}]`, "反馈日期无法核验"},
		{"missing date", `"state":"ok","records":[{"code":"BX1","code_text":"诉求编号：BX1","fields":{"服务组":"测试服务组"}}]`, "反馈日期无法核验"},
		{"no records with ok", `"state":"ok","records":[]`, "记录数量不一致"},
		{"records with empty", `"state":"empty","records":[` + record + `]`, "记录数量不一致"},
		{"records missing", `"state":"empty"`, "记录结构无法核验"},
		{"records null", `"state":"empty","records":null`, "记录结构无法核验"},
		{"records not a list", `"state":"ok","records":{"code":"BX1"}`, "记录结构无法核验"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stubRepairHistoryBrowser(t, `{"status":"待受理",`+test.fields+`}`)
			body := readResult(t, 1, "repair", "history")
			if body["state"] != "records_unverified" || body["status"] != "待受理" || !strings.Contains(body["reason"].(string), test.reason) {
				t.Fatal(body)
			}
		})
	}
}

func TestRepairHistoryRejectsWrongSelectedStatus(t *testing.T) {
	stubRepairHistoryBrowser(t, `{"state":"empty","status":"已取消","records":[]}`)
	body := readResult(t, 1, "repair", "history", "--status", "办理中")
	if body["state"] != "records_unverified" || body["reason"] != "页面状态与查询条件不一致。" {
		t.Fatal(body)
	}
}

func TestRepairHistoryBrowserStates(t *testing.T) {
	for _, state := range []string{
		"login_required", "login_pending", "resume_required", "history_space_missing",
		"origin_unverified", "route_unverified", "status_unverified", "stale_unverified",
		"list_ambiguous", "history_tab_ambiguous", "browser_error",
	} {
		t.Run(state, func(t *testing.T) {
			stubRepairHistoryBrowser(t, `{"state":"`+state+`","space":8}`)
			body := readResult(t, 1, "repair", "history")
			if body["state"] != state || body["space"] != float64(8) {
				t.Fatal(body)
			}
		})
	}
}

func TestRepairHistorySummarizeRejectsDuplicates(t *testing.T) {
	if _, err := summarizeRepairHistory("待受理", []repairHistoryRecord{
		{Code: "BX1", CodeText: "诉求编号：BX1", Fields: map[string]string{"反馈日期": "2026/01/01 08:09:10"}},
		{Code: "BX1", CodeText: "诉求编号：BX1", Fields: map[string]string{"反馈日期": "2026/01/02 08:09:10"}},
	}); err == nil {
		t.Fatal("accepted duplicate codes")
	}
	report, err := summarizeRepairHistory("待评价", nil)
	if err != nil || report["count"] != 0 || report["records"].([]object) == nil {
		t.Fatalf("%v %v", report, err)
	}
	var decoded []repairHistoryRecord
	if err := json.Unmarshal([]byte(`[{"code":"BX1","code_text":"诉求编号：BX1","fields":{}}]`), &decoded); err != nil {
		t.Fatal(err)
	}
	if _, err := summarizeRepairHistory("待评价", decoded); err == nil {
		t.Fatal("accepted a record without a date")
	}
}

// 现场「反馈日期」真实格式为 YYYY/MM/DD HH:mm:ss，必须原样保留时分秒。
// 编号与日期均为合成值，不对应任何真实记录。
func TestRepairHistoryDateFormat(t *testing.T) {
	for _, accepted := range []string{
		"2026/01/01 00:00:00", "2026/12/31 23:59:59", "2024/02/29 12:34:56",
	} {
		report, err := summarizeRepairHistory("办理中", []repairHistoryRecord{
			{Code: "BX1", CodeText: "诉求编号：BX1", Fields: map[string]string{"反馈日期": accepted}},
		})
		if err != nil {
			t.Fatalf("rejected real-shaped date %q: %v", accepted, err)
		}
		row := report["records"].([]object)[0]
		if row["date"] != accepted {
			t.Fatalf("date %q was not preserved verbatim: %v", accepted, row["date"])
		}
	}
	for _, rejected := range []string{
		"2026-01-01",             // 旧 DateOnly 格式
		"2026/01/01",             // 缺时分秒
		"2026/1/2 3:04:05",       // 未零填充
		"2026/01/01 08:09:10.00", // 多小数秒
		"2026/02/30 08:09:10",    // 不存在的日期
		"2026/01/01 25:00:00",    // 非法时刻
		"",                       // 空
	} {
		if _, err := summarizeRepairHistory("办理中", []repairHistoryRecord{
			{Code: "BX1", CodeText: "诉求编号：BX1", Fields: map[string]string{"反馈日期": rejected}},
		}); err == nil {
			t.Fatalf("accepted invalid date %q", rejected)
		}
	}
}

// 页面结构来自公开 H5 静态模板，记录内容全部为合成数据。
func TestRepairHistoryBrowserScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is needed to run the embedded browser script")
	}
	const fixture = `
const input = { url: "https://jsjb.seu.edu.cn/h5/", status: "办理中" };
const tabLabels = ["待受理", "办理中", "待评价", "已评价", "已取消"];
const myPath = "/h5/pages/my/My";
const recordPath = "/h5/pages/repair/repairRecord/RepairRecord";
const listResourcePath = "/api/v1/workorder/woInfo/woInfos/my/page";
const fixtureFilters = [["1", "0"], ["2", "0"], ["3", "0"], ["3", "1"], ["4", "0"]];
const state = {};
const Date = { now: () => state.clock };
function setTimeout(callback, wait) {
  state.clock += wait;
  while (state.pending[0]?.at <= state.clock) state.pending.shift().complete();
  callback();
}
function defer(delay, complete) {
  state.pending.push({ at: state.clock + delay, complete });
  state.pending.sort((a, b) => a.at - b.at);
}
function listResource(label, startTime, responseEnd) {
  const [status, evaluateStatus] = fixtureFilters[tabLabels.indexOf(label)];
  return {
    name: "https://jsjb.seu.edu.cn" + listResourcePath + "?pageNum=1&status=" + status + "&evaluateStatus=" + evaluateStatus,
    initiatorType: "xmlhttprequest", responseStatus: 200, startTime, responseEnd,
  };
}
const reset = patch => {
  Object.assign(state, {
    origin: "https://jsjb.seu.edu.cn", path: recordPath, selected: "待受理",
    clock: 100, entries: [], pending: [], loading: false, empty: true,
    records: [], nextRecords: [], initialRecords: [], mismatch: false, initialLoadedBeforeSwitch: false,
  }, patch);
  if (state.path === recordPath) state.entries.push(listResource(state.selected, 1, 35));
};
const recordBox = (codeText, rows) => {
  const labels = rows.map(([label, value]) => {
    const valueNode = { textContent: value };
    return { textContent: label, parentElement: { querySelector: sel => sel === ".value" ? valueNode : null } };
  });
  return {
    querySelector: sel => sel === ".code" ? { textContent: codeText } : null,
    querySelectorAll: sel => sel === ".content .min-label" ? labels : [],
  };
};
const visible = { getClientRects: () => [1] };
const define = (name, get) => Object.defineProperty(globalThis, name, { configurable: true, get });
define("location", () => ({
  origin: state.origin,
  hostname: new URL(state.origin).hostname,
  pathname: state.path,
}));
define("performance", () => ({
  timeOrigin: 1,
  now: () => state.clock,
  getEntriesByType: () => state.entries.slice(),
}));
define("getComputedStyle", () => node => ({ fontWeight: node.weight }));
define("document", () => ({
  querySelector: sel => sel === ".empty .no-data-text" && state.empty
    ? { textContent: "暂无数据", getClientRects: () => [1] } : null,
  querySelectorAll: sel => {
    if (sel === ".u-tab-item") {
      return tabLabels.map(text => ({ textContent: text, weight: text === state.selected ? "700" : "400" }));
    }
    if (sel === '[class*="loading"]') return state.loading ? [visible] : [];
    if (sel === ".recordBox .recordList") return state.records;
    return [];
  },
}));
const clicks = [];
const page = {
  async goto() { state.origin = "https://jsjb.seu.edu.cn"; state.path = "/h5/"; },
  async click(selector) {
    clicks.push(selector);
    if (selector.startsWith("css=.u-tab-item")) {
      const previous = state.selected;
      const wanted = tabLabels[Number(selector.split("nth=")[1])];
      const started = state.clock + 1;
      state.initialLoadedBeforeSwitch = state.entries.some(entry => entry.name.includes(listResourcePath));
      state.selected = wanted;
      state.records = [];
      state.empty = true;
      // An earlier filter or another page resource can finish after the click.
      defer(50, () => state.entries.push(listResource(previous, started, state.clock)));
      defer(100, () => state.entries.push({
        ...listResource(wanted, started, state.clock), name: "https://jsjb.seu.edu.cn/api/notification",
      }));
      if (!state.mismatch) defer(700, () => {
        state.entries.push(listResource(wanted, started, state.clock));
        state.records = state.nextRecords;
        state.empty = state.records.length === 0;
      });
    } else if (selector.includes("我的诉求")) {
      state.path = recordPath;
      const started = state.clock + 1;
      const initial = state.selected;
      defer(1000, () => {
        state.entries.push(listResource(initial, started, state.clock));
        state.records = state.initialRecords;
        state.empty = state.records.length === 0;
      });
    } else if (selector.includes("我的")) {
      state.path = myPath;
    }
  },
  async waitForFunction(fn, arg) { return fn(arg); },
  async evaluate(fn, arg) { return fn(arg); },
};
async function lookupTask() { return null; }
async function atLogin() { return false; }
async function open(target, url) { await target.goto(url); }
const oneRecord = () => [recordBox("诉求编号：JY000000000001", [
  ["反馈日期", "2026/01/01 08:09:10"], ["服务组", "测试服务组"], ["诉求内容：", "测试内容"],
])];
async function scenarios() {
  const scenario = async (name, patch, wanted) => {
    reset(patch);
    clicks.length = 0;
    const outcome = await readHistory(page, wanted, 1500);
    return { name, wanted, clicks: clicks.slice(), initialLoadedBeforeSwitch: state.initialLoadedBeforeSwitch, ...outcome };
  };
  return [
    await scenario("records", { path: "/h5/", nextRecords: oneRecord() }, "办理中"),
    await scenario("cold default", { path: "/h5/", initialRecords: oneRecord() }, "待受理"),
    await scenario("empty", { selected: "已评价", empty: true }, "待评价"),
    await scenario("stale", { mismatch: true, records: oneRecord(), empty: false }, "办理中"),
    await scenario("wrong evaluation status", { mismatch: true, selected: "已评价" }, "待评价"),
    await scenario("loading", { loading: true }, "办理中"),
    await scenario("origin", { origin: "https://jsjb.example.com" }, "办理中"),
    await scenario("route", { path: "/login" }, "办理中"),
    await scenario("tab", {}, "已归档"),
  ];
}
`
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(fixture + readRepairHistory + "\nconsole.log(JSON.stringify(await scenarios()));\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("browser script: %v\n%s", err, output)
	}
	var outcomes []struct {
		Name, State, Status, Path string
		Clicks                    []string
		Records                   []repairHistoryRecord
		InitialLoadedBeforeSwitch bool
	}
	if err := json.Unmarshal(output, &outcomes); err != nil || len(outcomes) != 9 {
		t.Fatalf("browser script returned %q: %v", output, err)
	}
	byName := map[string]int{}
	for index, outcome := range outcomes {
		byName[outcome.Name] = index
	}
	records := outcomes[byName["records"]]
	if records.State != "ok" || records.Status != "办理中" || !records.InitialLoadedBeforeSwitch || len(records.Records) != 1 ||
		records.Records[0].Code != "JY000000000001" || records.Records[0].Fields["反馈日期"] != "2026/01/01 08:09:10" ||
		records.Records[0].Fields["服务组"] != "测试服务组" || len(records.Records[0].Fields) != 2 {
		t.Fatalf("records scenario: %+v", records)
	}
	if _, leaked := records.Records[0].Fields["诉求内容"]; leaked {
		t.Fatalf("records scenario leaked non-minimal field: %+v", records.Records[0].Fields)
	}
	for _, want := range []string{`text="我的"`, `text="我的诉求"`, "css=.u-tab-item >> nth=1"} {
		if !slices.Contains(records.Clicks, want) {
			t.Fatalf("records scenario clicks %v missing %q", records.Clicks, want)
		}
	}
	if got := outcomes[byName["cold default"]]; got.State != "ok" || len(got.Records) != 1 {
		t.Fatalf("fresh default list: %+v", got)
	}
	for name, state := range map[string]string{
		"empty": "empty", "stale": "stale_unverified", "loading": "stale_unverified",
		"wrong evaluation status": "stale_unverified",
		"origin":                  "origin_unverified", "route": "route_unverified", "tab": "status_unverified",
	} {
		if got := outcomes[byName[name]]; got.State != state || (name == "empty" && len(got.Records) != 0) {
			t.Fatalf("%s scenario: %+v", name, got)
		}
	}
}
