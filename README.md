<div align="center">

<a href="https://xiaoan17.github.io/seu-cli/">
  <img src="docs/assets/og-main.png" alt="seu-cli — 东南大学校园服务命令行工具" width="100%" />
</a>

# seu-cli

**东南大学校园服务命令行工具（macOS）· 为师生与 AI Agent 打造的只读优先 JSON 接口**

<p>
  <a href="https://www.npmjs.com/package/@anbc_17/seu-cli"><img src="https://img.shields.io/npm/v/@anbc_17/seu-cli?color=136847&label=npm" alt="npm version" /></a>
  <a href="https://github.com/xiaoan17/seu-cli/releases/latest"><img src="https://img.shields.io/github/v/release/xiaoan17/seu-cli?color=0E4A33&label=release" alt="GitHub Release" /></a>
  <a href="https://github.com/xiaoan17/seu-cli/actions/workflows/ci.yml"><img src="https://github.com/xiaoan17/seu-cli/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <img src="https://img.shields.io/badge/platform-macOS%20arm64%20%7C%20x64-11211B" alt="macOS arm64 and x64" />
  <img src="https://img.shields.io/badge/node-%3E%3D18-1D8A5E" alt="Node.js 18+" />
  <img src="https://img.shields.io/badge/safety-Read--Only%20First-D4A143" alt="Read-Only First" />
</p>

<p>
  <a href="https://xiaoan17.github.io/seu-cli/">项目首页</a> ·
  <a href="#安装">快速安装</a> ·
  <a href="#校园服务">20 项校园服务</a> ·
  <a href="#给-agent-的安装与使用-prompt">Agent 一键接入</a> ·
  <a href="skill/seu-cli/SKILL.md">Agent Skill</a> ·
  <a href="https://github.com/xiaoan17/seu-cli/releases">版本发布</a>
</p>

</div>

---

用 `seu-cli` 在 Mac 终端查询东南大学的校园卡余额与消费、充值页状态、研究生成绩与课表、空闲教室、体育场馆、财务缴费与报销、校园网、线上报修、图书研修间及全校公开通知，也可以直接交给 AI Agent 安全代查。所有业务命令统一通过 JSON 返回结构化结果，退出码语义清晰，天然适合脚本与 Agent 编排。

### 核心特性

| 维度 | 工程契约 |
| --- | --- |
| **一站式覆盖** | 已接入 **20 项** 东南大学高频服务与公开信息源（生活账务、教务学术、教室场馆、财务报销、通知公告） |
| **AI Agent 原生** | 内置 `seu-cli schema` 自描述契约、`seu-cli doctor` 环境自检与开箱即用的 [`skill/seu-cli`](skill/seu-cli/SKILL.md) |
| **只读优先边界** | 查询命令绝不提交表单；充值（`recharge open`）与报修（`repair prepare`）仅预填，最终确认与扣款一律交回本人 |
| **隐私与核验守卫** | 自动剥离借用人、手机号、认证票据等敏感字段；页面结构异常或停在 VPN 网关时返回可定位诊断码，绝不把报错当「无数据」 |

<details>
<summary>查看能力矩阵与 AI Agent 协作宣传图（含 OpenGraph / 分享素材）</summary>

<p align="center">
  <img src="docs/assets/og-features.png" alt="seu-cli 校园服务能力矩阵" width="100%" />
</p>
<p align="center">
  <img src="docs/assets/og-agent.png" alt="seu-cli AI Agent 安全协作流" width="100%" />
</p>

</details>

## 安装

需要 macOS（Apple Silicon 或 Intel）和 Node.js 18 或更新版本。安装后提供 `seu-cli` 和 `seu-campus` 两条命令。

此前全局安装过包名为 `seu-cli` 的旧版 GitHub 安装包时，先运行 `npm uninstall -g seu-cli`，再安装下方的新包。

### 从 npm 安装

```bash
npm install -g @anbc_17/seu-cli
seu-cli --version
```

