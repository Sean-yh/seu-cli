package cli

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

//go:embed browser/campus.js
var campusBrowser string

//go:embed browser/balances.js
var readBalances string

//go:embed browser/spending.js
var readSpending string

//go:embed browser/repair.js
var openRepair string

const finishBrowser = `
const task = await taskSpace(input.space);
await task.finish({keep: []});
console.log('SEU_CLI_RESULT {"state":"finished"}');
`

type browserReply map[string]json.RawMessage

func (reply browserReply) state() string {
	var state string
	_ = json.Unmarshal(reply["state"], &state)
	return state
}

func (reply browserReply) result(success ...string) result {
	if slices.Contains(success, reply.state()) {
		return result{body: reply}
	}
	return result{body: reply, code: 1}
}

type sessionFlags struct {
	space  int
	resume bool
}

func (s *sessionFlags) bind(cmd *cobra.Command, label string) {
	cmd.Flags().Var(decimalInt{&s.space}, "space", "已有"+label+"任务空间的编号")
	cmd.Flags().BoolVar(&s.resume, "resume", false, "在用户完成登录后继续此空间")
	preRun := cmd.PreRunE
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		hasSpace := cmd.Flags().Changed("space")
		if s.resume && !hasSpace {
			return errors.New("--resume 需要通过 --space 指定已有任务空间编号。")
		}
		if hasSpace && s.space <= 0 {
			return errors.New("--space 必须是正整数。")
		}
		if preRun != nil {
			return preRun(cmd, args)
		}
		return nil
	}
}

func (s sessionFlags) input(cmd *cobra.Command) object {
	var space any
	if cmd.Flags().Changed("space") {
		space = s.space
	}
	return object{"space": space, "resume": s.resume}
}

func browserExecutable() (string, error) {
	if path, err := exec.LookPath("ego-browser"); err == nil {
		return path, nil
	}
	if home, err := currentHomeDir(); err == nil {
		path := filepath.Join(home, ".local", "bin", "ego-browser")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return path, nil
		}
	}
	return "", errors.New("没有找到 ego-browser。")
}

func currentHomeDir() (string, error) {
	if account, err := user.Current(); err == nil && account.HomeDir != "" {
		return account.HomeDir, nil
	}
	return os.UserHomeDir()
}

func callBrowser(ctx context.Context, script string, input object, timeout time.Duration) (browserReply, error) {
	path, err := browserExecutable()
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "nodejs")
	cmd.WaitDelay = 2 * time.Second
	cmd.Stdin = io.MultiReader(strings.NewReader("const input = "), bytes.NewReader(encoded), strings.NewReader(";\n"+script))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	for _, output := range [][]byte{stderr.Bytes(), stdout.Bytes()} {
		if reply := lastBrowserResult(output); reply != nil {
			return reply, nil
		}
	}
	var exit *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exit) {
		return nil, runErr
	}
	code := 0
	if exit != nil {
		code = exit.ExitCode()
	}
	return browserReply{
		"state":       json.RawMessage(`"browser_error"`),
		"driver_exit": json.RawMessage(strconv.Itoa(code)),
	}, nil
}

func lastBrowserResult(output []byte) browserReply {
	lines := bytes.Split(output, []byte{'\n'})
	for i := len(lines) - 1; i >= 0; i-- {
		if line, ok := bytes.CutPrefix(lines[i], []byte("SEU_CLI_RESULT ")); ok {
			var reply browserReply
			if json.Unmarshal(line, &reply) == nil && reply.state() != "" {
				return reply
			}
		}
	}
	return nil
}

func finishLookup(ctx context.Context, reply browserReply) {
	if raw := reply["space"]; len(raw) > 0 && string(raw) != "null" {
		cleanup, err := callBrowser(ctx, finishBrowser, object{"space": raw}, 10*time.Second)
		if err == nil && cleanup.state() == "finished" {
			delete(reply, "space")
		}
	}
}

func addBalance(root *cobra.Command, commands *registry) {
	accounts := []string{"all", "network", "card"}
	cmd := &cobra.Command{
		Use:   "balance [all|network|card]",
		Short: "查询网费和校园卡余额",
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.MaximumNArgs(1)(cmd, args); err != nil {
				return err
			}
			if len(args) == 1 && !slices.Contains(accounts, args[0]) {
				return errors.New("账户选项必须为 all、network 或 card。")
			}
			return nil
		},
	}
	var session sessionFlags
	session.bind(cmd, "余额查询")
	account := positional("account", "账户类型", "?", "all")
	account["choices"] = accounts
	commands.add(root, cmd, "browser_session", "read", func(cmd *cobra.Command, args []string) (result, error) {
		input := session.input(cmd)
		input["account"] = "all"
		if len(args) == 1 {
			input["account"] = args[0]
		}
		reply, err := callBrowser(cmd.Context(), campusBrowser+readBalances, input, 65*time.Second)
		if err != nil {
			return result{}, err
		}
		var newSpace bool
		_ = json.Unmarshal(reply["new_space"], &newSpace)
		delete(reply, "new_space")
		if newSpace && reply.state() == "ok" {
			finishLookup(cmd.Context(), reply)
		}
		return reply.result("ok"), nil
	}, account)
}
