package cli

import (
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// 守卫：脚本只读、只发白名单接口、不带写操作接口。
// ---------------------------------------------------------------------------

// 会写数据或改页面状态的调用，一个都不许出现在 evaluation.js 里。
var evaluationForbiddenCalls = []string{
	".click(", ".submit(", ".fill(", ".type(", ".press(", "setAttribute", "innerHTML",
	"outerHTML", "insertAdjacentHTML", "document.write", "setItem", "document.cookie",
	".value =", "location.href =", "location.assign", "location.replace",
}

// 写操作相关的中文按钮字样：只读脚本里不许出现。
var evaluationForbiddenWords = []string{
	"提交", "保存", "确定", "评价", "报名", "删除", "修改", "新增", "填写", "上传", "确认",
}

// 写操作接口的名字片段：一个都不许出现在脚本里。
var evaluationForbiddenFragments = []string{
	"gxxssfydts", "xswj", "submit", "save", "update", "insert", "delete", "modify",
}

// 脚本里出现的 .do 接口后缀必须是它们的子集。
var evaluationAllowedSuffixes = []string{
	"/cxxtcs.do", "/cxdqfwqsj.do", "/xnxqzd.do", "/cxxspjwcqk.do", "/cxxslsjlsl.do",
	"/cxwckfksl.do", "/cxdwpj.do",
}

var evaluationSuffixLiteral = regexp.MustCompile(`"/[A-Za-z0-9_]+\.do"`)

func evaluationScriptSource(t *testing.T) string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("browser", "evaluation.js"))
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func TestEvaluationScriptIsReadOnly(t *testing.T) {
	source := evaluationScriptSource(t)
	for _, forbidden := range evaluationForbiddenCalls {
		if strings.Contains(source, forbidden) {
			t.Errorf("evaluation.js 出现了写操作调用 %q", forbidden)
		}
	}
	for _, word := range evaluationForbiddenWords {
		if strings.Contains(source, word) {
			t.Errorf("evaluation.js 出现了写操作相关的字样 %q", word)
		}
	}
	lower := strings.ToLower(source)
	for _, fragment := range evaluationForbiddenFragments {
		if strings.Contains(lower, fragment) {
			t.Errorf("evaluation.js 提到了写操作接口片段 %q", fragment)
		}
	}
}

func TestEvaluationScriptOnlyCallsAllowedEndpoints(t *testing.T) {
	source := evaluationScriptSource(t)
	found := map[string]bool{}
	for _, literal := range evaluationSuffixLiteral.FindAllString(source, -1) {
		suffix := strings.Trim(literal, `"`)
		found[suffix] = true
		if !slices.Contains(evaluationAllowedSuffixes, suffix) {
			t.Errorf("evaluation.js 出现了白名单之外的接口 %q", suffix)
		}
	}
	for _, allowed := range evaluationAllowedSuffixes {
		if !found[allowed] {
			t.Errorf("evaluation.js 缺少白名单接口 %q", allowed)
		}
	}
	// 模块路径只能有一个：所有接口都从它拼出来。
	if strings.Count(source, `"/pjfwapp/sys/wspjyyapp/modules/xspj"`) != 1 {
		t.Fatal("evaluation.js 的模块路径应当只出现一次")
	}
}

// ---------------------------------------------------------------------------
// node 合成台：脚本按真实逻辑跑，页面接口用假的。
// ---------------------------------------------------------------------------

