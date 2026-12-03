# seu-cli

面向 macOS 的东南大学校园服务命令行工具。支持查询网费、校园卡消费、报修进度、研究生课表和考试、当前借阅、研修间及个人申请。命令以 JSON 输出，适合脚本和 Agent 调用。

## 安装

用 Node.js 18 或更新版本，在 macOS 上安装已构建的 npm 包。包内包含 Apple Silicon 和 Intel 的程序，安装后提供 `seu-cli` 和 `seu-campus` 两条命令。

```bash
npm install -g ./dist/seu-cli-0.6.0.tgz
seu-cli --version
```

可重新安装更新版本的 npm 包以升级，用 `npm uninstall -g seu-cli` 卸载。已有旧版命令的用户可用 `npm exec --package=./dist/seu-cli-0.6.0.tgz -- seu-cli --version` 先试用，再切换安装方式。

实时网页业务使用 Ego Lite 的 `ego-browser`。实时工作台读取使用包内的 Swift 辅助程序，需要数智东南客户端和 macOS 辅助功能权限。

## 使用

| 命令 | 用途 |
| --- | --- |
| `seu-cli schema` | 列出命令及其登录要求和操作影响 |
| `seu-cli schema spending` | 以 JSON 查看参数、类型、默认值及用法 |
| `seu-cli doctor` | 检查浏览器依赖和数智东南客户端状态 |
| `seu-cli list` | 列出已经接入的服务和命令 |
| `seu-cli list --live` | 读取数智东南当前工作台，打开「全部应用」可查看完整目录 |
| `seu-cli list 校园卡` | 查看校园卡的入口和可用命令 |
| `seu-cli catalog --area academic` | 查看已盘点的校园服务、入口、验证范围和办理条件 |
| `seu-cli catalog 研修间` | 查找特定服务的入口、证据和可用命令 |
| `seu-cli portal apps 课表` | 按应用名称查询当前账号能看到的门户入口 |
| `seu-cli portal tasks` | 读取「我的待办」首批事项 |
| `seu-cli portal tasks --view applications` | 读取「我的申请」首批事项的名称、来源和时间 |
| `seu-cli portal application '事项名称' --source '来源'` | 读取首批列表中唯一匹配的 InfoPlus 申请状态 |
| `seu-cli academic timetable` | 读取研究生本人当前课表 |
| `seu-cli academic exams` | 读取研究生本人当前学期考试信息 |
| `seu-cli library loans` | 查询「我的图书馆」当前借阅 |
| `seu-cli library rooms --campus 九龙湖校区` | 查看图书馆空间预约的校区区域列表 |
| `seu-cli library rooms --area 三楼中厅西侧 --date 2026-12-04` | 查看指定区域和日期的房间占用时段 |
| `seu-cli campus calendar` | 查询当前学年公开校历及附件 |
| `seu-cli campus calendar --year 2025-2026` | 查询指定学年公开校历 |
| `seu-cli campus shuttle` | 查看东南大学接驳车实时入口和公告来源 |
| `seu-cli balance` | 查询网费与校园卡余额 |
| `seu-cli balance network` | 只查询网费余额 |
| `seu-cli network summary` | 查询网费余额、已用流量及计费方式 |
| `seu-cli network bills` | 读取校园网当前选择年份的账单页面 |
| `seu-cli network topups` | 读取校园网当前日期范围的充值明细页面 |
| `seu-cli spending --days 7` | 查询校园卡逐笔流水，按天和商户汇总 |
| `seu-cli spending --from 2026-01-01 --to 2026-01-31` | 汇总指定起止日期的校园卡消费 |
| `seu-cli repair schema` | 查看报修表单字段 |
| `seu-cli repair open` | 在浏览器打开报修表单 |
| `seu-cli repair history --status 办理中` | 查询「我的诉求」中指定状态的首批记录 |
| `seu-cli repair history --status 已评价 --page 2` | 查询指定状态的第 2 批记录 |
| `seu-cli repair detail CODE --status 已评价 --page 2` | 读取指定批次内的工单详情和办理时间线 |
| `seu-cli repair prepare --help` | 查看填写报修草稿所需的参数 |

`list` 是 `services` 的别名。实时目录中的 `cli_available` 表示已有可调用的命令，`catalogued` 表示工作台已发现该入口。用 `schema` 查询具体命令的参数、登录要求和操作影响。

`catalog` 是随包附带的服务盘点，支持 `academic`、`library`、`administration`、`identity` 四个领域。每项记录服务入口与已验证的范围。证据值 `cli_read` 表示已有只读命令，`form_seen` 表示已进入表单，`entry_seen` 表示账号可见入口。部分业务需独立认证或角色授权，细节见条目的 `read`、`prepare` 和 `confirmation`。

课表和考试读取学校当前学期页面上可见的记录。查询图书研修间时，可先列出区域，再传入能唯一匹配的区域前缀和日期。房间结果的 `segments` 是网页标记的占用或关闭时段，`unoccupied` 是能够核验的其余时间。预约资格与实时余量以图书馆系统为准。查询申请详情时，`事项名称` 和 `来源` 使用「我的申请」列表中显示的值。

消费统计按上海时间计算自然日，默认包含当天及之前六天。指定日期时，`--from` 和 `--to` 要一起传入，统计包含起止两天。每次查询请选择指定日期或 `--days`。餐饮支出按账单中的商户名称识别。

校园网账单和充值明细读取网页当前显示的记录范围。报修记录默认查「待受理」，也可通过 `--status` 查询「办理中」「待评价」「已评价」「已取消」。`--page` 默认是 1。查询详情时，将 `CODE` 替换为列表中的 `code`，并传入工单所在的状态和页码。

`portal apps` 返回信息门户应用中心当前可见的一批服务名称，省略关键词可查看初始列表。校历查询无需登录。实时接驳车班次和预计到站时间可在数智东南的「云游东南 → 接驳车」查阅。

需要登录的浏览器命令复用已有的校园登录会话。返回 `login_required` 时，可在打开的浏览器空间完成登录，再用原命令加 `--space` 和 `--resume` 继续。空间编号是结果 `space` 字段中的正整数。运行 `doctor` 可检查本机依赖和桌面客户端状态。

## 命令约定

业务命令向标准输出写入一个 JSON 对象。调用方先看退出码，`0` 表示当前命令成功，`1` 表示业务操作失败或未完成。参数解析失败时退出码为 `2`，诊断写入标准错误。结果中的 `state` 可提供更具体的状态，例如 `login_required`。

用 `seu-cli schema repair prepare` 查看报修填写的参数和影响。用 `seu-cli repair draft` 预览报修内容，再调用 `repair prepare` 填写在线表单。

## 维护

Go 和 Cobra 管理命令与参数，`internal/cli/browser` 中的脚本在浏览器执行校园业务流程，`native/campus.swift` 读取数智东南客户端。每轮扩展一个可验证的用户场景，同时补充帮助、参数查询和使用示例。

在 macOS 上安装 Go 1.23 或更新版本及 Apple Command Line Tools，即可测试和构建 npm 包。每个架构的两个可执行文件会编译到同一个 npm 包中。

```bash
npm test
npm run pack:release
```

个人账单、报修附件和浏览器诊断文件可保存在 Git 忽略的 `exports/` 或 `local/` 内。提交样例时使用虚构数据。
