package cli

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// 全部为合成数据，不来自任何真实客户端。
// --live 读不到工作台时必须自解释：scope、依赖、替代命令与是否可重试都要给出来，
// 否则调用方分不清「一个服务都没有」和「客户端没开」。
func TestServicesLiveUnavailable(t *testing.T) {
	for _, test := range []struct {
		name      string
		catalog   workbenchCatalog
		err       error
		reason    string
		retryable bool
	}{
		{
			name:      "helper missing",
			err:       &workbenchUnavailable{reason: "helper_not_found", message: "没有找到 seu-campus 辅助程序。"},
			reason:    "helper_not_found",
			retryable: false,
		},
		{
			name:      "client not running or no permission",
			catalog:   workbenchCatalog{Error: "数智东南客户端未运行。"},
			reason:    "workbench_unavailable",
			retryable: true,
		},
		{
			name:      "timeout",
			err:       &workbenchUnavailable{reason: "helper_timeout", message: "读取数智东南工作台超时（10 秒）。", retryable: true},
			reason:    "helper_timeout",
			retryable: true,
		},
		{
			name:      "untyped error",
			err:       errors.New("boom"),
			reason:    "helper_failed",
			retryable: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			reply := servicesWith(context.Background(), "", true,
				func(context.Context) (workbenchCatalog, error) { return test.catalog, test.err })
			body := object(reply.body.(object))
			if reply.code != 1 || body["state"] != "catalog_unavailable" {
				t.Fatal(body)
			}
			if body["scope"] != workbenchScopeVisible || body["reason"] != test.reason {
				t.Fatal(body)
			}
			if body["fallback"] != "seu-cli services" || body["retryable"] != test.retryable {
				t.Fatal(body)
			}
			requires, ok := body["requires"].([]string)
			if !ok || len(requires) != 2 || requires[0] != "数智东南客户端" || requires[1] != "macOS 辅助功能权限" {
				t.Fatal(body)
			}
			if message, ok := body["message"].(string); !ok || message == "" {
				t.Fatal(body)
			}
			// 失败结果里不能出现服务列表：不能把「读不到」当成「没有服务」。
			if _, present := body["services"]; present {
				t.Fatal(body)
			}
		})
	}
}

// 静态目录与实时工作台是两种语义，成功结果里也要说清楚。
func TestServicesScopes(t *testing.T) {
	static := servicesWith(context.Background(), "", false,
		func(context.Context) (workbenchCatalog, error) {
			t.Fatal("static catalog must not read the workbench")
			return workbenchCatalog{}, nil
		})
	body := object(static.body.(object))
	if static.code != 0 || body["state"] != "ok" || body["scope"] != workbenchScopeRegistered {
		t.Fatal(body)
	}
	note, ok := body["note"].(string)
	if !ok || note == "" {
		t.Fatal(body)
	}
	if _, present := body["version"]; present {
		t.Fatal(body)
	}

	live := servicesWith(context.Background(), "", true,
		func(context.Context) (workbenchCatalog, error) {
			return workbenchCatalog{
				App: appName, Version: "1.0", Build: "b1", Categories: []string{"全部应用"},
				Apps: []workbenchApp{{Name: "校园卡"}},
			}, nil
		})
	liveBody := object(live.body.(object))
	if live.code != 0 || liveBody["state"] != "ok" || liveBody["scope"] != workbenchScopeVisible ||
		liveBody["version"] != "1.0" || liveBody["build"] != "b1" {
		t.Fatal(liveBody)
	}
	if _, present := liveBody["note"]; present {
		t.Fatal(liveBody)
	}
	entries := liveBody["services"].([]object)
	if len(entries) != 1 || entries[0]["state"] != "cli_available" {
		t.Fatal(liveBody)
	}
}

func TestServicesLiveMatchesExistingCommands(t *testing.T) {
	want := map[string]string{
		"教室查借":   "seu-cli classrooms",
		"场馆预约":   "seu-cli sports",
		"成绩查询":   "seu-cli grades",
		"第二课堂":   "seu-cli activities",
		"学位进度查询": "seu-cli academic degree-progress",
		"校盲评阅书":  "seu-cli academic blind-review",
		"研究生证明":  "seu-cli academic certificate-types",
		"素养讲座":   "seu-cli academic lectures",
	}
	reply := servicesWith(context.Background(), "", true, func(context.Context) (workbenchCatalog, error) {
		return workbenchCatalog{App: appName, Apps: []workbenchApp{
			{Name: "教室查借"}, {Name: "场馆预约"}, {Name: "成绩查询"}, {Name: "第二课堂"},
			{Name: "学位进度查询"}, {Name: "校盲评阅书"}, {Name: "研究生证明"}, {Name: "素养讲座"}, {Name: "其他应用"},
		}}, nil
	})
	body := reply.body.(object)
	if reply.code != 0 || body["count"] != len(want)+1 || body["cli_available"] != len(want) {
		t.Fatal(body)
	}
	for _, entry := range body["services"].([]object) {
		command, mapped := want[entry["name"].(string)]
		if !mapped {
			if entry["state"] != "catalogued" || entry["commands"] != nil {
				t.Fatal(entry)
			}
			continue
		}
		commands, ok := entry["commands"].([]string)
		note, hasNote := entry["note"].(string)
		if entry["state"] != "cli_available" || !ok || len(commands) != 1 || commands[0] != command || !hasNote || note == "" {
			t.Fatal(entry)
		}
	}
}

func TestServicesNetworkCommandsCoverGateway(t *testing.T) {
	reply := servicesWith(context.Background(), "网络服务", false,
		func(context.Context) (workbenchCatalog, error) {
			t.Fatal("static catalog must not read the workbench")
			return workbenchCatalog{}, nil
		})
	body := object(reply.body.(object))
	service, ok := body["service"].(object)
	if reply.code != 0 || !ok || service["state"] != "cli_available" {
		t.Fatal(body)
	}
	commands, ok := service["commands"].([]string)
	if !ok {
		t.Fatal(service)
	}
	for _, command := range []string{
		"seu-cli network summary",
		"seu-cli network login",
		"seu-cli network logout",
		"seu-cli network status",
		"seu-cli network doctor",
		"seu-cli network service start",
		"seu-cli network service stop",
		"seu-cli network service status",
		"seu-cli network config auto-login",
	} {
		if !slices.Contains(commands, command) {
			t.Fatalf("missing %q in %v", command, commands)
		}
	}
}

// 按名称查不到时也要带上 scope，调用方才知道查的是哪一份目录。
func TestServicesServiceNotFoundKeepsScope(t *testing.T) {
	reply := servicesWith(context.Background(), "没有这个服务", false,
		func(context.Context) (workbenchCatalog, error) { return workbenchCatalog{}, nil })
	body := object(reply.body.(object))
	if reply.code != 1 || body["state"] != "service_not_found" || body["scope"] != workbenchScopeRegistered {
		t.Fatal(body)
	}
}