const evaluationFixture = `
const emitted = [];
const emit = value => emitted.push(value);
let input = { space: null, resume: false };
let location = {
  origin: "https://pjxt.seu.edu.cn",
  pathname: "/pjfwapp/sys/wspjyyapp/*default/index.do",
  href: "https://pjxt.seu.edu.cn/pjfwapp/sys/wspjyyapp/*default/index.do",
};
const fetchCalls = [];
const routes = {};
async function fetch(url, options) {
  const body = options?.body ?? null;
  fetchCalls.push({ url: String(url), method: options?.method ?? "GET", body, headers: options?.headers ?? null });
  const route = routes[String(url)];
  if (!route) return { status: 404, async text() { return "404 Not Found"; } };
  const reply = typeof route === "function" ? route(String(url), body) : route;
  return { status: reply.status ?? 200, async text() { return reply.text ?? ""; } };
}
const module = "/pjfwapp/sys/wspjyyapp/modules/xspj";
const emapText = (name, rows, extra) => JSON.stringify({
  code: "0",
  datas: {
    [name]: {
      extParams: { code: 1, logId: "L1", msg: "", totalPage: rows.length ? 1 : 0 },
      pageSize: 20, rows, totalSize: rows.length, ...(extra ?? {}),
    },
  },
});
const pendingRow = {
  WJDM: "W2", WJMC: "待评问卷", WJMC_EN: "pending", PCDM: "P2", PGLXDM: "01", PJFS: "1",
  SFPG: "0", SFWC: "0", KSSJ: "2026-12-01", JSSJ: "2026-12-20", PJYS: 3600, BPJS: "测试教师",
};
const historyRow = {
  WJDM: "W1", WJMC: "已评问卷", WJMC_EN: "done", PCDM: "P1", PGLXDM: "01", PJFS: "1",
  SFPG: "1", SFWC: "1", KSSJ: "2026-11-01", JSSJ: "2026-11-20", PJYS: 3600, BPJS: "测试教师",
};
const installDefaults = () => {
  routes[module + "/cxxtcs.do"] = { text: emapText("cxxtcs", [
    { CSZA: "2026-2027-1", CSZB: "2026-2027学年第一学期", BZ: "2026-2027-1" },
  ]) };
  routes[module + "/cxdqfwqsj.do"] = { text: emapText("cxdqfwqsj", [{ CURRTIME: "2026-12-10 10:00:00" }]) };
  routes[module + "/xnxqzd.do"] = { text: emapText("xnxqzd", [
    { XNXQDM: "2026-2027-1", XNXQMC: "2026-2027学年第一学期", PX: 1 },
  ]) };
  routes[module + "/cxxspjwcqk.do"] = { text: emapText("cxxspjwcqk", [
    { XSPJSL: 2, STPJSL: 0, GCXPJSL: 0, KTPJSL: 0, WPS: 2, YPS: 1, ZS: 3 },
  ]) };
  routes[module + "/cxxslsjlsl.do"] = { text: emapText("cxxslsjlsl", [
    { XSPJSL: 1, GCXPJSL: 0, KTPJSL: 0, YPS: 1 },
  ]) };
  routes[module + "/cxwckfksl.do"] = { text: emapText("cxwckfksl", [{ NUM: 0 }]) };
  routes[module + "/cxdwpj.do"] = (_url, body) => {
    const params = new URLSearchParams(body ?? "");
    return { text: emapText("cxdwpj", params.get("SFPG") === "1" ? [historyRow] : [pendingRow]) };
  };
};
let openReply = false;
let handedOff = 0;
let lookupReply = null;
const authHosts = ["auth.seu.edu.cn", "newids.seu.edu.cn", "ids.seu.edu.cn"];
const page = { async evaluate(fn, args) { return await fn(args); } };
const task = {
  spaceId: 12,
  async tabs() { return [{ url: "about:blank", label: null, page: "p0" }]; },
  async pages() { return [page]; },
  async adopt() { return page; },
  page() { return page; },
  async handOff() { handedOff++; },
};
const useSpace = () => { lookupReply = { task, newSpace: true }; };
async function lookupTask() { return lookupReply; }
async function open() { return openReply; }
async function atLogin() { return openReply; }
const lastEmitted = () => emitted[emitted.length - 1] ?? null;
const collectOptions = () => ({
  origin: "https://pjxt.seu.edu.cn",
  endpoints: evaluationEndpoints,
  allowed: evaluationAllowedPaths,
  termSetting: evaluationTermSetting,
  termOrder: evaluationTermOrder,
  listFilters: evaluationListFilters,
  fields: evaluationFields,
});
`