重新运行安装命令可升级到最新版。卸载用 `npm uninstall -g @anbc_17/seu-cli`。[npm 包](https://www.npmjs.com/package/@anbc_17/seu-cli)

### 从 GitHub Releases 安装

下载 `anbc_17-seu-cli-0.11.0.tgz`，在下载目录运行以下命令。[GitHub Release v0.11.0](https://github.com/xiaoan17/seu-cli/releases/tag/v0.11.0)

```bash
npm install -g ./anbc_17-seu-cli-0.11.0.tgz
```

同时下载校验文件后，可运行 `shasum -a 256 -c anbc_17-seu-cli-0.11.0.tgz.sha256` 核对安装包。

### 给 Agent 的安装与使用 Prompt

把下面整段复制给有终端权限的 Agent，将最后一行换成你要办的事。

```text
请在我的 Mac 上安装并使用 seu-cli（https://github.com/xiaoan17/seu-cli）。

1. 确认当前终端在 macOS（Apple Silicon 或 Intel）上，且 Node.js 版本为 18 或更新。
   复用已安装的 @anbc_17/seu-cli。需要安装时运行 npm install -g @anbc_17/seu-cli。
   如果旧版全局包 seu-cli 占用了命令，按仓库 README 的安装说明迁移。
2. 运行 seu-cli --version 和 seu-cli doctor。用 seu-cli list 查找服务，再用
   seu-cli schema <命令路径> 确认参数、登录要求和操作影响。
   查校园卡消费时，先看 seu-cli schema spending，再执行 seu-cli spending --days 7。
3. 网页业务需要 Ego Lite 的 ego-browser。若 doctor 的 ego_browser.state 为 not_found，
   检查 Ego Lite 是否已安装并完成首次启动。缺少时从 https://lite.ego.app/download 安装，
   启动后重跑 doctor。读取数智东南实时工作台（seu-cli list --live）需要 macOS 辅助功能权限。
   执行前在客户端打开「工作台 → 全部应用」并清空搜索框。
4. 如果业务命令返回 login_required，让我在已打开的 Ego Lite 空间完成校园登录。
   等我登录后，保留原命令和参数，加上 --space <JSON 返回的 space> --resume 继续。
5. 汇报安装版本，并根据业务命令返回的 JSON 给出查询结论或具体阻塞状态。
   如果我要求准备报修，先用 seu-cli repair draft 预览，再用 seu-cli repair prepare 填表。
   填好后交给我在服务页面核对并提交。

我的任务是查最近 7 天的校园卡消费，告诉我总额和消费金额最高的三个商户。
```

## 快速开始

```bash
seu-cli doctor
seu-cli list
seu-cli balance
seu-cli spending --days 7
```

`doctor` 检查本机依赖，`list` 显示可用的服务入口和命令。余额、消费和在线报修等网页业务需要 Ego Lite 的 `ego-browser` 和校园登录会话。

需要认证的命令会复用已有会话。若返回 `login_required`，在打开的浏览器空间完成登录，再用原命令加 `--space <编号> --resume` 继续。编号取自结果的 `space` 字段。也可以先跑 `seu-cli login` 把登录这一步单独做完，详见下方「登录与会话」。

实时工作台读取使用包内的 `seu-campus`，需要数智东南客户端和 macOS 辅助功能权限。在客户端打开「工作台 → 全部应用」并清空搜索框后，运行 `seu-cli list --live`。

不带 `--live` 的 `seu-cli list` 读的是**已接入 CLI 的服务登记**（`scope: registered_services`），不等于工作台当前可见的应用；带 `--live` 读的才是工作台（`scope: visible_workbench`）。读不到工作台时返回 `catalog_unavailable`，并给出 `scope`、`reason`、`requires`、`fallback`（`seu-cli services`）与 `retryable`，不要把它当成「一个服务都没有」。`reason` 取值：`helper_not_found`（没装或找不到 `seu-campus`）、`workbench_unavailable`（客户端没开或没有辅助功能权限）、`helper_timeout`、`helper_failed`、`invalid_helper_output`、`interrupted`。

## 校园服务

| 场景 | 命令 | 返回内容 |
| --- | --- | --- |
| 校园卡和网费 | `seu-cli balance` | 校园卡和网费余额。加 `network` 只查询网费余额 |
| 校园卡充值 | `seu-cli recharge status`、`seu-cli recharge open`、`seu-cli recharge alert` | 充值页可用支付方式与单笔限额；打开并预填充值页；余额是否低于阈值（不扣款） |
| 校园卡消费 | `seu-cli spending --days 7` | 逐笔流水，按天和商户汇总 |
| 校园网 | `seu-cli network summary` | 网费余额、已用流量、计费方式 |
| 校园网账务 | `seu-cli network bills`、`seu-cli network topups` | 校园网门户当前显示的月账单和充值明细 |
| 报修 | `seu-cli repair history --status 办理中` | 「我的诉求」中指定状态的报修记录 |
| 研究生课表和考试 | `seu-cli academic timetable`、`seu-cli academic exams` | 当前学期本人可见的课表和考试信息 |
| 研究生证明 | `seu-cli academic certificate-types` | 当前研究生账号在官方页面可选的证明类型 |
| 学位进度和校盲评阅书 | `seu-cli academic degree-progress`、`seu-cli academic blind-review` | 官方入口和办理指引 |
| 素养讲座 | `seu-cli academic lectures --days 30 --limit 10` | 教务处和研究生院公开讲座公告，按发布日期筛选 |
| 图书借阅 | `seu-cli library loans` | 当前在借记录 |
| 研修间 | `seu-cli library rooms --campus 九龙湖校区` | 可查询的区域，按区域和日期可查房间占用时段 |
| 门户应用 | `seu-cli portal apps 课表` | 当前账号可见的匹配入口，省略关键词可查看初始列表 |
| 待办和申请 | `seu-cli portal tasks`、`seu-cli portal tasks --view applications` | 「我的待办」或「我的申请」首批事项 |
| 申请进度 | `seu-cli portal application '事项名称' --source '来源'` | 首批列表中唯一匹配的本人 InfoPlus 申请状态 |
| 财务处缴费 | `seu-cli finance bills`、`seu-cli finance invoices` | 欠费部门汇总、缴费项目、已缴记录；电子票据开票状态与链接（只读） |
| 研究生成绩 | `seu-cli grades` | 学位课程、非学位课程、必修环节、本科成绩四张表，以及规格化平均成绩与学分汇总（只读） |
| 第二课堂 | `seu-cli activities` | 校园活动，以及活动中心 / 我的活动 / 我的学时三个列表（只读） |
| 本科评教 | `seu-cli evaluation` | 待我评教与历史评教记录（只读） |
| 教室查借 | `seu-cli classrooms` | 校区/楼栋树，以及指定日期的教室占用情况（只读） |
| 体育场馆 | `seu-cli sports` | 本人场馆预约、可预约场馆列表与场馆时段（只读） |
| 校历 | `seu-cli campus calendar` | 当前学年公开校历及附件，用 `--year` 指定学年 |
| 接驳车 | `seu-cli campus shuttle` | 官方公告和实时班次入口 |
| 公开通知与讲座 | `seu-cli notices digest --category 讲座` | 全校各部门与学院的公开通知、讲座预告，按分类汇总 |

消费统计按上海时间计算自然日，默认包含当天及之前六天。指定起止日期时，`--from` 和 `--to` 须一起传入，统计包含起止两天。指定区间与 `--days` 择一使用。餐饮支出按商户名称识别。

账单页读不出来时，`billing_unavailable` 会带上 `page`（第几页）和 `reason`：`path_not_billing`、`table_missing`、`still_loading`、`pagination_total_unparsed`、`page_not_active`、`rows_missing`、`next_button_missing`、`columns_unrecognized`、`cell_count_mismatch`、`page_not_advanced`、`response_not_observed`（页面看着正常，但没观察到这一页的数据请求）、`origin_not_card`、`page_unreadable`。流水没有按入账时间倒序排列时不再整体失败：会读到整页都早于起始日期为止，按时间重新排序，并在结果里标 `reordered: true`。

```bash
seu-cli spending --from 2026-01-01 --to 2026-01-31
seu-cli library rooms --campus 九龙湖校区 --area 三楼中厅西侧 --date 2026-12-04
```

`academic lectures` 默认返回最近 30 天内发布的最多 20 条公开公告。`--days 0` 可浏览已登记栏目抓取到的历史公告。`academic degree-progress` 与 `academic blind-review` 返回 `scope: official_entry_guide`，个人办理状态需在对应校园页面查看。

研修间的 `segments` 是页面标记的占用或关闭时段，`unoccupied` 是可核验的空闲时段。预约资格和实时余量以图书馆系统为准。查询申请详情时，请使用「我的申请」列表显示的事项名称和来源。实时接驳车班次和预计到站时间可在数智东南「云游东南 → 接驳车」查看。

## 校园卡充值（只探测、只预填，不扣款）

```bash
seu-cli recharge status                          # 只读：余额、可用支付方式、单笔限额
seu-cli recharge open --method wechat --amount 100   # 打开充值页并预填，页面交给你
seu-cli recharge alert --threshold 20            # 余额是否低于阈值，给定时提醒用
./scripts/seu-recharge-alert.sh 20                # 同一件事，但低于阈值时发一条 macOS 通知
```

充值页不在学校域名下：`vcard-app.seu.edu.cn/plat/shouyeUser` 的「充值」入口会跳到建行 H5（`app.xiaoyuan.ccb.com`）。未登录时首页只显示「卡片圈存」，脚本会按「全部应用 → 请登录 → 登录」走完统一认证再找「充值」。

| 命令 | 返回内容 |
| --- | --- |
| `recharge status` | `card_balance`、`per_transaction_limit`、`methods[]`（`key` / `label` / `selected` / `recommended`）、`recommended_method`（缺省微信）、`bank_card_bound`、`order_created: false` |
| `recharge open` | `state: page_ready`、`page`、`method`、`method_label`、`amount`；页面已交给本人，不收空间 |
| `recharge alert` | `state` 为 `ok` 或 `below_threshold`，附 `balance`、`threshold`、`recommended_method` 与下一步命令 |

`scripts/seu-recharge-alert.sh` 包装了 `recharge alert`：低于阈值时发 macOS 通知并打印下一步命令；读不到余额（登录失效等）时以非零码退出，不会被当成「余额充足」。会话过期时会借用 `scripts/seu-auto.sh` 用钥匙串凭据自动登录后重试。

**边界**：
- **不创建订单、不扣款**：脚本不点「卡片充值」提交按钮，也不调建行的下单、圈存、订阅接口；测试里有守卫断言这些字符串一个都不出现。
- **微信与支付宝要本人确认**：页面上这两条是跳 App 的小程序支付（`weixin://` / `alipays://`）。桌面浏览器会弹系统「要打开微信吗」弹窗，自动化点不了（自动化环境里表现为 `ERR_UNKNOWN_URL_SCHEME`），要本人点「打开微信」；手机上在慧新 E 校 App 里可直接完成。`open` 最多把金额和方式预填好。
- **银行卡支付（圈存）不做自动化**：页面绑卡后一次调用就扣款，命令行不碰。
  2026-12-08 实测：绑定的那张建行卡提交 1 元圈存，建行返回 `ERRORCODE: YBLA3221KXZ1`、`错误码:60050 错误信息:不支持的银行卡`，余额未变。圈存能否成功取决于绑定的卡是否支持，不是所有卡都行。
- **票据不进结果**：跳转链上的 `synjones-auth`、`ccbParam`、`SKEY` 等一旦出现在回执里，整体判 `recharge_unverified`。
- 校园卡「智能充值」（服务端自动充值）当前账号显示「暂无设置」，未开放。

状态取值：`ok`、`page_ready`、`below_threshold`、`login_required`、`login_pending`、`resume_required`、`recharge_space_missing`、`entry_unavailable`、`page_unverified`、`method_unavailable`、`method_unverified`、`amount_over_limit`、`amount_unverified`、`recharge_unverified`、`browser_error`、`browser_timeout`。

### 报修记录与填表

```bash
seu-cli repair history --status 已评价 --page 2
seu-cli repair detail CODE --status 已评价 --page 2
seu-cli repair schema
seu-cli schema repair prepare
```

报修列表默认查「待受理」的第 1 页。也支持「办理中」「待评价」「已评价」「已取消」。查询详情时，将 `CODE` 替换为列表中的 `code`，并沿用该列表的状态和页码。

`seu-cli repair open` 可打开报修表单。用 `seu-cli repair draft` 预览草稿，再用 `seu-cli repair prepare` 填写在线表单。核对信息和提交在服务页面完成。

## 财务处缴费查询（只读）

```bash
seu-cli finance bills --page-size 5
seu-cli finance bills --due-detail
seu-cli finance invoices --page-size 5
```

两个命令读的是财务处缴费平台（`caiwuchu.seu.edu.cn`）的个人数据，**全部只读**：

| 命令 | 返回内容 |
| --- | --- |
| `finance bills` | `due.departments`（欠费部门汇总）、`paid.items`（缴费项目：应缴、已缴、减免、票据金额）、`paid.records[]`（每个缴费项目的已缴记录，含 `attempts` 记录试过的查询参数）；`--due-detail` 额外按部门查应缴明细 |
| `finance invoices` | `tickets.rows[]`：票据号码、票据代码、开票日期、金额、`pdfUrl` 与 `invoice_state` |

常用参数：`--page`、`--page-size`、`--search`、`--from`/`--to`（`YYYY-MM-DD`，一起传），以及和其他命令一样的 `--space`/`--resume`。

**边界**：不支付、不开票、不申请退费、不改个人信息、不下载票据（只给链接）。脚本里只允许调用 6 个查询接口，测试里有守卫断言支付/退费/开票/改绑一类路径一个都不出现。

**会话**：平台走统一身份认证，已有 `seu-cli login` 的会话就直接可用，**不需要二次登录**，也不需要平台自带的密码（初始密码是身份证后 6 位，我们不用它）。命令自建「东南大学财务处缴费查询」空间，跑完即收，不会堆积。

**隐私**：`getUser` 只用来判断登录是否成功，身份证、护照、手机、邮箱等字段值不进结果；票据的 `key`、`fid` 只列字段名，不输出值。

**尚未实测、结果里如实标注的**：

- 金额单位（`feeamt`、`paidamt`、`payamt`、`ticketAmt` 等）——按接口原值输出，未做任何换算，`amount_unit` 为 `unverified`。
- `kpstatus` 的完整枚举与 `operation` 的含义（目前只观察到 `开票成功` / `--`）。
- 分页上限、`search` 匹配字段、日期格式；`count` 与 `total` 的语义（实测出现过 `count: 0` 而 `total` 等于实际条数）。
- `pdfUrl` 是永久链接还是短时效签名——只输出链接，不下载。
- 平台暂停服务（`PAY_STOP_SIGN`）的判定只做文本标记识别。

状态取值：`ok`、`no_paid_records`、`no_invoices`、`partial`，以及失败时的 `login_required`（含 `store_missing`/`signon_page`/`http_401`/`code_401` 四种原因；停在 VPN 网关时 `signon_page` 会变成 `vpn_gateway`）、`service_suspended`、`token_unverified`、`endpoint_missing`、`endpoint_not_allowed`、`response_unverified`、`structure_unverified`、`fields_unverified`、`unverified`、`finance_space_missing`、`finance_tab_ambiguous`、`browser_error`。只有 `ok` 的退出码是 0；接口返回空列表只有在服务端自己的 `count`/`total` 也是 0 时才接受，否则报 `structure_unverified`，**不会把解析失败当成「没有记录」**。

## 研究生成绩（只读）

```bash
seu-cli grades
```

读的是信息门户「我的成绩应用」（ehall），统一认证直接可进。返回四组表与一个汇总：

| 字段 | 内容 |
| --- | --- |
| `degree_courses` | 学位课程：课程、课程学分、成绩、规格化成绩、选修学期、成绩属性 |
| `non_degree_courses` | 非学位课程：同上六列 |
| `compulsory` | 必修环节：必修环节、学分、成绩 |
| `undergraduate` | 本科成绩：课程名称、课程学分、选修学期、成绩、成绩属性 |
| `summary` | `normalized_average`（规格化平均成绩）、`degree_credits`（学位学分）、`elective_credits`（选修学分） |

**核验**：四张表按 `table#xwkTable` / `#xxkTable` / `#bxkTable` / `#bkcjTable` 定位（必须唯一且可见），表头文字逐字且顺序一致才认，每行单元格数必须等于表头数、不得有跨列单元格；表头核验通过且零数据行才算空表，解析不出来一律不算空。汇总按标签抓唯一可见节点，抓不到或形状不是纯数字就缺省并写进 `notes`，不猜。

**边界**：只读 DOM，不点页签、不填表、不发请求、不下载。成绩按页面原值输出，不脱敏、不换算。

状态取值：`ok`（退出码 0）、`no_records`（四表都核验通过但一行都没有），以及 `login_required`、`grades_space_missing`、`grades_tab_ambiguous`、`table_not_found`、`columns_unverified`、`structure_unverified`、`unverified`、`browser_error`、`browser_timeout`。

## 第二课堂与本科评教（只读）

### `seu-cli activities`

读的是 `dekt.seu.edu.cn/zhtw/`，统一认证直接可进。页面自己的请求形状：`POST /zhtw/ctx` 取菜单，校园活动走 `GET /zhtw/index/loadXywhhd`，三个列表走 `GET /zhtw/zyz/{hdzx,wdhd,zyzck}/ajaxList`（列表模板与查询串都取自子页面本身，菜单令牌只在页面内使用，不进输出）。

返回：
- `ctx{code, success, menu_count}`；
- `campus_activities{state, endpoint, rows, empty, missing_fields, fields_source, extend_keys}`；
- `lists[3]{key, state, endpoint, page, count, page_index, page_size, total_pages, empty, filters, query_keys, page_fields, row_keys, not_registered, rows, fields_source}`，三个 `key` 是 `activity_center` / `my_activities` / `my_hours`；
- `failures`、`truncated`、`amount_unit`、`pagination_semantics`、`notes`。

**边界与未实测**：
- **只读**：不报名、不提交、不评价。
- 学时列表按字段名屏蔽身份与联系方式（`withheld_fields` 如实列出被屏蔽的字段名）。
- 空结果**只在服务端自己声明为空**（`data` 为空且 `count === 0`）时才接受；页面自带「您还未注册成志愿者」标记时记为 `not_registered`。
- 学时单位（`fwzsc`）未实测，按原值输出。
- 只实测过第 1 页、`limit=20`，分页语义未实测。
- 活动中心与我的活动本次实测为空，其行结构未实测。

### `seu-cli evaluation`

读的是 `pjxt.seu.edu.cn` 的本科评教应用（ehall 系 `wspjyyapp` / 模块 `xspj`），**不填写、不提交任何评教**。

**入口必须走门户授权**：这个应用不能直接打开深链——EMAP 会直接返回 403 页面。命令的做法是：

1. 打开门户应用中心 `https://i.seu.edu.cn/`，在同源 iframe 里找到含「本科评教」的 frame；
2. 从应用中心自己的前端数据里取该应用的 `serviceWid`（`permission` 必须是 `true`）；
3. 调门户自己的**只读**授权查询 `shell.serviceShow({ params: { serviceId, isMobile: 0 } })`；
4. `grantData` **恰好一条**才用它的 `serviceUrl` 打开应用；0 条报 `grant_missing`，多于 1 条报 `grant_ambiguous`（只列 `modelName`）。

门户的埋点与收藏类写接口（`visitService` / `collectService` / `serviceCollect` / `checkServiceHealth` / `openService`）一律不调，也不点击磁贴。

返回（每组都带 `state` / `endpoint` / `total_size` / `page_size` / `empty` / `rows` / `missing_fields` / `fields_source`）：

| 字段 | 内容 |
| --- | --- |
| `term` | 当前学期 `code` / `name` / `name_en` / `source` |
| `server_time` | 服务端时间（`CURRTIME`） |
| `terms` | 学期字典（`DM` / `MC` / `MC_en`） |
| `counts.pending` | 待评教各类数量（`XSPJSL` / `STPJSL` / `GCXPJSL` / `KTPJSL` / `WPS` / `YPS` / `ZS`） |
| `counts.history` | 历史评教数量（`XSPJSL` / `GCXPJSL` / `KTPJSL` / `YPS`） |
| `counts.unread_feedback` | 未读反馈数（`NUM`） |
| `pending` / `history` | 待我评教 / 历史评教列表 |
| `failures` / `truncated` / `pagination_semantics` / `notes` | 失败分组、截断标记、分页语义说明、备注 |

**边界与未实测**：
- **票据保护**：授权地址及其查询参数值绝不进入输出；Go 侧还有一道守卫——回执里只要出现 `gid_=` / `sec_version_` / `service_url` / `serviceUrl` / `grantData` 就整体判 `evaluation_unverified`。
- 空结果只在服务端自己声明为空（`totalSize` 为 0）时才接受。
- 本次实测待评教与历史列表都是服务端声明的空表，**问卷行字段名未实测**（`missing_fields` 会如实列出应用代码里声明的全部字段）。
- 计数类字段的含义、`SFPG` / `SFWC` / `PJFS` 等枚举语义、分页语义均未实测。
- 页面上的「选择角色」不点击；实测单条授权时不需要点击即可读到数据。

状态取值：`ok`（退出码 0）、`partial`；以及 `login_required`、`login_pending`、`resume_required`、`evaluation_space_missing`、`evaluation_tab_ambiguous`、`portal_frame_missing`、`service_not_found`、`permission_denied`、`grant_unverified`、`grant_missing`、`grant_ambiguous`、`origin_unverified`、`app_forbidden`、`endpoint_missing`、`endpoint_not_allowed`、`request_rejected`、`request_failed`、`response_unverified`、`structure_unverified`、`term_unverified`、`no_current_term`、`fields_unverified`、`evaluation_unverified`、`browser_error`、`browser_timeout`。

## 教室查借与体育场馆（只读）

### `seu-cli classrooms`

```bash
seu-cli classrooms                                   # 校区 → 楼栋树
seu-cli classrooms --campus 四牌楼校区 --date 2026-12-07
seu-cli classrooms --campus 四牌楼校区 --building 教一 --seats 100
```

- 无 `--campus`：`scope: campus_tree`，返回 `campuses[{name, code, buildings[{name, code}]}]`。
- 有 `--campus`：`scope: classroom_occupancy`，返回每个教室的 `classroom_code` / `classroom_name` / `floor` / `seats` / `exam_seats` / `classroom_type` / `usage_status` / `outlets` / `allow_class_booking` / `allow_self_study` / `occupied` / `occupancy[{start, end, type, type_code}]`。
- `--date` 默认今天（Asia/Shanghai）；`--building`、`--seats` 需要先给 `--campus`。
- `--campus` / `--building` 接受名称或编码，**先精确匹配**（名称或编码，优先级不变）；无命中时按简称匹配——去掉「校区」这类后缀后的名字，按相等、前缀或包含命中，命中多条报 `campus_ambiguous` / `building_ambiguous` 并给 `candidates[{name, code}]`，绝不猜。
- `campus_not_found` / `building_not_found` 附 `available[{name, code}]`，错误自解释。
- 占用结果里 `campus` / `building` 是**解析出来的名称**，`campus_query` / `building_query` 保留查询值，`campus_match` / `building_match` 标明 `exact` 还是 `short`。
- 占用结果必须带 `campus_code`（以及给了 `--building` 时的 `building_code`），缺了就判 `classrooms_unverified`；`campus_match` 为 `exact` 时名称或编码必须真的等于查询值。

**边界与未实测**：
- 只输出占用日期、起止时间与占用类型；**占用事由、流程号、借用人、电话一律不输出**。
- 不提供时段筛选：服务端对 `startTime` + `endTime` 组合一律返回「查询失败」。
- 传多个日期时服务端只按一个日期返回占用，所以只查一天。
- `--seats` 实测是「上课座位数不小于该值」；座位数与分页上限未实测，接口不返回分页信息，按一次返回的全部行输出。
- `allowClassBooking` / `allowSelfStudy` / `usageStatus` 按接口原值输出，取值含义未实测。
- `bookingOrderList` 为 `null` 时按「当日无占用记录」处理，并在 `null_occupancy_rows` 里报出这样的行数。

### `seu-cli sports`

```bash
seu-cli sports                              # 我的预约
seu-cli sports --resources                  # 可预约场馆列表
seu-cli sports --resource 游泳馆 --date 2026-12-07   # 场馆时段
seu-cli sports --limit 20 --offset 20
```

- 默认：`scope: my_appointments`，返回 `appointments[{id, resource, resource_type, appointment_date, appointment_date_text, start, end, state, appointment_state, audit_status, appointment_category, need_sign_in, theme, person_times, sign_in_time}]` 与 `total_count`。
- `--resources`：`scope: resources`，返回 `resources[{id, name, type, capacity, department, campus, building, floor, available_number, state, reservable_status}]`。
- `--resource`（名称或 id）加 `--date`：`scope: resource_slots`，返回 `slots[{start, end, can_appointment_number, can_appointment_number_desc, can_appointment_number_desc_en}]`。
- `--resource` 匹配前两侧都做规范化（裁掉两端空白，内部连续空白折叠成一个空格）：服务端资源名可能自带前导空格（实测「 九龙湖游泳馆」），不规范化时裁剪过的输入永远匹配不上。回执里 `resource` 给服务端原名，`resource_query` 保留调用方的输入。
- `resource_not_found` 时附 `candidate_count` 与 `candidates[{name, id}]`（名称已去空格，最多 10 条），方便自行纠正；命中多条仍是 `resource_ambiguous` + `candidates`。

**边界与未实测**：
- **只读**：不预约、不取消、不签到。
- 预约人、手机号、邮箱、部门、流水号、事由一律不输出（请求里的字段选择集也裁掉了它们）。
- 状态类字段按接口原值输出，枚举含义未实测。
- 时段查询的 `date` 是 GraphQL `Date` 标量，实测只接受毫秒时间戳（ISO 字符串会被判为空），按所查日期的 UTC+8 正午发送；服务端取日期的口径未实测。
- 实测 5 个场馆在今天、明天、一周后与 2020-01-01 返回的时段与可约数量完全一致，所以输出的是**资源的时段定义与服务端给出的可约数量原值**，是否随日期变化未实测。
- 分页只实测过 `first=10`、`offset=0/10`，`totalCount` 与游标未实测。

## 财务处综合信息平台（报销与经费，只读）

```bash
seu-cli finance reimbursements
seu-cli finance projects
```

这两个命令读的是**财务处综合信息平台**（上海复翼，`caiwuchujf.seu.edu.cn`），和上面的缴费平台是两个系统。统一认证直接可进，不需要平台自带密码。

| 命令 | 返回内容 |
| --- | --- |
| `finance reimbursements` | 「报销单管理」的报销单列表：报销单号、业务大类、项目号、填写日期、摘要、总金额、状态、实际报销人、打印标识 |
| `finance projects` | 「经费负责人查询」的经费项目余额：项目代码、项目名称、负责人、年初数、本年收入/预算、本年支出、本年调整、项目余额、冻结数、可用余额、创建时间、操作 |
| `finance reimbursements --history` | 「历史报销单」：报销单号、项目号、申请日期、实际报销人、状态、备注、入账日期、财务凭证号、申请金额、业务大类 |
| `finance remuneration` | 「分批发放酬金查询」：预约单号、项目代码、项目名称、状态、酬金性质、发放金额、人员类型、财务凭证、拒绝原因、发放期数、已完成期数、停发原因 |

**边界**：只切换平台自己的菜单、只读表格。不点任何按钮、不填任何输入框、不发任何表单数据；报销、预约、审批、冲销、酬金申报都由本人在平台完成。脚本里有守卫测试断言写操作调用与按钮字样一个都不出现。

**如实标注的部分**：

- 页面上被隐藏的列（例如报销单的预约日期／预约时间／预约窗口／业务类型、经费的预算执行率／执行比例／备注）**不出值**，列在 `skipped_columns` 里；其余列照常输出。
- 合计行不是数据行。主表没有数据行时按「无数据行」判空（`empty_marker_kind: no_data_rows`），并等满 20 秒确认不是数据还没到；有行却全是空格子仍然报 `structure_unverified`。
- 金额单位、分页语义、状态列取值范围都未实测，按页面原值输出。
- **历史报销单与酬金**（`finance reimbursements --history`、`finance remuneration`）走的是平台自己的菜单：菜单项的地址不在属性里，脚本只解析出 `$.page.realOpenExternal(项目, 编号, 标签)` 的参数，**先体检这个函数的源码**——出现 `submit`/`save`/`delete`/`update`/`insert`/`upload`/`download`/`form` 任一字样就报 `menu_handler_unverified` 并列出标记，绝不调用；体检通过才调用一次（跳过会 POST 用户上下文的包装函数），然后只在发起菜单的那个 frame 子树里找唯一可见的 jqGrid 读表。这两个命令每次用独立的新空间，跑完即收。
- 这两个页面的表头未实测，字段按列序生成（`col_<列序>` + `columns_source: page_headers_unverified`）；整张表在未激活页签里导致可见性判不准时，照原样输出并标 `columns_visibility: unverified`。
- 经费页需要先点「查询」才出数据的情况无法在只读边界内验证；当前账号实测为「无经费项目」。

状态取值：`ok`（退出码 0）、`no_records`，以及失败时的 `login_required`、`menu_function_missing`、`menu_switch_failed`、`menu_item_not_found`、`menu_item_ambiguous`、`menu_target_unverified`、`frame_unreadable`、`frame_not_loaded`、`table_not_found`、`columns_unverified`、`structure_unverified`（含 `cell_count_mismatch`、`empty_without_marker`、`frozen_columns_unverified`、`ambiguous_header_sets`、`ambiguous_body_tables` 等原因）、`unverified`、`reimburse_space_missing`、`reimburse_tab_ambiguous`、`browser_error`、`browser_timeout`。

## 公开通知与讲座

`notices` 读的是学校各部门的**公开**列表页，不需要校园登录，也不碰门户会话：教务、研究生院、学院、总务、保卫、图书馆等通知和讲座预告都在这里。

```bash
seu-cli notices sources                     # 已登记的通知源和分类
seu-cli notices fetch --category 讲座        # 实时抓取，不写本地状态
seu-cli notices digest --days 7             # 按分类和来源汇总本周通知
seu-cli notices sync                        # 抓取并更新本地状态，报告新增条目
seu-cli notices list --days 30              # 读本地已同步的通知，不联网
```

- 分类词表固定为：讲座、教务、研究生、学生、就业、图书、后勤、保卫、财务、国际、学院、学校、其他。
- `--source` 可重复或用逗号分隔；`--category`、`--keyword`、`--since`、`--days`、`--limit` 可组合。`--since` 与 `--days` 只能用其中一个，日期按上海时间计算。
- `fetch`、`sync`、`digest` 会联网；`list` 和 `digest --stored` 只读本地状态。`sync` 只写本机状态文件，不提交任何业务表单。
- 状态文件默认在 `~/.seu-cli/notices.json`，目录与文件都只对本人可读，可用 `--state-dir` 或环境变量 `SEU_CLI_STATE_DIR` 改位置。通知里可能带学号、金额等信息，默认不外发。
- `digest` 默认看最近 7 天（含当天）；看本周讲座用 `seu-cli notices digest --category 讲座`。
- 结果里的 `sources` 给出每个源本次的状态：`ok`、`http_error`、`network_error`、`timeout`、`parse_empty`、`campus_only`、`bad_source`。`campus_only` 表示栏目只对校内地址开放（校外访问拿到的是一张提示页），连上校园网或 VPN 再抓即可，不需要改通知源；只在**抽不到任何条目**时才按这句话判定，所以列表页里碰巧出现同一句话时条目照常返回。`http_error` 的 `message` 会带上错误页标题（例如 `HTTP 421（升级维护中）`）；标题是远端文本，不会改变错误的分类。`parse_empty` 表示页面结构变了或内容由脚本渲染，**不是**「今天没有通知」；`state` 为 `partial` 时部分源失败，`errors` 列出失败源。
- 通知源登记在包内的 `internal/notice/sources/*.json`。想在本机加源而不重新编译，把自己的 JSON 放到一个目录，用 `--sources-dir <目录>` 读取；格式与内置文件一致。除 `id`、`name`、`category`、`url`、`evidence`、`note` 外，可用 `site`、`tags`、`pages` + `page_template`（含 `{n}`，n 从 2 开始）、`href_pattern`（只保留匹配的详情链接）、`max_items`（单源最多保留的最新条数）、`allow_hosts`（放行 `seu.edu.cn` 之外的详情域名，例如学院讲座只发在微信公众号）、`encoding`。
- 列表由接口返回、页面本身没有条目的站点（就业办、大型仪器平台）用 JSON 源：`"format": "json"` 加 `items_path`（点号路径，如 `object.newsPage.list`）、`title_field`、`date_field`，链接用 `url_field` 或 `url_template`（含 `{id}`，配合 `id_field`）；接口只接受 POST 时再加 `"method": "POST"` 和 `form`。
- 输出按文章身份跨源去重：同一篇通知挂在多个栏目时只保留一条，其余来源记在条目的 `also_in` 里。
- `sources` 里每个源还会给出 `undated_dropped`（有标题但没日期）、`title_rejected`（标题长度不合规或形如电话、邮箱）和 `future_dropped`（日期落在未来）三个计数，用来区分「真的没通知」和「解析没抓到」。
- 只登记实测能抓到的公开页面。抓取频率保持克制，不绕验证码，不抓需要登录的内容。

## 登录与会话

需要认证的命令（余额、消费、课表、报修等）复用浏览器里的校园统一认证会话。登录现在有专门的命令：

| 命令 | 作用 | 副作用 |
| --- | --- | --- |
| `seu-cli login` | 打开统一认证登录页，由你自己完成登录（不填字段、不提交表单），停在登录页就把空间交给你 | 打开或复用任务空间 |
| `seu-cli login --auto` | 用 macOS 钥匙串里的凭据自动登录 | 同上 |
| `seu-cli session` | 只读检查当前会话是否可用，不新建、不接管、不提交 | 无 |
| `seu-cli logout` | 收掉登录任务空间；归你所有的空间要 `--force` | 结束任务空间 |

- `--space <编号>` 指定已有空间；`--resume` 表示你已在那个空间里完成登录、让命令接管它。
- 自动登录的凭据来自钥匙串，条目名默认 `seu-sso`，可用 `--service` 或环境变量 `SEU_KEYCHAIN_SERVICE` 改。准备凭据在本机终端执行（`-w` 放最后，提示输入时不回显，口令不经过对话）：

  ```bash
  security add-generic-password -U -s seu-sso -a '你的一卡通号' -w
  ```

- 自动登录的风控保护：只提交一次；返回「用户名或密码错误」时不重试（`bad_credentials`）；页面出现验证码就先停下（`captcha_required`），不读钥匙串、不填表，把空间交给你；已有可用会话时完全不碰钥匙串。口令只在页面里填写，不进标准输出、命令行参数或日志。
- `doctor` 多报一项 `campus_session`（只读，不影响退出码）：`ok` 可用、`login_required` 需要登录、`no_space` 没有可复用的空间、`login_pending` 空间已交回给你、`space_user_owned` 空间归你所有。

### 任务空间状态机

| 匹配到的空间 | 本次请求 | 动作 | 结果 |
| --- | --- | --- | --- |
| 没有 | 未指定编号或按名字找不到 | 新建 | 继续执行 |
| 编号命中但名字不是本命令的 | — | 报错 | `space_missing`（报修是 `wrong_space`） |
| 归 agent 所有 | — | 复用 | 继续执行 |
| 已交回给用户 | 无 `--resume` | 停手 | `login_pending` |
| 已交回给用户 | `--resume` | 接管 | 继续执行 |
| 归用户所有 | 无 `--resume` | 停手 | `resume_required` |
| 归用户所有 | `--resume` | 认领 | 继续执行 |

### 登录判定与时限

判定集中在 `internal/cli/browser/campus.js`，业务脚本不再自己判断：

- 认证域（auth、newids、ids）上出现可见密码框，立刻判「需要登录」。
- 认证域上只有非密码输入框（验证码、搜索框），或本校页面上出现密码框（页内二次认证弹窗），先按「可能还在中转」等地址停住再下结论。
- 校外网络下学校会把门户、办事大厅等请求引到 VPN 网关（`vpn.seu.edu.cn`）。网关页没有登录表单，已连 VPN 时会自己跳回目标页，所以同样先等地址停住；停住不动就报 `login_required`，并带 `reason: vpn_gateway` 和 `hint`。`session` 与 `doctor` 的 `campus_session` 也按这条判断，不会把网关页当成可用会话。
- 隐藏域、未渲染的输入框不算输入框；同源 iframe 里的表单会被读到；裸域 `seu.edu.cn` 算本校；ticket 出现在查询串、hash 或路径段都算中转。
- 三个时限可用环境变量覆盖（毫秒，缺省 15000 / 3000 / 100）：`SEU_CLI_SIGNON_TIMEOUT`（单点登录跳转最长等待）、`SEU_CLI_SIGNON_SETTLE`（地址停住多久才算停住）、`SEU_CLI_SIGNON_POLL`（轮询间隔）。慢网或慢机器上可以放宽，脏值会被忽略并回落缺省值。

### 常见状态

| state | 含义 | 处理 |
| --- | --- | --- |
| `login_required` | 停在登录页 | 在已打开的空间里完成登录，再带 `--space <编号> --resume` 重跑原命令；或先跑 `seu-cli login` |
| `login_required` 且 `reason` 为 `vpn_gateway` | 当前网络被引到学校 VPN 网关，统一认证登录解决不了 | 先连上校园网或学校 VPN，再带 `--space <编号> --resume` 重跑原命令 |
| `login_pending` | 空间已交回给你，等你登录 | 登录后带 `--resume` 继续 |
| `resume_required` | 空间归你所有 | 确认后带 `--resume` 接管 |
| `credential_missing`、`credential_unreadable` | 钥匙串里没有或读不到凭据 | 按上面的命令写入或更新凭据 |
| `captcha_required` | 门户要求验证码 | 自动登录停下，手动在那个空间里完成 |
| `bad_credentials` | 用户名或密码错误 | 更新钥匙串凭据；不会自动重试 |
| `browser_timeout` | 等待超时 | 结果里带 `timeout_ms`；本次新建的空间会被自动收掉 |

登录链路的发版前检查见 [docs/login-smoke.md](docs/login-smoke.md)。

## Agent 调用

```bash
seu-cli schema
seu-cli schema spending
seu-cli list 校园卡
seu-cli catalog --area academic
seu-cli catalog 研修间
seu-cli schema notices fetch
```

- `schema` 提供参数、登录要求和操作影响。用具体命令路径可查看完整参数。
- `list` 是 `services` 的别名。实时结果中的 `cli_available` 表示已有可调用的命令，`catalogued` 表示已读取工作台入口。静态结果带 `note` 说明它只是服务登记；`catalog_unavailable` 带 `scope` / `reason` / `requires` / `fallback` / `retryable`，可据此降级到静态目录。
- `catalog` 是包内的服务盘点，支持 `academic`、`library`、`administration`、`identity` 四个领域。记录中的 `cli_read` 表示已有只读命令，`form_seen` 表示已查看表单，`entry_seen` 表示已确认入口。查询范围和办理条件见 `read`、`prepare` 和 `confirmation`。

业务命令向标准输出写入一个 JSON 对象。退出码 `0` 表示成功，`1` 表示业务操作失败或尚未完成，`2` 表示参数用法错误。参数错误的诊断写入标准错误。调用方可结合结果的 `state` 判断是否需要补充登录或处理其他业务状态。

超时也返回 JSON：`state` 为 `browser_timeout`，`timeout_ms` 是本次等待的时长，退出码 `1`。本次新建的任务空间会被自动收掉；如果你用 `--space` 指定了已有空间，它会原样保留，可以稍后重试。

## 本地构建

Go 和 Cobra 管理命令与参数，`internal/cli/browser` 中的脚本在浏览器执行校园业务流程，`native/campus.swift` 读取数智东南客户端。

构建需要 macOS、Go 1.23 或更新版本和 Apple Command Line Tools。

```bash
npm test
npm run pack:release
```

产物写入 `dist/anbc_17-seu-cli-<版本>.tgz`。同一份包包含 Apple Silicon 和 Intel 的两个命令，由 npm 启动器按本机架构选择。

提交样例时使用虚构数据。个人账单、报修附件和浏览器诊断文件可保存在 Git 忽略的 `exports/` 或 `local/` 内。
