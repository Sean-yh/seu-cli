package cli

import (
	"strings"
	"testing"
)

// 一次查看看判定本身（不等跳转）：signOnView 是纯函数，直接看它对一页给出什么。
const signOnViewProbe = `
const page = pageOf([STEP]);
const view = await page.evaluate(signOnView, authHosts);
console.log(JSON.stringify({ login: view.login, passing: view.passing, loaded: view.loaded, gateway: view.gateway ?? false }));
`

// 走完整的等待循环：login 是结论，looks 是看了几眼。
const signOnWaitProbe = `
const page = pageOf(STEPS);
const login = await atLogin(page, TIMEOUT);
console.log(JSON.stringify({ login, looks: page.looks }));
`

func signOnViewOf(t *testing.T, step string) object {
	t.Helper()
	return signOnScript(t, strings.Replace(signOnViewProbe, "STEP", step, 1))
}

func signOnWaitOf(t *testing.T, signOn string, steps string, timeout string) object {
	t.Helper()
	scenario := strings.Replace(signOnWaitProbe, "STEPS", steps, 1)
	return signOnScriptWith(t, signOn, strings.Replace(scenario, "TIMEOUT", timeout, 1))
}

// 判定规则逐条钉死：passing 表示「可能还在中转，还要等地址停住」，
// login 表示地址停住（或当场就能确定）之后的结论。
func TestSignOnViewDecisions(t *testing.T) {
	for _, test := range []struct {
		name    string
		step    string
		login   bool
		passing bool
		loaded  bool
	}{
		// 认证域：有密码框才当场判登录，其余一律先当中转。
		{"auth form", `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text", "password"] }`, true, false, true},
		{"auth without inputs", `{ host: "auth.seu.edu.cn", path: "/dist/" }`, true, true, true},
		{"auth text only", `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text"] }`, true, true, true},
		{"auth captcha only", `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text", "text"] }`, true, true, true},
		{"auth hidden only", `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: [{ type: "hidden" }] }`, true, true, true},
		{"auth unrendered only", `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: [{ type: "text", hidden: true }] }`, true, true, true},
		{"auth still loading", `{ host: "auth.seu.edu.cn", path: "/dist/", readyState: "loading" }`, true, true, false},
		{"newids form", `{ host: "newids.seu.edu.cn", path: "/cas/login", inputs: ["text", "password"] }`, true, false, true},
		{"ids form", `{ host: "ids.seu.edu.cn", path: "/authserver/login", inputs: ["text", "password"] }`, true, false, true},
		{"ids text only", `{ host: "ids.seu.edu.cn", path: "/authserver/login", inputs: ["text"] }`, true, true, true},

		// 同源 iframe 里的表单同样算数；跨源读不到就按读不到处理，不能抛错。
		{"auth password in a same-origin frame", `{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: ["text", "password"] }] }`, true, false, true},
		{"auth text only in a same-origin frame", `{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: ["text"] }] }`, true, true, true},
		{"auth hidden only in a frame", `{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: [{ type: "hidden" }] }] }`, true, true, true},
		{"auth unrendered only in a frame", `{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: [{ type: "text", hidden: true }] }] }`, true, true, true},
		{"auth form split over top and frame", `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text"], frames: [{ inputs: ["password"] }] }`, true, false, true},
		{"auth cross-origin frame", `{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ crossOrigin: true, inputs: ["password"] }] }`, true, true, true},
		{"auth frame that throws", `{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ throws: true, inputs: ["password"] }] }`, true, true, true},

		// 裸域 seu.edu.cn 也是本校域名。
		{"bare domain password", `{ host: "seu.edu.cn", inputs: ["password"] }`, true, true, true},
		{"bare domain password in a frame", `{ host: "seu.edu.cn", frames: [{ inputs: ["password"] }] }`, true, true, true},
		{"bare domain without inputs", `{ host: "seu.edu.cn", path: "/index.html" }`, false, false, true},
		{"bare domain ticket", `{ host: "seu.edu.cn", path: "/sso/ticket=ST-1" }`, false, true, true},
		{"campus password", `{ host: "ehall.seu.edu.cn", inputs: ["password"] }`, true, true, true},
		{"campus password in a frame", `{ host: "ehall.seu.edu.cn", frames: [{ inputs: ["password"] }] }`, true, true, true},
		// 跨源 iframe 里的密码框读不到：这一页不算登录页，也不会因为读不到而抛错。
		{"campus cross-origin frame", `{ host: "ehall.seu.edu.cn", frames: [{ crossOrigin: true, inputs: ["password"] }] }`, false, false, true},
		{"campus frame that throws", `{ host: "ehall.seu.edu.cn", frames: [{ throws: true, inputs: ["password"] }] }`, false, false, true},
		// 长得像本校的域名不是本校。
		{"lookalike host", `{ host: "seu.edu.cn.evil.com", inputs: ["password"] }`, false, false, true},
		{"lookalike prefix", `{ host: "notseu.edu.cn", inputs: ["password"] }`, false, false, true},
		{"password elsewhere", `{ host: "example.com", inputs: ["password"] }`, false, false, true},

		// ticket：查询串、hash、路径段都算中转。
		{"ticket in the query", `{ host: "todo.seu.edu.cn", path: "/h5/pages/login/LoginSso", search: "?ticket=ST-test" }`, false, true, true},
		{"ticket in the hash", `{ host: "todo.seu.edu.cn", path: "/h5/pages/login/LoginSso", hash: "#ticket=ST-test" }`, false, true, true},
		{"ticket in a path segment", `{ host: "todo.seu.edu.cn", path: "/sso/ticket=ST-test" }`, false, true, true},
		{"ticket as a path segment", `{ host: "todo.seu.edu.cn", path: "/sso/ticket/ST-test" }`, false, true, true},
		{"ticket behind a semicolon", `{ host: "todo.seu.edu.cn", path: "/h5/pages/login/LoginSso;ticket=ST-test" }`, false, true, true},
		{"ticket on the bare domain path", `{ host: "seu.edu.cn", path: "/ticket" }`, false, true, true},
		{"ordinary target page", `{ host: "todo.seu.edu.cn", path: "/h5/pages/my/TodoList" }`, false, false, true},
		// 名字里带 ticket 但不是 ticket 的路径不算中转。
		{"tickets path", `{ host: "todo.seu.edu.cn", path: "/support/tickets/1" }`, false, false, true},
		{"ticketing path", `{ host: "todo.seu.edu.cn", path: "/ticketing" }`, false, false, true},
		{"myticket path", `{ host: "todo.seu.edu.cn", path: "/myticket=1" }`, false, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply := signOnViewOf(t, test.step)
			if reply["login"] != test.login || reply["passing"] != test.passing || reply["loaded"] != test.loaded {
				t.Fatalf("want login %v / passing %v / loaded %v, got %v",
					test.login, test.passing, test.loaded, reply)
			}
		})
	}
}