func evaluationScript(t *testing.T, scenario string) object {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is needed to run the embedded browser script")
	}
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(evaluationFixture + readEvaluation + "\n" + scenario)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("browser script: %v\n%s", err, output)
	}
	var reply object
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &reply); err != nil {
		t.Fatalf("decode %q: %v", output, err)
	}
	return reply
}

func TestEvaluationCollectReadsPendingAndHistory(t *testing.T) {
	reply := evaluationScript(t, `
installDefaults();
const collected = await evaluationCollect(collectOptions());
console.log(JSON.stringify({ collected, calls: fetchCalls }));
`)
	collected := object(reply["collected"].(map[string]any))
	if collected["state"] != "ok" {
		t.Fatalf("unexpected state: %v", collected)
	}
	term := object(collected["term"].(map[string]any))
	if term["code"] != "2026-2027-1" || term["name"] != "2026-2027学年第一学期" {
		t.Fatalf("the current term must come from the service: %v", term)
	}
	pending := object(collected["pending"].(map[string]any))
	if pending["state"] != "ok" || pending["empty"] != false {
		t.Fatalf("pending list was not read: %v", pending)
	}
	pendingRow := object(pending["rows"].([]any)[0].(map[string]any))
	if pendingRow["WJDM"] != "W2" || pendingRow["SFPG"] != "0" {
		t.Fatalf("pending row lost declared fields: %v", pendingRow)
	}
	if pending["fields_source"] != "app_code_unverified" {
		t.Fatalf("field names are not measured yet and must say so: %v", pending)
	}
	history := object(collected["history"].(map[string]any))
	if history["state"] != "ok" || history["empty"] != false {
		t.Fatalf("history list was not read: %v", history)
	}
	counts := object(collected["counts"].(map[string]any))
	pendingCounts := object(counts["pending"].(map[string]any))
	countRow := object(pendingCounts["rows"].([]any)[0].(map[string]any))
	if countRow["XSPJSL"] != float64(2) || countRow["WPS"] != float64(2) {
		t.Fatalf("pending counts were not read: %v", countRow)
	}
	// 只发白名单接口，且问卷列表按应用自己的筛选发两次（待评与历史）。
	calls := reply["calls"].([]any)
	seen := map[string]int{}
	for _, entry := range calls {
		call := object(entry.(map[string]any))
		url := call["url"].(string)
		if !slices.Contains(evaluationEndpoints, url) {
			t.Fatalf("a request went outside the allowlist: %v", call)
		}
		if call["method"] != "POST" {
			t.Fatalf("the application queries with POST: %v", call)
		}
		seen[url]++
	}
	if seen["/pjfwapp/sys/wspjyyapp/modules/xspj/cxdwpj.do"] != 2 {
		t.Fatalf("the questionnaire list must be queried for pending and history: %v", seen)
	}
	bodies := map[string]string{}
	for _, entry := range calls {
		call := object(entry.(map[string]any))
		if strings.HasSuffix(call["url"].(string), "/cxdwpj.do") {
			body, _ := call["body"].(string)
			params := parseForm(t, body)
			bodies[params["SFPG"]] = body
		}
	}
	for _, want := range []string{"0", "1"} {
		body, present := bodies[want]
		if !present {
			t.Fatalf("no questionnaire request for SFPG=%s: %v", want, bodies)
		}
		params := parseForm(t, body)
		if params["XNXQDM"] != "2026-2027-1" || params["PGLXDM"] != "01" ||
			params["SFKF"] != "1" || params["SFFB"] != "1" {
			t.Fatalf("the list filters must match the application: %v", params)
		}
	}
}

func parseForm(t *testing.T, body string) map[string]string {
	t.Helper()
	values, err := url.ParseQuery(body)
	if err != nil {
		t.Fatalf("malformed form body %q: %v", body, err)
	}
	params := map[string]string{}
	for key, list := range values {
		if len(list) > 0 {
			params[key] = list[0]
		}
	}
	return params
}

