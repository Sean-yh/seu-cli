package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 密码框判定只能住在 campus.js（以及专管登录的 login.js）里：
// 业务脚本一旦自己看密码框下结论，登录判定就又散成多份，修复时必然漏改。
var passwordSelector = regexp.MustCompile(`type\s*=\s*["']?password|type\s*===\s*["']?password`)

// 现有业务脚本里唯一允许出现密码框判定的两处：它们只是 waitForFunction 的
// 「别再等了」就绪条件，真正的结论仍然交给 campus.js 的 atLogin。
var passwordSelectorAllowed = map[string]string{
	"balances.js": "waitForFunction 的就绪条件，结论仍由 atLogin 给出",
	"network.js":  "就绪条件，结论仍由 atLogin 给出",
}

// campus.js 里共用的登录判定与空间状态机不允许被业务脚本复制一份。
var sharedJudgements = []string{
	"function atLogin",
	"function signOnView",
	"function signOnTiming",
	"function decideSpace",
	"function findSpace",
	"function lookupTask",
}

// 所有权判定同样只能住在 campus.js：业务脚本一旦自己看 ownership 下结论，
// 空间状态机就又散成多份（repair.js 就曾经留着一份改名过的复制）。
// 判据是「同时提到交回给用户的空间和它对应的结论」——只看其中一个说明它只是
// 转发共享结论（例如自己 emit login_pending），两个都自己算就是复制。
var ownershipMarker = "agentDelegatedToUser"
var ownershipConclusions = []string{"login_pending", "resume_required"}

// 允许同时出现两者的业务脚本（目前没有）：值写明为什么。
var ownershipJudgementAllowed = map[string]string{}

func TestBusinessScriptsDoNotDecideLoginThemselves(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("browser", "*.js"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no embedded browser scripts found")
	}
	for _, path := range paths {
		name := filepath.Base(path)
		if name == "campus.js" || name == "login.js" {
			continue
		}
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(source)
		for number, line := range strings.Split(text, "\n") {
			if !passwordSelector.MatchString(line) {
				continue
			}
			if strings.Contains(line, "login_required") || strings.Contains(line, "login_pending") {
				t.Errorf("%s:%d 不得自己根据密码框下登录结论：%s", name, number+1, strings.TrimSpace(line))
			}
			if _, allowed := passwordSelectorAllowed[name]; !allowed {
				t.Errorf("%s:%d 新增了密码框判定；登录判定只能留在 campus.js / login.js：%s",
					name, number+1, strings.TrimSpace(line))
			}
		}
		for _, judgement := range sharedJudgements {
			if strings.Contains(text, judgement) {
				t.Errorf("%s 复制了一份 %s；登录判定与空间状态机只能有一份", name, judgement)
			}
		}
		if !strings.Contains(text, ownershipMarker) {
			continue
		}
		for _, conclusion := range ownershipConclusions {
			if !strings.Contains(text, conclusion) {
				continue
			}
			if _, allowed := ownershipJudgementAllowed[name]; !allowed {
				t.Errorf("%s 自己看 %s 下 %s 的结论；所有权判定只能留在 campus.js", name, ownershipMarker, conclusion)
			}
		}
	}
}
