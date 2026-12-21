# 登录与会话

需要认证的命令（余额、消费、充值、课表、成绩、报修、图书馆、财务、教室、体育、第二课堂、评教、门户、校园网账务）复用浏览器里的校园统一认证会话。校园网网关登录走 `network login`，用校园网账号密码，不走 `--space` / `--resume`。

## 四个命令

| 命令 | 作用 | 副作用 |
| --- | --- | --- |
| `seu-cli login` | 打开统一认证登录页，由用户自己完成登录（不填字段、不提交表单） | 打开或复用任务空间 |
| `seu-cli login --auto` | 用 macOS 钥匙串里的凭据自动登录 | 同上 |
| `seu-cli session` | 只读检查当前会话是否可用 | 无（不新建、不接管、不提交） |
| `seu-cli logout` | 收掉登录任务空间；归用户所有的空间要 `--force` | 结束任务空间 |

## `--space` 与 `--resume`

- `--space <编号>`：指定已有任务空间，编号取自结果里的 `space` 字段。
- `--resume`：用户已在那个空间里完成登录，让命令接管它。`--resume` 必须配 `--space`。

## 任务空间状态机

| 匹配到的空间 | 本次请求 | 动作 | 结果 |
| --- | --- | --- | --- |
| 没有 | 未指定编号或按名字找不到 | 新建 | 继续执行 |
| 编号命中但名字不是本命令的 | — | 报错 | `space_missing`（报修是 `wrong_space`） |
| 归 agent 所有 | — | 复用 | 继续执行 |
| 已交回给用户 | 无 `--resume` | 停手 | `login_pending` |
| 已交回给用户 | `--resume` | 接管 | 继续执行 |
| 归用户所有 | 无 `--resume` | 停手 | `resume_required` |
| 归用户所有 | `--resume` | 认领 | 继续执行 |

## 标准续跑流程

1. 跑业务命令，拿到 `login_required`（或 `login_pending` / `resume_required`）与 `space`。
2. 让用户在已打开的 Ego Lite 空间里完成校园登录。**不要替用户填账号、密码、验证码。**
3. 保留原命令与全部参数，加 `--space <space> --resume` 重跑。

## 自动登录与风控

- 凭据来自 macOS 钥匙串，条目名默认 `seu-sso`，可用 `--service` 或环境变量 `SEU_KEYCHAIN_SERVICE` 改。
- 准备凭据必须由用户在本机终端执行（`-w` 放最后，提示输入时不回显，口令不经过对话）：

  ```bash
  security add-generic-password -U -s seu-sso -a '你的一卡通号' -w
  ```

- 只提交一次；返回「用户名或密码错误」时不重试（`bad_credentials`）。
- 页面出现验证码就先停下（`captcha_required`），不读钥匙串、不填表，把空间交回给用户。
- 已有可用会话时完全不碰钥匙串。
- 口令只在页面里填写，不进标准输出、命令行参数或日志。

## 登录判定

判定集中在浏览器脚本里，业务命令不再自己判断：

- 认证域（`auth.seu.edu.cn`、`newids.seu.edu.cn`、`ids.seu.edu.cn`）上出现可见密码框，立刻判「需要登录」。
- 认证域上只有非密码输入框（验证码、搜索框），或本校页面上出现密码框（页内二次认证弹窗），先按「可能还在中转」等地址停住再下结论。
- 隐藏域、未渲染的输入框不算输入框；同源 iframe 里的表单会被读到；裸域 `seu.edu.cn` 算本校；ticket 出现在查询串、hash 或路径段都算中转。

三个时限可用环境变量覆盖（毫秒，缺省 15000 / 3000 / 100）：`SEU_CLI_SIGNON_TIMEOUT`（单点登录跳转最长等待）、`SEU_CLI_SIGNON_SETTLE`（地址停住多久才算停住）、`SEU_CLI_SIGNON_POLL`（轮询间隔）。脏值会被忽略并回落缺省值。

## `doctor` 里的 `campus_session`

只读，不影响退出码：

| 值 | 含义 |
| --- | --- |
| `ok` | 会话可用 |
| `login_required` | 需要登录 |
| `no_space` | 没有可复用的空间 |
| `login_pending` | 空间已交回给用户 |
| `space_user_owned` | 空间归用户所有 |
| `skipped` | 浏览器不在，没查（`reason` 给出原因） |

## 校园网凭据

- `network login` 的 `authentication` 是 `campus_network_credentials`。没有已保存凭据时，命令要求交互终端，在 stderr 提示输入账号和密码，并询问是否保存凭据。
- **Agent 不要代跑**：没有已保存凭据时，不要让用户在聊天里提供口令，也不要在 Agent 沙箱里执行 `network login`。先 `network status` / `network doctor` 看 `gateway` / `internet`，再让用户在本机终端跑完整登录流程。
- 不要把校园网账号或密码发到对话里，也不要代填。
- 用户可选择在登录成功后保存凭据，供 `network service` 后台重连。Linux/macOS 使用属主校验且权限为 `0600` 的本地文件，Windows 使用当前用户 DPAPI。
- 网关已经在线时，登录可能直接成功但不会用本次输入更新凭据（`credentials_saved: false`）；stderr 会提示先注销再重新登录以更新。
- 更新凭据：先 `network service stop` 和 `network logout`，再 `network login --prompt-credentials`。
- `network summary` / `bills` / `topups` 仍走浏览器统一认证，与网关登录是两套会话。

## 依赖

- 网页业务需要 Ego Lite 的 `ego-browser`。`doctor` 的 `ego_browser.state` 为 `not_found` 时，让用户从 https://lite.ego.app/download 安装并完成首次启动，然后重跑 `doctor`。
- `seu-cli list --live` 读数智东南实时工作台，需要 macOS 辅助功能权限；执行前让用户在客户端打开「工作台 → 全部应用」并清空搜索框。
