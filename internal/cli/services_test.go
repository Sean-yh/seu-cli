package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 把 PATH 换成只含一个假 seu-campus 的目录；script 为空表示根本没有这个辅助程序。
func stubCampusHelper(t *testing.T, script string) {
	t.Helper()
	bin := t.TempDir()
	if script != "" {
		if err := os.WriteFile(filepath.Join(bin, "seu-campus"), []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
}

// 实时目录读不到时，回执要说清这是哪种目录、依赖什么、退到哪条命令，并区分三种原因。
func TestServicesLiveUnavailableExplainsItself(t *testing.T) {
	previous := workbenchTimeout
	t.Cleanup(func() { workbenchTimeout = previous })
	for _, test := range []struct {
		name, script, reason string
		retryable            bool
	}{
		{"helper missing", "", "helper_missing", false},
		{"client closed", `printf '%s' '{"error":"数智东南客户端没有打开。"}'; exit 1`, "client_error", true},
		{"timeout", "exec /bin/sleep 5", "timeout", true},
		{"garbage", "printf 'not json'", "unreadable", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			stubCampusHelper(t, test.script)
			// 只有超时那一例把时限压短；其余用线上时限，机器忙时启动慢一点也不会被误判成超时。
			workbenchTimeout = previous
			if test.reason == "timeout" {
				workbenchTimeout = 300 * time.Millisecond
			}
			outcome := services(context.Background(), "", true)
			body := outcome.body.(object)
			if outcome.code != 1 || body["state"] != "catalog_unavailable" || body["scope"] != "visible_workbench" ||
				body["reason"] != test.reason || body["retryable"] != test.retryable {
				t.Fatal(body)
			}
			if message, _ := body["message"].(string); message == "" {
				t.Fatal(body)
			}
			if requires, _ := body["requires"].(string); !strings.Contains(requires, "数智东南") || !strings.Contains(requires, "辅助功能") {
				t.Fatal(body)
			}
			fallback := body["fallback"].(object)
			if fallback["command"] != "seu-cli services" || fallback["scope"] != "registered_services" {
				t.Fatal(fallback)
			}
		})
	}
}

// 静态目录是「已接入 CLI 的服务登记」，成功回执里要写明它不等于工作台当前可见的应用。
func TestServicesStaticCatalogSaysWhatItIs(t *testing.T) {
	stubCampusHelper(t, "")
	body := services(context.Background(), "", false).body.(object)
	note, _ := body["note"].(string)
	if body["state"] != "ok" || body["scope"] != "registered_services" || !strings.Contains(note, "--live") {
		t.Fatal(body)
	}
}
