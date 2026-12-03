package cli

import (
	"errors"
	"os"
	"path/filepath"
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