// 登录表单嵌在同源 iframe 里时，顶层文档一个输入框都没有：
// 以前只能等地址停住才下结论，现在第一眼就能认出密码框。
func TestSignOnFormInsideSameOriginFrame(t *testing.T) {
	reply := signOnWaitOf(t, `{}`,
		`[{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: ["text", "password"] }] }]`, "1000")
	if reply["login"] != true || reply["looks"] != float64(1) {
		t.Fatalf("a password box in a same-origin frame is a login page at once: %v", reply)
	}
	// iframe 里只有非密码输入框：仍然先当中转，等地址停住。
	pending := signOnWaitOf(t, `{"signon":{"timeout":2000,"settle":0}}`,
		`[{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: ["text"] }] }]`, "2000")
	if pending["login"] != true || pending["looks"] != float64(2) {
		t.Fatalf("a frame without a password box must wait for the address to settle: %v", pending)
	}
	// 跨源 iframe 读不到：既不能抛错，也不能把它当成密码框。
	crossOrigin := signOnWaitOf(t, `{}`,
		`[{ host: "ehall.seu.edu.cn", frames: [{ crossOrigin: true, inputs: ["password"] }] }]`, "1000")
	if crossOrigin["login"] != false || crossOrigin["looks"] != float64(1) {
		t.Fatalf("a cross-origin frame cannot be read and must not decide anything: %v", crossOrigin)
	}
	throwing := signOnWaitOf(t, `{}`,
		`[{ host: "ehall.seu.edu.cn", frames: [{ throws: true, inputs: ["password"] }] }]`, "1000")
	if throwing["login"] != false || throwing["looks"] != float64(1) {
		t.Fatalf("a frame that throws on access must not break the judgement: %v", throwing)
	}
	// iframe 里的隐藏域和未渲染的输入框同样不算输入框：中转照走。
	hidden := signOnWaitOf(t, `{}`,
		`[{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: [{ type: "hidden" }] }] }, landing, target]`, "1000")
	if hidden["login"] != false || hidden["looks"] != float64(3) {
		t.Fatalf("a hidden field in a frame must not count as a form: %v", hidden)
	}
	unrendered := signOnWaitOf(t, `{}`,
		`[{ host: "auth.seu.edu.cn", path: "/dist/", frames: [{ inputs: [{ type: "text", hidden: true }] }] }, landing, target]`, "1000")
	if unrendered["login"] != false || unrendered["looks"] != float64(3) {
		t.Fatalf("an unrendered input in a frame must not count as a form: %v", unrendered)
	}
}