func TestEvaluationCollectReportsEmptyOnlyWhenServerSaysSo(t *testing.T) {
	reply := evaluationScript(t, `
installDefaults();
routes[module + "/cxdwpj.do"] = { text: emapText("cxdwpj", []) };
const collected = await evaluationCollect(collectOptions());
console.log(JSON.stringify(collected));
`)
	if reply["state"] != "ok" {
		t.Fatalf("server-declared empty lists must be accepted: %v", reply)
	}
	for _, key := range []string{"pending", "history"} {
		node := object(reply[key].(map[string]any))
		if node["state"] != "ok" || node["empty"] != true {
			t.Fatalf("%s was not accepted as empty: %v", key, node)
		}
	}

	changed := evaluationScript(t, `
installDefaults();
routes[module + "/cxdwpj.do"] = { text: emapText("cxdwpj", [], { totalSize: 4 }) };
const collected = await evaluationCollect(collectOptions());
console.log(JSON.stringify(collected));
`)
	pending := object(changed["pending"].(map[string]any))
	if pending["state"] != "structure_unverified" || pending["reason"] != "empty_without_zero_total" {
		t.Fatalf("an empty list without a zero total must not pass: %v", pending)
	}
}

func TestEvaluationCollectFailsExplicitly(t *testing.T) {
	for _, test := range []struct {
		name     string
		scenario string
		state    string
		group    string
	}{
		{
			name: "application forbids the session",
			scenario: `installDefaults();
routes[module + "/cxxtcs.do"] = { status: 403, text: "<html>403</html>" };`,
			state: "app_forbidden",
		},
		{
			name: "endpoint missing",
			scenario: `installDefaults();
routes[module + "/cxxtcs.do"] = { status: 404, text: "404" };`,
			state: "endpoint_missing",
		},
		{
			name: "not json",
			scenario: `installDefaults();
routes[module + "/cxxtcs.do"] = { text: "<html>login</html>" };`,
			state: "response_unverified",
		},
		{
			name: "unknown envelope",
			scenario: `installDefaults();
routes[module + "/cxxtcs.do"] = { text: JSON.stringify({ code: "0", result: [] }) };`,
			state: "structure_unverified",
		},
		{
			name: "service rejected the query",
			scenario: `installDefaults();
routes[module + "/cxxtcs.do"] = { text: JSON.stringify({ code: "500", msg: "boom" }) };`,
			state: "request_rejected",
		},
		{
			name: "term parameters not confirmed",
			scenario: `installDefaults();
routes[module + "/cxxtcs.do"] = { text: emapText("cxxtcs", [{ CSZA: "2026-2027-1" }], { extParams: { code: 0 } }) };`,
			state: "term_unverified",
		},
		{
			name: "no current term",
			scenario: `installDefaults();
routes[module + "/cxxtcs.do"] = { text: emapText("cxxtcs", []) };`,
			state: "no_current_term",
		},
		{
			name: "row is not an object",
			scenario: `installDefaults();
routes[module + "/cxxspjwcqk.do"] = { text: emapText("cxxspjwcqk", ["oops"]) };`,
			state: "fields_unverified",
			group: "counts.pending",
		},
		{
			name:     "foreign origin",
			scenario: `location = { origin: "https://auth.seu.edu.cn", pathname: "/dist/", href: "https://auth.seu.edu.cn/dist/" };`,
			state:    "origin_unverified",
			group:    "",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply := evaluationScript(t, test.scenario+`
const collected = await evaluationCollect(collectOptions());
console.log(JSON.stringify(collected));
`)
			node := reply
			for _, part := range strings.Split(test.group, ".") {
				if part == "" {
					continue
				}
				child, ok := node[part].(map[string]any)
				if !ok {
					t.Fatalf("%s: %s is missing: %v", test.name, test.group, reply)
				}
				node = object(child)
			}
			if node["state"] != test.state {
				t.Fatalf("%s: want %q, got %v", test.name, test.state, node)
			}
		})
	}
}

