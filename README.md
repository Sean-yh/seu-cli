# seu-cli

用 `seu-cli` 在 Mac 终端查东南大学的校园卡余额、消费明细、网费和报修进度，也能让 Agent 代查。命令通过 JSON 返回结果，适合脚本调用。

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

下载 `anbc_17-seu-cli-0.7.0.tgz`，在下载目录运行以下命令。[GitHub Release v0.7.0](https://github.com/xiaoan17/seu-cli/releases/tag/v0.7.0)

```bash
npm install -g ./anbc_17-seu-cli-0.7.0.tgz
```

同时下载校验文件后，可运行 `shasum -a 256 -c anbc_17-seu-cli-0.7.0.tgz.sha256` 核对安装包。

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

需要认证的命令会复用已有会话。若返回 `login_required`，在打开的浏览器空间完成登录，再用原命令加 `--space <编号> --resume` 继续。编号取自结果的 `space` 字段。

实时工作台读取使用包内的 `seu-campus`，需要数智东南客户端和 macOS 辅助功能权限。在客户端打开「工作台 → 全部应用」并清空搜索框后，运行 `seu-cli list --live`。

## 校园服务

| 场景 | 命令 | 返回内容 |
| --- | --- | --- |
| 校园卡和网费 | `seu-cli balance` | 校园卡和网费余额。加 `network` 只查询网费余额 |
| 校园卡消费 | `seu-cli spending --days 7` | 逐笔流水，按天和商户汇总 |
| 校园网 | `seu-cli network summary` | 网费余额、已用流量、计费方式 |
| 校园网账务 | `seu-cli network bills`、`seu-cli network topups` | 校园网门户当前显示的月账单和充值明细 |
| 报修 | `seu-cli repair history --status 办理中` | 「我的诉求」中指定状态的报修记录 |
| 研究生课表和考试 | `seu-cli academic timetable`、`seu-cli academic exams` | 当前学期本人可见的课表和考试信息 |
| 图书借阅 | `seu-cli library loans` | 当前在借记录 |
| 研修间 | `seu-cli library rooms --campus 九龙湖校区` | 可查询的区域，按区域和日期可查房间占用时段 |
| 门户应用 | `seu-cli portal apps 课表` | 当前账号可见的匹配入口，省略关键词可查看初始列表 |
| 待办和申请 | `seu-cli portal tasks`、`seu-cli portal tasks --view applications` | 「我的待办」或「我的申请」首批事项 |
| 申请进度 | `seu-cli portal application '事项名称' --source '来源'` | 首批列表中唯一匹配的本人 InfoPlus 申请状态 |
| 校历 | `seu-cli campus calendar` | 当前学年公开校历及附件，用 `--year` 指定学年 |
| 接驳车 | `seu-cli campus shuttle` | 官方公告和实时班次入口 |
| 公开通知与讲座 | `seu-cli notices digest --category 讲座` | 全校各部门与学院的公开通知、讲座预告，按分类汇总 |

消费统计按上海时间计算自然日，默认包含当天及之前六天。指定起止日期时，`--from` 和 `--to` 须一起传入，统计包含起止两天。指定区间与 `--days` 择一使用。餐饮支出按商户名称识别。

```bash
seu-cli spending --from 2026-01-01 --to 2026-01-31
seu-cli library rooms --campus 九龙湖校区 --area 三楼中厅西侧 --date 2026-12-04
```

研修间的 `segments` 是页面标记的占用或关闭时段，`unoccupied` 是可核验的空闲时段。预约资格和实时余量以图书馆系统为准。查询申请详情时，请使用「我的申请」列表显示的事项名称和来源。实时接驳车班次和预计到站时间可在数智东南「云游东南 → 接驳车」查看。

### 报修记录与填表

```bash
seu-cli repair history --status 已评价 --page 2
seu-cli repair detail CODE --status 已评价 --page 2
seu-cli repair schema
seu-cli schema repair prepare
```

报修列表默认查「待受理」的第 1 页。也支持「办理中」「待评价」「已评价」「已取消」。查询详情时，将 `CODE` 替换为列表中的 `code`，并沿用该列表的状态和页码。

`seu-cli repair open` 可打开报修表单。用 `seu-cli repair draft` 预览草稿，再用 `seu-cli repair prepare` 填写在线表单。核对信息和提交在服务页面完成。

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
- 结果里的 `sources` 给出每个源本次的状态：`ok`、`http_error`、`network_error`、`timeout`、`parse_empty`、`bad_source`。`parse_empty` 表示页面结构变了或内容由脚本渲染，**不是**「今天没有通知」；`state` 为 `partial` 时部分源失败，`errors` 列出失败源。
- 通知源登记在包内的 `internal/notice/sources/*.json`。想在本机加源而不重新编译，把自己的 JSON 放到一个目录，用 `--sources-dir <目录>` 读取；格式与内置文件一致。除 `id`、`name`、`category`、`url`、`evidence`、`note` 外，可用 `site`、`tags`、`pages` + `page_template`（含 `{n}`，n 从 2 开始）、`href_pattern`（只保留匹配的详情链接）、`max_items`（单源最多保留的最新条数）、`allow_hosts`（放行 `seu.edu.cn` 之外的详情域名，例如学院讲座只发在微信公众号）、`encoding`。
- 列表由接口返回、页面本身没有条目的站点（就业办、大型仪器平台）用 JSON 源：`"format": "json"` 加 `items_path`（点号路径，如 `object.newsPage.list`）、`title_field`、`date_field`，链接用 `url_field` 或 `url_template`（含 `{id}`，配合 `id_field`）；接口只接受 POST 时再加 `"method": "POST"` 和 `form`。
- 输出按文章身份跨源去重：同一篇通知挂在多个栏目时只保留一条，其余来源记在条目的 `also_in` 里。
- `sources` 里每个源还会给出 `undated_dropped`（有标题但没日期）、`title_rejected`（标题长度不合规或形如电话、邮箱）和 `future_dropped`（日期落在未来）三个计数，用来区分「真的没通知」和「解析没抓到」。
- 只登记实测能抓到的公开页面。抓取频率保持克制，不绕验证码，不抓需要登录的内容。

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
- `list` 是 `services` 的别名。实时结果中的 `cli_available` 表示已有可调用的命令，`catalogued` 表示已读取工作台入口。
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
