package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

const appName = "数智东南"

type integration struct {
	name     string
	portal   string
	commands []string
}

var integrations = []integration{
	{"校园卡", "https://i.seu.edu.cn/", []string{"seu-cli balance card", "seu-cli spending"}},
	{"网络服务", "https://selfservice.seu.edu.cn/Self/", []string{"seu-cli balance network", "seu-cli network summary", "seu-cli network bills", "seu-cli network topups"}},
	{"报修咨询服务", repairPortal, []string{"seu-cli repair schema", "seu-cli repair draft", "seu-cli repair open", "seu-cli repair prepare", "seu-cli repair history", "seu-cli repair detail"}},
	{"信息门户应用中心", portalHomeURL, []string{"seu-cli portal apps"}},
	{"待办中心", "https://todo.seu.edu.cn/h5/pages/my/TodoList", []string{"seu-cli portal tasks", "seu-cli portal application"}},
	{"课表", portalHomeURL, []string{"seu-cli academic timetable"}},
	{"考试信息", portalHomeURL, []string{"seu-cli academic exams"}},
	{"图书借阅", "https://libopac.seu.edu.cn/opac/search_adv.php", []string{"seu-cli library loans"}},
	{"研修间预约", "https://libic.seu.edu.cn/", []string{"seu-cli library rooms"}},
	{"东大校历", "https://jwc.seu.edu.cn/xl/list.htm", []string{"seu-cli campus calendar"}},
	{"校园接驳车", "https://yingxin.seu.edu.cn/27756/list.htm", []string{"seu-cli campus shuttle"}},
}

type workbenchApp struct {
	Name     string `json:"name"`
	Subtitle string `json:"subtitle"`
}

type workbenchCatalog struct {
	App        string         `json:"app"`
	Apps       []workbenchApp `json:"apps"`
	Version    string         `json:"version"`
	Build      string         `json:"build"`
	Categories []string       `json:"categories"`
	Error      string         `json:"error"`
}

func campusExecutable() (string, error) {
	if executable, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(executable); err == nil {
			executable = resolved
		}
		// Prefer the helper installed with this CLI.
		path := filepath.Join(filepath.Dir(executable), "seu-campus")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return path, nil
		}
	}
	if path, err := exec.LookPath("seu-campus"); err == nil {
		return path, nil
	}
	return "", errWorkbenchHelperMissing
}

// 工作台目录读不到的三种情形，调用方据此判断重试有没有用。
var (
	errWorkbenchHelperMissing = errors.New("没有找到 seu-campus 辅助程序。")
	errWorkbenchTimeout       = errors.New("读取数智东南工作台目录超时。")
	errWorkbenchUnreadable    = errors.New("无法读取数智东南工作台目录。")
)

// 测试里会压短。
var workbenchTimeout = 10 * time.Second

const (
	workbenchRequires   = "macOS 上已打开并登录的数智东南客户端，以及运行 seu-cli 的终端拥有「辅助功能」权限"
	workbenchFallback   = "seu-cli services"
	registeredScopeNote = "这是已接入 seu-cli 的服务登记，不代表数智东南工作台当前可见的应用；后者用 seu-cli services --live 读取。"
)

// 实时目录读不到时的回执：说明这是哪一种目录、它依赖什么、读不到时该退到哪条命令，
// 免得调用方把「工作台读不到」当成「一个服务都没有」。
func workbenchUnavailable(catalog workbenchCatalog, err error) object {
	reason, message, retryable := "client_error", catalog.Error, true
	switch {
	case catalog.Error != "":
	case errors.Is(err, errWorkbenchHelperMissing):
		reason, message, retryable = "helper_missing", err.Error()+"重新安装 seu-cli 后再试。", false
	case errors.Is(err, errWorkbenchTimeout):
		reason, message = "timeout", err.Error()+"确认数智东南客户端已打开且没有卡住后重试。"
	case errors.Is(err, errWorkbenchUnreadable):
		reason, message = "unreadable", err.Error()
	default:
		reason, message = "helper_failed", "seu-campus 辅助程序没有正常返回。"
	}
	return object{
		"state": "catalog_unavailable", "scope": "visible_workbench", "reason": reason,
		"message": message, "retryable": retryable,
		"requires": workbenchRequires,
		"fallback": object{"command": workbenchFallback, "scope": "registered_services", "note": registeredScopeNote},
	}
}

func readWorkbench(ctx context.Context) (workbenchCatalog, error) {
	var report workbenchCatalog
	bin, err := campusExecutable()
	if err != nil {
		return report, err
	}
	ctx, cancel := context.WithTimeout(ctx, workbenchTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "catalog")
	cmd.WaitDelay = 2 * time.Second
	output, runErr := cmd.Output()
	if ctx.Err() != nil {
		return report, errWorkbenchTimeout
	}
	if err := json.Unmarshal(output, &report); err != nil {
		return report, errWorkbenchUnreadable
	}
	return report, runErr
}

func addServices(root *cobra.Command, commands *registry) {
	cmd := &cobra.Command{
		Use: "services [name]", Short: "查看已接入的服务，或用 --live 读取工作台目录",
		Aliases: []string{"list"},
		Args:    cobra.MaximumNArgs(1),
	}
	var live bool
	cmd.Flags().BoolVar(&live, "live", false, "读取数智东南当前的工作台应用列表")
	commands.add(root, cmd, "desktop_session_for_live", "read", func(cmd *cobra.Command, args []string) (result, error) {
		name := ""
		if len(args) == 1 {
			name = args[0]
		}
		return services(cmd.Context(), name, live), nil
	}, positional("name", "按应用名称查看详情", "?", nil))
}

func services(ctx context.Context, name string, live bool) result {
	var catalog workbenchCatalog
	scope := "registered_services"
	if live {
		var err error
		catalog, err = readWorkbench(ctx)
		if err != nil || catalog.Error != "" {
			return result{body: workbenchUnavailable(catalog, err), code: 1}
		}
		scope = "visible_workbench"
	} else {
		catalog.App = appName
		for _, service := range integrations {
			catalog.Apps = append(catalog.Apps, workbenchApp{Name: service.name})
		}
	}
	entries := make([]object, 0, len(catalog.Apps))
	available := 0
	var selected object
	for _, app := range catalog.Apps {
		entry := object{"name": app.Name, "state": "catalogued"}
		if app.Subtitle != "" {
			entry["subtitle"] = app.Subtitle
		}
		for _, service := range integrations {
			if app.Name == service.name {
				entry["state"] = "cli_available"
				entry["portal"] = service.portal
				entry["commands"] = service.commands
				available++
				break
			}
		}
		if selected == nil && name != "" && (name == app.Name || name == app.Subtitle) {
			selected = entry
		}
		entries = append(entries, entry)
	}
	if name != "" && selected == nil {
		return result{body: object{"state": "service_not_found", "name": name, "scope": scope}, code: 1}
	}
	report := object{
		"state": "ok", "app": catalog.App, "scope": scope,
		"count": len(entries), "cli_available": available,
	}
	if live {
		report["version"], report["build"], report["categories"] = catalog.Version, catalog.Build, catalog.Categories
	} else {
		report["note"] = registeredScopeNote
	}
	if name == "" {
		report["services"] = entries
	} else {
		report["service"] = selected
	}
	return result{body: report}
}