func TestEvaluationRunStates(t *testing.T) {
	for _, test := range []struct {
		name     string
		scenario string
		state    string
		handOff  bool
	}{
		{
			name:     "ok",
			scenario: `useSpace(); installDefaults();`,
			state:    "ok",
		},
		{
			name: "truncated first page",
			scenario: `useSpace(); installDefaults();
routes[module + "/cxdwpj.do"] = { text: emapText("cxdwpj", [pendingRow], { totalSize: 5 }) };`,
			state: "partial",
		},
		{
			name: "one group failed",
			scenario: `useSpace(); installDefaults();
routes[module + "/cxwckfksl.do"] = { text: JSON.stringify({ code: "0", datas: {} }) };`,
			state: "structure_unverified",
		},
		{
			name:     "not logged in",
			scenario: `useSpace(); installDefaults(); openReply = true;`,
			state:    "login_required",
			handOff:  true,
		},
		{
			name:     "no task space",
			scenario: `lookupReply = null;`,
			state:    "no_space",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply := evaluationScript(t, test.scenario+`
await run();
console.log(JSON.stringify({ ...(lastEmitted() ?? {}), emitted: emitted.length, handed_off: handedOff }));
`)
			if test.state == "no_space" {
				if reply["emitted"] != float64(0) {
					t.Fatalf("%s: nothing may be emitted without a task space: %v", test.name, reply)
				}
				return
			}
			if reply["state"] != test.state {
				t.Fatalf("%s: want %q, got %v", test.name, test.state, reply)
			}
			if test.handOff && reply["handed_off"] != float64(1) {
				t.Fatalf("%s: the space must be handed back for login: %v", test.name, reply)
			}
			if !test.handOff && reply["handed_off"] != float64(0) {
				t.Fatalf("%s: no hand-off expected: %v", test.name, reply)
			}
			if test.state == "ok" || test.state == "partial" {
				if reply["service"] != "本科评教" || reply["entry"] != evaluationEntry {
					t.Fatalf("%s: service and entry must be reported: %v", test.name, reply)
				}
				if notes, _ := reply["notes"].([]any); len(notes) == 0 {
					t.Fatalf("%s: notes must say what is unverified: %v", test.name, reply)
				}
			}
		})
	}
}

func TestEvaluationRunReportsApplicationForbidden(t *testing.T) {
	reply := evaluationScript(t, `useSpace(); installDefaults();
routes[module + "/cxxtcs.do"] = { status: 403, text: "<html>403</html>" };
await run();
console.log(JSON.stringify(lastEmitted()));
`)
	if reply["state"] != "app_forbidden" || reply["service"] != "本科评教" {
		t.Fatalf("a forbidden application must be reported explicitly: %v", reply)
	}
	if hint, _ := reply["hint"].(string); hint == "" {
		t.Fatalf("the reason must be explained: %v", reply)
	}
}

// ---------------------------------------------------------------------------
// 命令层：假 ego-browser 放 PATH，覆盖退出码与结构核验。
// ---------------------------------------------------------------------------

func stubEvaluationBrowser(t *testing.T, reply string) string {
	t.Helper()
	bin := t.TempDir()
	calls := filepath.Join(bin, "browser-input")
	driver := "#!/bin/sh\n" +
		"IFS= read -r input\n" +
		"printf '%s\\n' \"$input\" > \"$SEU_CLI_TEST_EVALUATION_INPUT\"\n" +
		"/bin/cat > /dev/null\n" +
		"printf 'SEU_CLI_RESULT %s\\n' \"$(/bin/cat \"$SEU_CLI_TEST_EVALUATION_REPLY\")\"\n"
	if err := os.WriteFile(filepath.Join(bin, "ego-browser"), []byte(driver), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "reply"), []byte(reply), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SEU_CLI_TEST_EVALUATION_INPUT", calls)
	t.Setenv("SEU_CLI_TEST_EVALUATION_REPLY", filepath.Join(bin, "reply"))
	t.Setenv("PATH", bin)
	return calls
}

