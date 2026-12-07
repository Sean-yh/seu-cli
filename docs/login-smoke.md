# 登录链路冒烟清单

发版前在装有 Ego Lite 的 macOS 上跑一遍。每步都给出命令和期望结果；任何一步不符就停下，不要继续往下跑。
全程不提交任何业务表单（报修、请假、缴费都只在页面上由本人确认）。

## 前置

- Ego Lite 已安装并完成首次启动，`ego-browser` 在 `PATH` 或 `~/.local/bin` 下。
- 已按 README 写入钥匙串凭据（仅 `--auto` 步骤需要）：
  `security add-generic-password -U -s seu-sso -a '你的一卡通号' -w`

## 步骤

| # | 命令 | 期望 |
| --- | --- | --- |
| 1 | `seu-cli --version` | 打印当前版本，退出码 0 |
| 2 | `seu-cli doctor` | `ego_browser.state` 为 `discoverable`；出现 `campus_session` 字段；退出码 0 |
| 3 | `seu-cli session`（未登录时） | `state` 为 `login_required` 或 `no_space`，不新建空间 |
| 4 | `seu-cli login` | `state` 为 `login_pending` 并带 `space`；在打开的空间里手动完成登录 |
| 5 | `seu-cli session` | `state` 为 `ok`，带 `where` 落点 |
| 6 | `seu-cli balance` | `state` 为 `ok`，能读到余额 |
| 7 | `seu-cli login --auto`（已登录时） | `state` 为 `ok` 且 `reused` 为真；不应再读钥匙串 |
| 8 | `seu-cli logout` 后跑 `seu-cli balance` | 返回 `login_required` 并带 `space` |
| 9 | `seu-cli login --auto` | `state` 为 `ok`；日志里不出现口令 |
| 10 | `seu-cli balance --space <编号> --resume` | 复用第 9 步的空间，`state` 为 `ok` |
| 11 | `SEU_CLI_SIGNON_SETTLE=1000 seu-cli session` | 正常返回；确认时限覆盖生效且不影响结论 |
| 12 | `seu-cli logout --space <编号>` | `state` 为 `ok` 且带 `finished` |
| 13 | `go test ./...` | 全绿 |

## 需要人工确认的场景

- **验证码**：门户偶尔要求验证码。出现 `captcha_required` 时，自动登录必须已经停下、不读钥匙串、不填表、不提交，并把空间交回给你。
- **密码错误**：把钥匙串凭据改错再跑 `--auto`，应得到 `bad_credentials`，且**只提交一次**、不重试。
- **归用户所有的空间**：`seu-cli logout` 不带 `--force` 时应报 `space_user_owned`，不误收。

## 不做的事

- 不在自动化测试里读真实钥匙串、不开真实浏览器空间（测试用假 `security` 与假 `ego-browser`）。
- 不为了让某一步通过而放宽判定时限的缺省值（15000 / 3000 / 100）。
