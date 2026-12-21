# 命令与常用参数

参数、登录要求、操作影响的权威来源是 `seu-cli schema`：

```bash
seu-cli schema                 # 全部命令及其 authentication / effect
seu-cli schema spending        # 某条命令的完整参数
seu-cli schema notices fetch   # 子命令路径同样适用
```

`authentication` 取值：`none`、`browser_session`、`desktop_session_for_live`、`campus_network_credentials`。
`effect` 取值：`read`、`preview`、`prepare_draft`、`open_form`、`start_browser_session`、`end_browser_session`、`write_local_state`、`write`。

## 路由全表

| 领域 | 命令 | 登录 | 说明 |
| --- | --- | --- | --- |
| 自检 | `doctor` | 无 | 依赖、工作台、校园会话 |
| 自检 | `session` | 无 | 只读检查会话，不新建、不接管 |
| 自检 | `schema [command ...]` | 无 | 参数与影响 |
| 自检 | `services [name]` / `list` | 无（`--live` 需桌面会话） | 已接入服务；`--live` 读实时工作台。静态目录只是服务登记，不等于工作台可见应用；`catalog_unavailable` 时按 `fallback` 降级到静态目录 |
| 自检 | `catalog [keyword]` | 无 | 服务盘点、验证范围、办理条件 |
| 登录 | `login` | 无 | 打开登录页由用户完成；`--auto` 用钥匙串 |
| 登录 | `logout` | 无 | 收掉登录空间；用户空间需 `--force` |
| 校园卡 | `balance [all\|network\|card]` | 浏览器会话 | 校园卡与网费余额 |
| 校园卡 | `spending` | 浏览器会话 | 逐笔流水，按天与商户汇总 |
| 校园卡 | `recharge status` / `alert` | 浏览器会话 | 充值页支付方式与单笔限额；余额是否低于阈值 |
| 校园卡 | `recharge open` | 浏览器会话 | 打开并预填充值页，不创建订单、不扣款 |
| 校园网 | `network summary` / `bills` / `topups` | 浏览器会话 | 用量、月账单、充值记录 |
| 校园网 | `network status` / `doctor` | 无 | 网关与互联网连通性；指定网卡诊断 |
| 校园网 | `network login` | 校园网凭据 | 登录网关；可选择保存凭据供后台重连 |
| 校园网 | `network logout` | 无 | 注销指定网卡的网关会话 |
| 校园网 | `network service start` / `stop` / `status` | 无 | 后台自动重连服务 |
| 校园网 | `network config auto-login [on\|off]` | 无 | 读取或修改后台自动重连偏好 |
| 报修 | `repair history` / `detail CODE` | 浏览器会话 | 我的诉求列表与详情 |
| 报修 | `repair schema` | 无 | 表单字段 |
| 报修 | `repair draft` | 无 | 校验并打印草稿（预览） |
| 报修 | `repair prepare` | 浏览器会话 | 填在线表单，不提交 |
| 报修 | `repair open` | 浏览器会话 | 在 Ego Lite 打开表单 |
| 教务 | `academic timetable` / `exams` | 浏览器会话 | 研究生课表、考试 |
| 教务 | `academic certificate-types` | 浏览器会话 | 当前研究生账号在官方页面可选的证明类型 |
| 教务 | `academic degree-progress` / `blind-review` | 无 | 学位及毕业进度、校盲评阅书的官方入口和办理指引 |
| 公开 | `academic lectures` | 无 | 教务处和研究生院公开讲座公告，按发布日期筛选 |
| 教务 | `grades` | 浏览器会话 | 四张成绩表与汇总 |
| 图书 | `library loans` | 浏览器会话 | 当前在借 |
| 图书 | `library rooms` | 浏览器会话 | 研修间区域与占用时段 |
| 财务 | `finance bills` / `invoices` | 浏览器会话 | 缴费平台：欠费、已缴、票据 |
| 财务 | `finance reimbursements` / `projects` / `remuneration` | 浏览器会话 | 综合信息平台：报销、经费、酬金 |
| 教室 | `classrooms` | 浏览器会话 | 校区楼栋树、教室占用 |
| 体育 | `sports` | 浏览器会话 | 我的预约、场馆、时段 |
| 第二课堂 | `activities` | 浏览器会话 | 活动与学时 |
| 评教 | `evaluation` | 浏览器会话 | 待评教与历史（只读） |
| 门户 | `portal apps [keyword]` | 浏览器会话 | 应用中心入口 |
| 门户 | `portal tasks` | 浏览器会话 | 我的待办 / 我的申请 |
| 门户 | `portal application NAME` | 浏览器会话 | 指定事项的办理状态；`--source` 传列表里显示的来源 |
| 公开 | `campus calendar` / `shuttle` | 无 | 校历、接驳车入口 |
| 公开 | `notices sources` / `fetch` / `sync` / `list` / `digest` | 无 | 公开通知与讲座 |