const evaluationOkReply = `{
  "state": "ok", "service": "本科评教",
  "entry": "https://pjxt.seu.edu.cn/pjfwapp/sys/wspjyyapp/*default/index.do",
  "app": "wspjyyapp", "module": "xspj",
  "term": {
    "code": "2026-2027-1", "name": "2026-2027学年第一学期", "name_en": null,
    "source": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxxtcs.do"
  },
  "server_time": {
    "key": "server_time", "state": "ok",
    "endpoint": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxdqfwqsj.do", "code": "0",
    "total_size": 1, "page_size": 20, "ext_params": {"code": 1, "total_page": 1},
    "empty": false, "rows": [{"CURRTIME": "2026-12-10 10:00:00"}],
    "missing_fields": [], "fields_source": "app_code_unverified"
  },
  "terms": {
    "key": "terms", "state": "ok",
    "endpoint": "/pjfwapp/sys/wspjyyapp/modules/xspj/xnxqzd.do", "code": "0",
    "total_size": 1, "page_size": 20, "ext_params": {"code": 1, "total_page": 1},
    "empty": false, "rows": [{"XNXQDM": "2026-2027-1"}],
    "missing_fields": [], "fields_source": "unverified"
  },
  "counts": {
    "pending": {
      "key": "counts.pending", "state": "ok",
      "endpoint": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxxspjwcqk.do", "code": "0",
      "total_size": 1, "page_size": 20, "ext_params": {"code": 1, "total_page": 1},
      "empty": false, "rows": [{"XSPJSL": 2, "WPS": 2}],
      "missing_fields": [], "fields_source": "app_code_unverified"
    },
    "history": {
      "key": "counts.history", "state": "ok",
      "endpoint": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxxslsjlsl.do", "code": "0",
      "total_size": 1, "page_size": 20, "ext_params": {"code": 1, "total_page": 1},
      "empty": false, "rows": [{"XSPJSL": 1, "YPS": 1}],
      "missing_fields": [], "fields_source": "app_code_unverified"
    },
    "unread_feedback": {
      "key": "counts.unread_feedback", "state": "ok",
      "endpoint": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxwckfksl.do", "code": "0",
      "total_size": 1, "page_size": 20, "ext_params": {"code": 1, "total_page": 1},
      "empty": false, "rows": [{"NUM": 0}],
      "missing_fields": [], "fields_source": "app_code_unverified"
    }
  },
  "pending": {
    "key": "pending", "state": "ok",
    "endpoint": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxdwpj.do", "code": "0",
    "total_size": 1, "page_size": 20, "ext_params": {"code": 1, "total_page": 1},
    "empty": false, "rows": [{"WJDM": "W2", "WJMC": "待评问卷", "SFPG": "0"}],
    "missing_fields": [], "fields_source": "app_code_unverified"
  },
  "history": {
    "key": "history", "state": "ok",
    "endpoint": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxdwpj.do", "code": "0",
    "total_size": 1, "page_size": 20, "ext_params": {"code": 1, "total_page": 1},
    "empty": false, "rows": [{"WJDM": "W1", "WJMC": "已评问卷", "SFPG": "1"}],
    "missing_fields": [], "fields_source": "app_code_unverified"
  },
  "failures": [], "truncated": false, "pagination_semantics": "unverified",
  "notes": ["接口地址与行字段取自应用自己的模块脚本。"], "new_space": false
}`

func TestEvaluationSchema(t *testing.T) {
	schema := readResult(t, 0, "schema", "evaluation")
	if schema["authentication"] != "browser_session" || schema["effect"] != "read" {
		t.Fatal(schema)
	}
	flags := map[string]object{}
	for _, parameter := range schema["parameters"].([]any) {
		flag := object(parameter.(map[string]any))
		flags[flag["name"].(string)] = flag
	}
	if len(flags) != 2 || flags["space"]["default"] != nil || flags["resume"]["type"] != "boolean" {
		t.Fatal(flags)
	}
}