// 裸域 seu.edu.cn 上的密码框页要按本校页面处理：先等地址停住，再判成登录页。
func TestSignOnBareDomainIsCampus(t *testing.T) {
	settled := signOnWaitOf(t, `{"signon":{"timeout":2000,"settle":0}}`,
		`[{ host: "seu.edu.cn", inputs: ["password"] }]`, "2000")
	if settled["login"] != true || settled["looks"] != float64(2) {
		t.Fatalf("a password box on the bare domain is a login page once it settles: %v", settled)
	}
	passed := signOnWaitOf(t, `{}`,
		`[{ host: "seu.edu.cn", inputs: ["password"] }, landing, target]`, "1000")
	if passed["login"] != false || passed["looks"] != float64(3) {
		t.Fatalf("a bare-domain password box that SSO clears must not be reported as a login: %v", passed)
	}
	// 缺省 settle 下裸域密码框页永远等不到「停住」，只能等到超时按最后看到的状态报告。
	slow := signOnWaitOf(t, `{"signon":{"timeout":300}}`, `[{ host: "seu.edu.cn", inputs: ["password"] }]`, "300")
	if slow["login"] != true || slow["looks"].(float64) < 3 {
		t.Fatalf("the bare-domain login page must be waited out, not decided at once: %v", slow)
	}
	// 长得像本校的域名不受影响。
	lookalike := signOnWaitOf(t, `{}`, `[{ host: "seu.edu.cn.evil.com", inputs: ["password"] }]`, "1000")
	if lookalike["login"] != false || lookalike["looks"] != float64(1) {
		t.Fatalf("a lookalike host is not a campus host: %v", lookalike)
	}
}

// ticket 落在路径段里时落地页也是中转，不能当成已经到位的目标页。
func TestSignOnTicketInPath(t *testing.T) {
	for name, path := range map[string]string{
		"path segment": `/sso/ticket=ST-test`,
		"path step":    `/sso/ticket/ST-test`,
		"semicolon":    `/h5/pages/login/LoginSso;ticket=ST-test`,
	} {
		reply := signOnWaitOf(t, `{}`,
			`[auth, { host: "todo.seu.edu.cn", path: "`+path+`" }, target]`, "1000")
		if reply["login"] != false || reply["looks"] != float64(3) {
			t.Fatalf("%s: a ticket landing page must be waited out: %v", name, reply)
		}
	}
	// 一直停在带 ticket 的落地页上：地址停住后如实报告不是登录页。
	stuck := signOnWaitOf(t, `{"signon":{"timeout":2000,"settle":0}}`,
		`[{ host: "todo.seu.edu.cn", path: "/sso/ticket=ST-test" }]`, "2000")
	if stuck["login"] != false || stuck["looks"] != float64(2) {
		t.Fatalf("a ticket landing page that never clears is not a login page: %v", stuck)
	}
	// 名字里带 ticket 的普通页面不是中转，第一眼就该下结论。
	ordinary := signOnWaitOf(t, `{}`, `[{ host: "todo.seu.edu.cn", path: "/support/tickets/1" }]`, "1000")
	if ordinary["login"] != false || ordinary["looks"] != float64(1) {
		t.Fatalf("an ordinary page must be decided at once: %v", ordinary)
	}
}

// 认证域上只有非密码输入框、本校页面上有密码框，都可能是中转：
// 必须等地址停住（settle）再下结论，中转走完就不能报登录。
func TestSignOnUndecidedPagesWaitForSettle(t *testing.T) {
	undecided := map[string]string{
		"auth text only":       `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text"] }`,
		"auth captcha":         `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text", "text"] }`,
		"auth search box":      `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["search"] }`,
		"ids text only":        `{ host: "ids.seu.edu.cn", path: "/authserver/login", inputs: ["text"] }`,
		"campus password":      `{ host: "ehall.seu.edu.cn", inputs: ["password"] }`,
		"bare domain password": `{ host: "seu.edu.cn", inputs: ["password"] }`,
	}
	for name, step := range undecided {
		t.Run(name, func(t *testing.T) {
			// 缺省 settle：等不到「停住」，只能等到超时，但绝不能第一眼就下结论。
			waited := signOnWaitOf(t, `{"signon":{"timeout":300}}`, "["+step+"]", "300")
			if waited["login"] != true || waited["looks"].(float64) < 3 {
				t.Fatalf("must not be decided on the first look: %v", waited)
			}
			// settle 调小：地址一停住就按登录页收尾。
			settled := signOnWaitOf(t, `{"signon":{"timeout":2000,"settle":0}}`, "["+step+"]", "2000")
			if settled["login"] != true || settled["looks"] != float64(2) {
				t.Fatalf("want a login page once the address settles: %v", settled)
			}
			// 中转真的走完了：不能因为第一眼看到输入框就报登录。
			passed := signOnWaitOf(t, `{}`, "["+step+", landing, target]", "1000")
			if passed["login"] != false || passed["looks"] != float64(3) {
				t.Fatalf("a passthrough must not be reported as a login page: %v", passed)
			}
		})
	}
}

// 认证域上出现密码框仍然是当场就定的登录页：SSO 不会自己清掉它。
func TestSignOnPasswordBoxOnAuthHostIsImmediate(t *testing.T) {
	for name, step := range map[string]string{
		"auth":   `{ host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text", "password"] }`,
		"newids": `{ host: "newids.seu.edu.cn", path: "/cas/login", inputs: ["text", "password"] }`,
		"ids":    `{ host: "ids.seu.edu.cn", path: "/authserver/login", inputs: ["text", "password"] }`,
	} {
		reply := signOnWaitOf(t, `{}`, "["+step+"]", "1000")
		if reply["login"] != true || reply["looks"] != float64(1) {
			t.Fatalf("%s: a password box on a sign-on host is a login page at once: %v", name, reply)
		}
	}
}
