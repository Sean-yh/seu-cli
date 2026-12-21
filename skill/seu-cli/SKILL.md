---
name: seu-cli
description: "用本机 seu-cli 查询东南大学校园服务：校园卡余额、消费与充值预填、网费与校园网连接、报修进度、研究生课表/考试/成绩、图书借阅与研修间、财务缴费与报销、教室占用、体育场馆、第二课堂、评教、公开通知与讲座。命令输出 JSON，不提交任何业务表单。当用户问校园卡、充值、网费、校园网、报修、课表、考试、成绩、图书馆、缴费、报销、空教室、场馆、讲座或校园通知时使用。"
---

# 东南大学校园服务（seu-cli）

`seu-cli` 是唯一事实来源。本 Skill 只说明何时调用、如何解释结果，不实现抓取或业务逻辑。

## 按需读取

只在需要时读对应文件，不要一次全读：

- 命令与常用参数 → `references/commands.md`
- state、退出码与处理动作 → `references/states.md`
- 登录、任务空间、`--space` / `--resume` → `references/login.md`
- 只读边界与隐私 → `references/privacy-safety.md`
- 自然语言 → 命令 → `references/examples.md`

参数、登录要求和操作影响一律用 `seu-cli schema <命令路径>` 现查。不要凭记忆拼参数，也不要把本 Skill 里的示例当成参数清单。

## 前置检查

1. `seu-cli --version` 确认 CLI 可用。
2. `seu-cli doctor` 看依赖：`ego_browser.state` 为 `not_found` 时，让用户先装好 Ego Lite 并完成首次启动（https://lite.ego.app/download），装好后重跑 `doctor`。`campus_session` 报告当前校园会话。
3. 需要认证的命令先跑 `seu-cli session`（只读，不新建、不接管空间）。
4. 不确定有没有对应命令时，用 `seu-cli list` 查已接入服务，用 `seu-cli catalog [关键词]` 查已盘点服务的验证范围与办理条件。

## 命令路由（摘要）

| 用户意图 | 命令 |
| --- | --- |
| 校园卡、网费余额 | `seu-cli balance` |
| 校园卡消费 | `seu-cli spending --days 7` |
| 校园卡充值页、低余额 | `seu-cli recharge status` / `recharge alert --threshold 20` |
| 打开并预填充值页 | `seu-cli recharge open`（不创建订单、不扣款） |
| 校园网用量、账单、充值记录 | `seu-cli network summary` / `network bills` / `network topups` |
| 校园网连不上、网关登录 | `seu-cli network status` / `network doctor` / `network login` |
| 报修进度 | `seu-cli repair history` / `repair detail CODE` |
| 研究生课表、考试 | `seu-cli academic timetable` / `academic exams` |
| 研究生成绩 | `seu-cli grades` |
| 图书借阅、研修间 | `seu-cli library loans` / `library rooms` |
| 缴费、票据 | `seu-cli finance bills` / `finance invoices` |
| 报销、经费、酬金 | `seu-cli finance reimbursements` / `finance projects` / `finance remuneration` |
| 教室占用 | `seu-cli classrooms` |
| 体育场馆 | `seu-cli sports` |
| 第二课堂、评教 | `seu-cli activities` / `seu-cli evaluation` |
| 门户应用、待办、申请进度 | `seu-cli portal apps` / `portal tasks` / `portal application` |
| 校历、接驳车 | `seu-cli campus calendar` / `seu-cli campus shuttle` |
| 公开通知与讲座 | `seu-cli notices digest --category 讲座` |

完整路由与常用参数见 `references/commands.md`。

## 输出处理

- 每条业务命令向 stdout 写一个 JSON 对象；参数错误的诊断在 stderr。
- 退出码：`0` 成功，`1` 业务操作失败或尚未完成，`2` 参数用法错误。
- 按 `state` 判断是否需要补登录或处理其他业务状态，不要依赖人类文案。
- 只回显用户需要的字段；学号、金额、票据链接等不要主动展开。
- 结果里如实标注的未实测项（`amount_unit: unverified`、`notes`、`missing_fields`、`skipped_columns`、`pagination_semantics` 等）不要当成已核实的口径转述给用户。
- 解析失败不会被当成「没有数据」：看到 `structure_unverified`、`columns_unverified`、`fields_unverified` 一类 state，如实报告，不要说「没有记录」。

## 登录

- `login_required`：让用户在已打开的 Ego Lite 空间完成校园登录，然后**保留原命令和参数**加 `--space <结果里的 space> --resume` 重跑。
- `login_pending`、`resume_required`：同理，细节见 `references/login.md`。
- 不要替用户填账号、密码或验证码。`seu-cli login --auto` 只用 macOS 钥匙串里的凭据；遇到 `captcha_required` 或 `bad_credentials` 就停下交给用户，不要重试。
- 校园网走两套会话：门户账务用浏览器 `--space` / `--resume`；网关登录用 `network login`（细节见 `references/login.md`）。连不上时先 `network status` / `network doctor`，没有已保存凭据时**不要代跑** `network login`，让用户在本机终端完成。

## 边界

- 查询命令只读。会改本机或网关状态的命令要先看 `seu-cli schema` 的 `effect`：`notices sync` 只写本机通知状态；`repair prepare` 只填草稿不提交；`recharge open` 只打开并预填充值页；`network login` / `logout` 改网关会话，保存凭据和 `network service start|stop`、`network config auto-login on|off` 须由用户确认。`login` / `logout` / `repair open` 只影响浏览器任务空间，不改业务数据。
- 报修：先 `repair draft` 预览，再 `repair prepare` 填表；**核对与提交必须由用户本人在服务页面完成**。
- 充值：`recharge open` 默认 `--method wechat`；**不要点提交、不要代付**。微信/支付宝跳转须由用户本人确认；除非用户明确要求，不要用 `--method bank`（圈存风险高）。
- 校园网账号密码只在本机终端提示时由用户输入；不要索取、不要写进对话。没有已保存凭据时，不要替用户执行 `network login`。
- 不支付、不开票、不退费、不预约、不取消、不签到、不报名、不评教、不选课、不改个人信息、不下载票据。
- 不绕过统一身份认证、验证码或访问控制；不高频轮询，失败最多重试一次。
- Cookie、会话、授权票据地址都是登录凭证：不要索取、回显、记录或转发。