func TestEvaluationCommandReportsVerifiedResult(t *testing.T) {
	calls := stubEvaluationBrowser(t, compactBrowserReply(t, evaluationOkReply))
	data := readResult(t, 0, "evaluation")
	if data["state"] != "ok" || data["service"] != "本科评教" {
		t.Fatal(data)
	}
	if _, present := data["new_space"]; present {
		t.Fatalf("new_space must not reach the output: %v", data)
	}
	input, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(input), `"resume":false`) {
		t.Fatalf("session flags must reach the browser: %s", input)
	}
}

func TestEvaluationCommandFailsExplicitly(t *testing.T) {
	for _, test := range []struct {
		name  string
		reply string
		state string
	}{
		{"login pending", `{"state":"login_required","space":9}`, "login_required"},
		{"application forbidden", `{"state":"app_forbidden","endpoint":"/pjfwapp/sys/wspjyyapp/modules/xspj/cxxtcs.do"}`, "app_forbidden"},
		{"no current term", `{"state":"no_current_term"}`, "no_current_term"},
		{"tab ambiguous", `{"state":"evaluation_tab_ambiguous","tabs":3,"service_tabs":2}`, "evaluation_tab_ambiguous"},
		{"browser error", `{"state":"browser_error"}`, "browser_error"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stubEvaluationBrowser(t, compactBrowserReply(t, test.reply))
			data := readResult(t, 1, "evaluation")
			if data["state"] != test.state {
				t.Fatalf("want %q, got %v", test.state, data)
			}
		})
	}
}

func TestEvaluationCommandRejectsUnverifiedReplies(t *testing.T) {
	for _, test := range []struct {
		name  string
		reply string
	}{
		{
			name:  "endpoint outside the allowlist",
			reply: strings.Replace(evaluationOkReply, "/pjfwapp/sys/wspjyyapp/modules/xspj/cxdwpj.do", "/pjfwapp/sys/wspjyyapp/modules/xspj/cxdwpj_export.do", 1),
		},
		{
			name:  "term source outside the allowlist",
			reply: strings.Replace(evaluationOkReply, `"source": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxxtcs.do"`, `"source": "/pjfwapp/sys/wspjyyapp/modules/xspj/cxxtcs2.do"`, 1),
		},
		{
			name:  "term without a code",
			reply: strings.Replace(evaluationOkReply, `"code": "2026-2027-1", "name"`, `"code": "", "name"`, 1),
		},
		{
			name:  "unexpected top level key",
			reply: strings.Replace(evaluationOkReply, `"failures": []`, `"failures": [], "user_id": "U1"`, 1),
		},
		{
			name: "empty marker disagrees with rows",
			reply: strings.Replace(evaluationOkReply,
				`"empty": false, "rows": [{"WJDM": "W2", "WJMC": "待评问卷", "SFPG": "0"}]`,
				`"empty": true, "rows": [{"WJDM": "W2", "WJMC": "待评问卷", "SFPG": "0"}]`, 1),
		},
		{
			name: "field source claims to be measured",
			reply: strings.Replace(evaluationOkReply, `"fields_source": "app_code_unverified"`,
				`"fields_source": "measured"`, 1),
		},
		{
			name:  "partial without truncation",
			reply: strings.Replace(evaluationOkReply, `"state": "ok"`, `"state": "partial"`, 1),
		},
		{
			name:  "truncated flag disagrees with the totals",
			reply: strings.Replace(evaluationOkReply, `"truncated": false`, `"truncated": true`, 1),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			stubEvaluationBrowser(t, compactBrowserReply(t, test.reply))
			data := readResult(t, 1, "evaluation")
			if data["state"] != "evaluation_unverified" {
				t.Fatalf("want evaluation_unverified, got %v", data)
			}
			if reason, _ := data["reason"].(string); reason == "" {
				t.Fatalf("the reason must be reported: %v", data)
			}
		})
	}
}
