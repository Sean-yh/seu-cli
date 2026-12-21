# state、退出码与处理动作

## 退出码

| 退出码 | 含义 | 处理 |
| --- | --- | --- |
| 0 | 成功（`state` 为 `ok`，或命令自己声明的成功态） | 正常解读 `data` |
| 1 | 业务操作失败或尚未完成 | 读 `state` 决定下一步，不要原样重试 |
| 2 | 参数用法错误 | 诊断在 stderr；用 `seu-cli schema <命令路径>` 修正参数后重跑 |

超时也返回 JSON：`state` 为 `browser_timeout`，`timeout_ms` 是本次等待时长，退出码 1。本次新建的任务空间会被自动收掉；用 `--space` 指定的已有空间原样保留，可以稍后重试。

## 通用 state

| state | 含义 | 处理 |
| --- | --- | --- |
| `ok` | 成功 | 解读结果 |
| `login_required` | 停在登录页 | 用户在已打开的空间完成登录，保留原命令与参数加 `--space <space> --resume` 重跑；或先跑 `seu-cli login` |
| `login_required` + `reason: vpn_gateway` | 当前网络停在学校 VPN 网关 | 连上校园网或 VPN 后重跑 |
| `login_pending` | 空间已交回给用户，等其登录 | 用户登录后加 `--resume` 继续 |
| `resume_required` | 空间归用户所有 | 用户确认后加 `--resume` 接管 |
| `credential_missing` / `credential_unreadable` | 钥匙串里没有或读不到凭据 | 让用户在本机终端按 README 写入或更新凭据 |
| `captcha_required` | 门户要求验证码 | 自动登录已停下；让用户手动在那个空间完成，不要重试 |
| `bad_credentials` | 用户名或密码错误 | 让用户更新钥匙串凭据；不会自动重试 |
| `space_missing` / `wrong_space` | 指定编号找不到或名字对不上 | 去掉 `--space` 重跑，或改用正确的编号 |
| `space_user_owned` | 空间归用户所有 | 需要用户确认；`logout` 要 `--force` |
| `browser_timeout` | 等待超时 | 看 `timeout_ms`；可稍后重试一次 |
| `browser_error` | 浏览器调用失败 | 看 `driver_exit`；检查 Ego Lite 与登录态 |
| `catalog_unavailable` | `services --live` 读不到工作台 | **不是「没有服务」**；看 `reason` / `requires`，按 `fallback`（`seu-cli services`）读静态登记目录；`retryable` 为假时不要重试 |
| `error` | 命令内部错误 | 看 `message` |

## 「没有数据」与「没读出来」

这两类必须区分，不要把后者说成前者。

- **服务端自己声明为空**才算空：例如 `no_records`、`no_paid_records`、`no_invoices`、`not_registered`，以及 `empty: true` 且服务端 `count` / `total` / `totalSize` 也为 0。
- **核验不过**一律不算空：`structure_unverified`、`columns_unverified`、`fields_unverified`、`response_unverified`、`unverified`、`term_unverified`、`table_not_found`、`endpoint_missing`、`endpoint_not_allowed`。如实报告「读取失败/结构未核验」，不要报「没有记录」。
- `partial`：部分分组成功、部分失败，看 `failures` / `errors` 列出失败项。
- `truncated`：结果被截断，看 `pagination_semantics` 说明，不要当成全量。

## 通知源（`notices`）

`sources[]` 里每个源给出本次状态：

| 状态 | 含义 |
| --- | --- |
| `ok` | 抓取成功 |
| `http_error` / `network_error` / `timeout` | 请求层失败 |
| `parse_empty` | 页面结构变了或内容由脚本渲染，**不是**「今天没有通知」 |
| `campus_only` | 该源仅限校内网或 VPN 访问 | 连上校园网或 VPN 后重跑 |
| `bad_source` | 源登记有问题 |

另有三个计数用来区分「真的没通知」和「解析没抓到」：`undated_dropped`（有标题没日期）、`title_rejected`（标题长度不合规或形如电话、邮箱）、`future_dropped`（日期落在未来）。顶层 `state` 为 `partial` 时部分源失败，`errors` 列出失败源。

## 充值与校园网

| state | 含义 | 处理 |
| --- | --- | --- |
| `page_ready` | 充值页已打开并预填 | 退出码 `0`。把页面交给用户核对和支付，不要代提交 |
| `below_threshold` | 校园卡余额低于给定阈值（`recharge alert`） | 退出码仍是 `0`，不要当成「命令失败」；看 `below_threshold: true` 和 `recharge_command`，不要自行扣款 |
| `method_unavailable` / `amount_over_limit` / `recharge_unverified` | 充值页方式不可用、超限或回执含支付票据 | 退出码 `1`；如实报告，不要重试代付 |
| `route_unverified` | `network doctor` 选不出可用校园网路由 | 看 `message`；必要时让用户指定 `--interface` |
| `error`（`network login`） | 网关登录失败，或当前没有交互终端且没有已保存凭据 | 让用户在本机终端重跑；不要在对话里收集口令 |

`network status` 成功时 `state` 仍为 `ok`，是否在线看 `gateway`（`online` / `offline`）和 `internet`。网关离线不是「没有数据」。

`service_unavailable`（`classrooms`）和 `loans_entry_missing`（`library loans`）通常表示校外网络或页面没出来，连上校园网或 VPN 后重跑。

## 重试策略

- `login_required` / `login_pending` / `resume_required`：完成登录后重跑一次。
- `browser_timeout`、`network_error` 类：最多重试一次。
- 各类 `*_unverified` / `structure_unverified` / `columns_unverified` / `fields_unverified`、以及参数错误：**不要重试**，直接报告。
- 不要循环轮询；不要为了通过而放宽时限缺省值。
