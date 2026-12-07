package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 超时必须给出 JSON，而不是一行纯文本错误：调用方和 Agent 都要能按 state 判断。
// 只有本次新建的任务空间才会被收掉，用户自己的空间保持原样。
func TestBrowserTimeoutReportsJSON(t *testing.T) {
	bin := t.TempDir()
	marker := filepath.Join(bin, "finished")
	driver := `#!/bin/sh
payload=$(cat)
case "$payload" in
  *task.finish*)
    printf '%s\n' 'SEU_CLI_RESULT {"state":"finished"}'
    : > "$SEU_CLI_TEST_FINISHED"
    ;;
  *)
    if [ -n "$SEU_CLI_TEST_PROGRESS" ]; then
      printf '%s\n' "SEU_CLI_PROGRESS $SEU_CLI_TEST_PROGRESS"
    fi
    exec sleep 5
    ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "ego-browser"), []byte(driver), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SEU_CLI_TEST_FINISHED", marker)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	for _, test := range []struct {
		name       string
		progress   string
		wantSpace  bool
		wantFinish bool
	}{
		{"no progress line", "", false, false},
		{"a new space is cleaned up", `{"space":11,"new_space":true}`, false, true},
		{"an existing space is kept", `{"space":11,"new_space":false}`, true, false},
		{"a space without an id", `{"space":null,"new_space":true}`, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			_ = os.Remove(marker)
			t.Setenv("SEU_CLI_TEST_PROGRESS", test.progress)
			reply, err := callBrowser(context.Background(), "console.log('never')", object{"space": nil}, 300*time.Millisecond)
			if err != nil {
				t.Fatalf("timeout must not surface as an error: %v", err)
			}
			if reply.state() != "browser_timeout" {
				t.Fatalf("want browser_timeout, got %v", reply)
			}
			if _, present := reply["timeout_ms"]; !present {
				t.Fatalf("timeout must report how long it waited: %v", reply)
			}
			if _, hasSpace := reply["space"]; hasSpace != test.wantSpace {
				t.Fatalf("space presence = %v, want %v: %v", hasSpace, test.wantSpace, reply)
			}
			if _, finished := os.Stat(marker); (finished == nil) != test.wantFinish {
				t.Fatalf("cleanup ran = %v, want %v", finished == nil, test.wantFinish)
			}
		})
	}
}
