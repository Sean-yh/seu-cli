package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func stubSessionBrowser(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	calls := filepath.Join(bin, "browser-input")
	const driver = `#!/bin/sh
IFS= read -r input
printf '%s\n' "$input" >> "$SEU_CLI_TEST_BROWSER_INPUT"
/bin/cat > /dev/null
printf '%s\n' 'SEU_CLI_RESULT {"state":"ok"}'
`
	if err := os.WriteFile(filepath.Join(bin, "ego-browser"), []byte(driver), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SEU_CLI_TEST_BROWSER_INPUT", calls)
	t.Setenv("PATH", bin)
	return calls
}

func TestBrowserSessionUsage(t *testing.T) {
	for _, command := range []struct {
		path  string
		flags []string
	}{
		{path: "balance"},
		{path: "spending"},
		{path: "repair open"},
		{path: "repair prepare", flags: []string{
			"--campus", "测试校区", "--building", "测试楼", "--room", "测试地点",
			"--description", "测试故障", "--category", "测试分类",
		}},
	} {
		args := append(strings.Fields(command.path), command.flags...)
		for _, test := range []struct {
			name        string
			flags       []string
			diagnostics []string
		}{
			{"resume without space", []string{"--resume"}, []string{"--resume", "--space"}},
			{"zero space", []string{"--space", "0"}, []string{"--space", "正整数"}},
			{"negative space", []string{"--space=-1"}, []string{"--space", "正整数"}},
			{"resume with zero space", []string{"--resume", "--space=0"}, []string{"--space", "正整数"}},
		} {
			t.Run(command.path+"/"+test.name, func(t *testing.T) {
				calls := stubSessionBrowser(t)
				code, output, stderr := invoke(append(slices.Clone(args), test.flags...)...)
				if _, err := os.Stat(calls); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("expected no browser call, stat %q returned %v", calls, err)
				}
				if code != 2 || output != "" {
					t.Errorf("expected usage error, got status %d, stdout %q, stderr %q", code, output, stderr)
				}
				for _, diagnostic := range test.diagnostics {
					if !strings.Contains(stderr, diagnostic) {
						t.Errorf("expected stderr to mention %q, got %q", diagnostic, stderr)
					}
				}
			})
		}
	}
}

func TestBrowserSessionInput(t *testing.T) {
	for _, test := range []struct {
		name  string
		flags []string
		input string
	}{
		{"default", nil, `{"account":"all","resume":false,"space":null}`},
		{"resume disabled", []string{"--resume=false"}, `{"account":"all","resume":false,"space":null}`},
		{"space only", []string{"--space", "8"}, `{"account":"all","resume":false,"space":8}`},
		{"resume with space", []string{"--resume", "--space", "8"}, `{"account":"all","resume":true,"space":8}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := stubSessionBrowser(t)
			if reply := readResult(t, 0, append([]string{"balance"}, test.flags...)...); reply["state"] != "ok" {
				t.Fatal(reply)
			}
			got, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			if want := "const input = " + test.input + ";\n"; string(got) != want {
				t.Errorf("browser input = %q, want %q", got, want)
			}
		})
	}
}

func TestBrowserSessionPreservesPreRunE(t *testing.T) {
	wantErr := errors.New("测试日期错误")
	hookCalls := 0
	cmd := &cobra.Command{
		Use:           "query",
		SilenceErrors: true,
		SilenceUsage:  true,
		Run:           func(*cobra.Command, []string) { t.Error("command ran despite a validation error") },
	}
	cmd.PreRunE = func(got *cobra.Command, args []string) error {
		hookCalls++
		if got != cmd || !slices.Equal(args, []string{"invalid-date"}) {
			t.Errorf("unexpected arguments to existing PreRunE: %v %q", got.Name(), args)
		}
		return wantErr
	}
	var session sessionFlags
	session.bind(cmd, "测试查询")

	cmd.SetArgs([]string{"--resume", "invalid-date"})
	if err := cmd.Execute(); err == nil || hookCalls != 0 {
		t.Fatalf("invalid session: error = %v, existing PreRunE called %d times", err, hookCalls)
	}
	cmd.SetArgs([]string{"--resume", "--space", "8", "invalid-date"})
	if err := cmd.Execute(); !errors.Is(err, wantErr) || hookCalls != 1 {
		t.Fatalf("valid session: error = %v, existing PreRunE called %d times", err, hookCalls)
	}
}

// 单点登录时限的覆盖项只在设了环境变量时才进 input；没设时输入 JSON 一个字节都不能变。
func TestBrowserSessionSignOnOverrides(t *testing.T) {
	for _, test := range []struct {
		name   string
		env    map[string]string
		signOn any
		absent bool
	}{
		{"nothing set", nil, nil, true},
		{"one variable", map[string]string{"SEU_CLI_SIGNON_SETTLE": "5000"},
			map[string]any{"settle": float64(5000)}, false},
		{"every variable", map[string]string{
			"SEU_CLI_SIGNON_TIMEOUT": "20000",
			"SEU_CLI_SIGNON_SETTLE":  "5000",
			"SEU_CLI_SIGNON_POLL":    "250",
		}, map[string]any{"timeout": float64(20000), "settle": float64(5000), "poll": float64(250)}, false},
		{"junk is ignored", map[string]string{
			"SEU_CLI_SIGNON_TIMEOUT": "abc",
			"SEU_CLI_SIGNON_SETTLE":  "-5",
			"SEU_CLI_SIGNON_POLL":    "",
		}, nil, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := stubSessionBrowser(t)
			for name, value := range test.env {
				t.Setenv(name, value)
			}
			if reply := readResult(t, 0, "balance"); reply["state"] != "ok" {
				t.Fatal(reply)
			}
			raw, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			line, ok := strings.CutPrefix(strings.TrimSpace(string(raw)), "const input = ")
			if !ok {
				t.Fatalf("unexpected browser input %q", raw)
			}
			var input object
			if err := json.Unmarshal([]byte(strings.TrimSuffix(line, ";")), &input); err != nil {
				t.Fatalf("decode %q: %v", line, err)
			}
			if input["account"] != "all" || input["resume"] != false || input["space"] != nil {
				t.Fatalf("the existing input changed: %v", input)
			}
			signOn, present := input["signon"]
			if test.absent {
				if present {
					t.Fatalf("want no signon field, got %v", signOn)
				}
				return
			}
			if !reflect.DeepEqual(signOn, test.signOn) {
				t.Fatalf("signon = %v, want %v", signOn, test.signOn)
			}
		})
	}
}
