package cli

import "testing"

func TestPortalApplicationMatchesInstance(t *testing.T) {
	result := portalTasksScript(t, `
const path = "/infoplus/form/demo/render";
const expected = { origin: appDetailOrigin, path, task: "example", statuses: appStatuses };
const span = node("表单标题与列表名称不同(已完成)");
document = node("", {}, { ".formTop .form_top_t > span": [span] });
location = { href: appDetailOrigin + path + "?task=example" };
const matched = appDetail(expected);
location = { href: appDetailOrigin + path + "?task=mismatch" };
const mismatch = appDetail(expected).state;
location = { href: appDetailOrigin + path + "?task=example&task=repeat" };
const duplicate = appDetail(expected).state;
console.log(JSON.stringify({matched, mismatch, duplicate}));
`)
	matched := result["matched"].(map[string]any)
	if matched["state"] != "ok" || matched["status"] != "已完成" || len(matched) != 2 ||
		result["mismatch"] == "ok" || result["duplicate"] == "ok" {
		t.Fatal(result)
	}
}

func TestPortalApplicationReport(t *testing.T) {
	stubPortalTasksBrowser(t, `{"state":"ok","scope":"first_visible_page","name":"测试事项","source":"测试系统","status":"已完成"}`)
	reply := readResult(t, 0, "portal", "application", "测试事项", "--source", "测试系统")
	if reply["status"] != "已完成" || reply["scope"] != "first_visible_page" {
		t.Fatal(reply)
	}
}
