package cli

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// Synthetic pages only: each step is what one look at the page finds.
const signOnFixture = `
const input = { space: null, resume: false };
let location = null;
let document = null;
const auth = { host: "auth.seu.edu.cn", path: "/dist/" };
const form = { host: "auth.seu.edu.cn", path: "/dist/", inputs: ["text", "password"] };
// 隐藏域：认证页上很常见（CSRF 之类），不能算作需要用户输入的登录表单。
const hiddenField = { host: "auth.seu.edu.cn", path: "/dist/", inputs: [{ type: "hidden" }] };
// 存在但没有渲染出来的输入框，同样不算登录表单。
const unrendered = { host: "auth.seu.edu.cn", path: "/dist/", inputs: [{ type: "text", hidden: true }] };
// 文档还没加载完的认证页：还在准备跳转，不能当作停住。
const loading = { host: "auth.seu.edu.cn", path: "/dist/", readyState: "loading" };
const landing = { host: "todo.seu.edu.cn", path: "/h5/pages/login/LoginSso", search: "?ticket=ST-test" };
const target = { host: "todo.seu.edu.cn", path: "/h5/pages/my/TodoList" };
const unreadable = null;
function pageOf(steps) {
  const page = {
    looks: 0,
    visited: [],
    async goto(url) { this.visited.push(url); },
    async evaluate(fn, arg) {
      const step = steps[Math.min(this.looks, steps.length - 1)];
      this.looks++;
      if (!step) throw new Error("document replaced");
      const path = step.path ?? "/";
      const search = step.search ?? "";
      location = {
        hostname: step.host, pathname: path, search, hash: step.hash ?? "",
        get href() { return "https://" + step.host + path + search; },
      };
      const inputs = (step.inputs ?? []).map(item => {
        const spec = typeof item === "string" ? { type: item } : item;
        return { type: spec.type, getClientRects: () => (spec.type === "hidden" || spec.hidden ? [] : [1]) };
      });
      document = {
        readyState: step.readyState ?? "complete",
        querySelectorAll: selector => selector === 'input:not([type="hidden"])'
          ? inputs.filter(input => input.type !== "hidden")
          : [],
      };
      return fn(arg);
    },
  };
  return page;
}
`

func signOnScript(t *testing.T, scenario string) object {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is needed to run the embedded browser script")
	}
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(signOnFixture + campusBrowser + "\n" + scenario)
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

// With a live campus session a sub-site's first visit passes through the
// sign-on host and a ticket landing page by itself. Only a sign-on page that
// stays put, or one that already shows a rendered form, needs the user.
func TestSignOnPassthroughIsNotLogin(t *testing.T) {
	const probe = `
const page = pageOf(STEPS);
const login = await atLogin(page, TIMEOUT);
console.log(JSON.stringify({ login, looks: page.looks }));
`
	for _, test := range []struct {
		name    string
		steps   string
		timeout string
		login   bool
		looks   float64
	}{
		{"ordinary page", `[target]`, "1000", false, 1},
		{"login form", `[form]`, "1000", true, 1},
		{"password box on a campus page", `[{ host: "ehall.seu.edu.cn", inputs: ["password"] }]`, "1000", true, 1},
		{"password box elsewhere", `[{ host: "example.com", inputs: ["password"] }]`, "1000", false, 1},
		{"passes through by itself", `[auth, auth, landing, target]`, "1000", false, 4},
		{"document replaced on the way", `[auth, unreadable, landing, target]`, "1000", false, 4},
		{"form appears after a moment", `[auth, form]`, "1000", true, 2},
		{"unreadable page", `[unreadable]`, "1000", false, 1},
		// 隐藏域和未渲染的输入框都不能被当成登录表单：必须先等跳转。
		{"hidden field while passing through", `[hiddenField, landing, target]`, "1000", false, 3},
		{"unrendered input while passing through", `[unrendered, landing, target]`, "1000", false, 3},
		// 文档还没加载完的认证页还在准备跳转，不能因为地址没变就判成登录页。
		{"still loading while passing through", `[loading, loading, landing, target]`, "1000", false, 4},
		// 跳转慢到超过时限时，按最后看到的状态如实报告。
		{"slow passthrough", `[auth, auth, auth, auth, auth, auth, auth, auth, auth, auth, auth, auth]`, "300", true, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			scenario := strings.ReplaceAll(probe, "STEPS", test.steps)
			scenario = strings.ReplaceAll(scenario, "TIMEOUT", test.timeout)
			reply := signOnScript(t, scenario)
			if reply["login"] != test.login {
				t.Fatalf("want login %v, got %v", test.login, reply)
			}
			if test.looks > 0 && reply["looks"] != test.looks {
				t.Fatalf("want %v looks, got %v", test.looks, reply)
			}
			if test.looks == 0 && reply["looks"].(float64) < 3 {
				t.Fatalf("want the passthrough to be waited out, got %v", reply)
			}
		})
	}
	// A sign-on page that never moves on is a login page even without a form
	// (a QR code, for example); a ticket that never clears is not. Neither may
	// be decided on the first look.
	for name, want := range map[string]bool{`[auth]`: true, `[landing]`: false} {
		reply := signOnScript(t, strings.ReplaceAll(strings.ReplaceAll(probe, "STEPS", name), "TIMEOUT", "400"))
		if reply["login"] != want || reply["looks"].(float64) < 3 {
			t.Fatalf("%s: want login %v after waiting, got %v", name, want, reply)
		}
	}
}

// goto can resolve while the page is still on the sign-on host, so open only
// returns once the passthrough has finished, and says whether it ended on a
// login page.
func TestOpenWaitsForSignOnPassthrough(t *testing.T) {
	reply := signOnScript(t, `
const page = pageOf([auth, landing, target]);
const login = await open(page, "https://todo.seu.edu.cn/h5/pages/my/TodoList");
console.log(JSON.stringify({ login, host: location.hostname, search: location.search, visited: page.visited }));
`)
	visited, _ := reply["visited"].([]any)
	if reply["login"] != false || reply["host"] != "todo.seu.edu.cn" || reply["search"] != "" || len(visited) != 1 {
		t.Fatalf("open returned before the passthrough finished: %v", reply)
	}

	stuck := signOnScript(t, `
const page = pageOf([form]);
const login = await open(page, "https://todo.seu.edu.cn/h5/pages/my/TodoList");
console.log(JSON.stringify({ login }));
`)
	if stuck["login"] != true {
		t.Fatalf("open must report a login page it stopped on: %v", stuck)
	}
}