## 常用参数（以 `schema` 为准）

**所有需要认证的命令**

- `--space <编号>`：指定已有任务空间。
- `--resume`：用户已在该空间完成登录，让命令接管它。`--resume` 必须配 `--space`。

**`spending`**

- `--days N`：默认 7，含当天，按上海时间自然日。
- `--from YYYY-MM-DD --to YYYY-MM-DD`：必须成对传入，含起止两天；与 `--days` 择一。

**`repair history` / `repair detail`**

- `--status`：待受理（默认）、办理中、待评价、已评价、已取消。
- `--page N`：默认第 1 页。
- `detail` 要沿用列表里的状态与页码。

**`notices`**

- `--category`：讲座、教务、研究生、学生、就业、图书、后勤、保卫、财务、国际、学院、学校、其他。
- `--source`：可重复或逗号分隔。
- `--keyword`、`--limit`、`--days N`、`--since YYYY-MM-DD`（与 `--days` 择一）。
- `fetch` / `sync` / `digest` 联网；`list` 与 `digest --stored` 只读本地状态。
- `--state-dir <目录>` 或 `SEU_CLI_STATE_DIR`：改状态文件位置（默认 `~/.seu-cli/notices.json`）。

**`classrooms`**

- 无 `--campus`：返回校区 → 楼栋树。
- `--campus <校区>`（`--date` 默认今天）、`--building`、`--seats`（后两者需先给 `--campus`）。

**`sports`**

- 默认我的预约；`--resources` 场馆列表；`--resource <名称或 id> --date <日期>` 场馆时段；`--limit` / `--offset` 分页。

**`library rooms`**

- `--campus <校区>`、`--area <区域>`、`--date <日期>`。

**`finance`**

- `--page`、`--page-size`、`--search`、`--from` / `--to`（成对）、`--due-detail`、`--history`。

**`recharge open`**

- `--method`：`wechat`、`alipay`、`wallet`、`ecny`，缺省 `wechat`。`bank`（银行卡圈存）只在用户**明确要求**时使用：页面绑卡后可能一点就扣款，命令只预填、不提交，仍建议用户本人操作。
- `--amount`：预填金额（元），最多两位小数；超过单笔限额会在参数校验或页面侧失败（`amount_over_limit` 等）。

**`recharge alert`**

- `--threshold`：必填，余额低于该值时返回 `below_threshold`。

**`network login` / `logout` / `status` / `doctor`**

- `--interface`：操作系统网卡名称。登录、注销和网关状态按所选网卡的源 IPv4 复核。
- `login --prompt-credentials`：重新输入账号密码以更新已保存凭据。更新前先停后台重连并注销当前会话。
- **Agent 不要用对话代跑 `network login`**：没有已保存凭据时，命令要交互终端输入账号密码，并在 stderr 问是否保存 `[y/N]`。应先 `network status` / `network doctor` 诊断，再让用户在本机终端执行登录；口令不要写进对话。
- 网关本已在线时，本次输入可能不会被验证保存（`credentials_saved: false`）；要更新凭据须先 `network logout` 再 `network login --prompt-credentials`。

**`evaluation` / `activities` / `grades` / `academic` / `portal` / `balance` / `network summary|bills|topups` / `library loans`**

无必填参数；具体可选参数查 `seu-cli schema <命令路径>`。

## 登录时限覆盖

`SEU_CLI_SIGNON_TIMEOUT` / `SEU_CLI_SIGNON_SETTLE` / `SEU_CLI_SIGNON_POLL`（毫秒，缺省 15000 / 3000 / 100）。只在慢网或慢机器上放宽，不要为了让某一步通过而调大缺省值。

## 导出

本 CLI 不提供文件导出。需要日历或表格时，用 `notices` / `grades` / `academic timetable` 返回的 JSON 自行生成，并说明是自行拼装的。
