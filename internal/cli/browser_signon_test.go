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
const auth = { host: "auth.seu.edu.cn" };
const form = { host: "auth.seu.edu.cn", inputs: ["text", "password"] };
const landing = { host: "todo.seu.edu.cn", search: "?ticket=ST-test" };
const target = { host: "todo.seu.edu.cn" };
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
      location = { hostname: step.host, search: step.search ?? "" };
      const inputs = step.inputs ?? [];
      document = {
        querySelector: selector => {
          if (selector === "input") return inputs.length ? {} : null;
          if (selector === 'input[type="password"]') return inputs.includes("password") ? {} : null;
          return null;
        },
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
// stays put, or one that already shows its form, needs the user.
func TestSignOnPassthroughIsNotLogin(t *testing.T) {
	const probe = `
const page = pageOf(STEPS);
const login = await atLogin(page, 400);
console.log(JSON.stringify({ login, looks: page.looks }));
`
	for _, test := range []struct {
		name  string
		steps string
		login bool
		looks float64
	}{
		{"ordinary page", `[target]`, false, 1},
		{"login form", `[form]`, true, 1},
		{"password box on a campus page", `[{ host: "ehall.seu.edu.cn", inputs: ["password"] }]`, true, 1},
		{"password box elsewhere", `[{ host: "example.com", inputs: ["password"] }]`, false, 1},
		{"passes through by itself", `[auth, auth, landing, target]`, false, 4},
		{"document replaced on the way", `[auth, unreadable, landing, target]`, false, 4},
		{"form appears after a moment", `[auth, form]`, true, 2},
		{"unreadable page", `[unreadable]`, false, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply := signOnScript(t, strings.ReplaceAll(probe, "STEPS", test.steps))
			if reply["login"] != test.login || reply["looks"] != test.looks {
				t.Fatalf("want login %v after %v looks, got %v", test.login, test.looks, reply)
			}
		})
	}
	// A sign-on page that never moves on is a login page even without a form
	// (a QR code, for example); a ticket that never clears is not.
	for name, want := range map[string]bool{`[auth]`: true, `[landing]`: false} {
		reply := signOnScript(t, strings.ReplaceAll(probe, "STEPS", name))
		if reply["login"] != want || reply["looks"].(float64) < 3 {
			t.Fatalf("%s: want login %v after waiting, got %v", name, want, reply)
		}
	}
}

// goto can resolve while the page is still on the sign-on host, so open only
// returns once the passthrough has finished.
func TestOpenWaitsForSignOnPassthrough(t *testing.T) {
	reply := signOnScript(t, `
const page = pageOf([auth, landing, target]);
await open(page, "https://todo.seu.edu.cn/h5/pages/my/TodoList");
console.log(JSON.stringify({ host: location.hostname, search: location.search, visited: page.visited }));
`)
	visited, _ := reply["visited"].([]any)
	if reply["host"] != "todo.seu.edu.cn" || reply["search"] != "" || len(visited) != 1 {
		t.Fatalf("open returned before the passthrough finished: %v", reply)
	}
}
