# 系统地图

本项目已接入系统的入口与取数方式。**接口参数、请求体、字段映射与实测口径见对应脚本的头部注释**，这里只做索引。

核对时间：2026-12-08，对照 `internal/cli/browser/*.js` 与 `internal/cli/*.go` 的常量与注释。

## 认证与门户

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 统一身份认证 | `auth.seu.edu.cn`、`newids.seu.edu.cn`、`ids.seu.edu.cn` | 登录判定（密码框、ticket、地址停住） | `browser/campus.js`、`browser/login.js` |
| 门户应用中心 | `https://i.seu.edu.cn/index.html`（frame：`/SYS_TEMPLATE_DESIGN/pc/index.html`） | DOM（`.nav__title`、`.city_list`） | `browser/portal.js` |
| 门户授权 | 应用中心同源 iframe 内的 `shell.serviceShow` | 页面内只读调用 | `browser/evaluation.js` |

## eHall（研究生）

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 研究生考试 | `ehall.seu.edu.cn/gsapp/sys/wdksapp/*default/index.do` | 页面内接口 `/gsapp/sys/wdksapp/modules/ksxxck/getWdksxx.do` + DOM | `browser/academic.js` |
| 研究生课表 | `ehall.seu.edu.cn/gsapp/sys/kbcxappseu/*default/index.do` | 页面内接口 `/gsapp/sys/kbcxappseu/modules/xskcb/xswsckbkc.do` + DOM | `browser/academic.js` |
| 研究生成绩 | `ehall.seu.edu.cn/gsapp/sys/wdcjappseu/*default/index.do` | 纯 DOM（`table#xwkTable` / `#xxkTable` / `#bxkTable` / `#bkcjTable`） | `browser/grades.js` |
| 研究生证明类型 | `ehall.seu.edu.cn/gsapp/sys/wdzmdysqapp/*default/index.do` | 打开类型选择弹窗及下拉框，读取证明类型列表的 DOM | `browser/certificate_types.js` |

空状态与有记录都要求本页同源接口有 2xx 响应，避免把「还没加载出来」当成「没有数据」。

## 校园卡与校园网

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 校园网自助 | `selfservice.seu.edu.cn/Self/dashboard` | DOM（`dl > dd`、`label`、`.fixed-table-loading`） | `browser/balances.js`、`browser/network.js` |
| 校园卡 | `vcard-app.seu.edu.cn/campus-card-pc/campusCard` | DOM | `browser/balances.js` |
| 校园卡流水 | `vcard-app.seu.edu.cn/campus-card-pc/billing` | DOM + 页面内请求计数（`performance.getEntriesByType("resource")`）与 loading mask 判定 | `browser/spending.js` |
| 校园卡充值 | `vcard-app.seu.edu.cn/plat/shouyeUser` 的「充值」→ 建行 H5 `app.xiaoyuan.ccb.com/.../index*.html#/cardrecharge` | DOM（`.item-border`、`input[placeholder="请输入金额"]`）；未登录时走「全部应用 → 请登录 → 登录」 | `browser/recharge.js` |

充值页实测（2026-12-08）：余额、单笔限额 2000 元、五种支付方式均可从 DOM 读到；微信/支付宝走 `YXNT11`/`YXNT13` 跳 App 的小程序支付，桌面浏览器会弹系统「要打开微信」弹窗（自动化环境里被吞掉，表现为 `ERR_UNKNOWN_URL_SCHEME`），要本人确认；银行卡圈存 `DZ0316` 对当时绑定的建行卡返回 `60050 不支持的银行卡`。

## 报修与个人中心

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 报修 | `jsjb.seu.edu.cn/h5/`（`pages/my/My`、`pages/repair/repairRecord/RepairRecord`、`repairDetail/RepairDetail`、`addRepair/AddRepair`） | 页面内接口 `/api/v1/workorder/woInfo/woInfos/my/page`、`/api/v1/workorder/woReply/woReplys/woInfo/` + DOM（`.u-tab-item`、`.recordBox .recordList`） | `browser/repair_history.js`、`browser/repair.js` |
| 待办 / 申请 | `todo.seu.edu.cn/h5/pages/my/TodoList` | DOM（`.pc-tab-item`、`.list-wrapper > .card`） | `browser/portal_tasks.js` |
| 申请详情 | `infoplus.seu.edu.cn` | DOM | `browser/portal_tasks.js` |
| 电子印章 | `eseal.seu.edu.cn` | DOM | `browser/portal_tasks.js` |

## 图书馆

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 借阅 | `libopac.seu.edu.cn`：`/opac/search_adv.php` → `/reader/redr_info.php` → `/reader/book_lst.php` | 页面内请求 + DOM | `browser/library.js` |
| 研修间 | `libic.seu.edu.cn`（`/ic-web/reserve`） | DOM（Element UI 菜单 `li.menu-title > .el-submenu__title`、`li.el-menu-item`） | `browser/library.js` |

## 教务与学工

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 教室查借 | `its.seu.edu.cn/its/crb/front/` | 页面内 fetch：`POST /its/crb/back/api/building/booking/tree`、`POST /its/crb/back/api/booking/classroom/list` | `browser/classrooms.js` |
| 体育场馆 | `dndxyyg.seu.edu.cn`（`/yy-sys`） | 页面内 GraphQL `POST /bus/graphql/apps_yy_sys` | `browser/sports.js` |
| 第二课堂 | `dekt.seu.edu.cn/zhtw/` | 页面内 fetch：`POST /zhtw/ctx`、`GET /zhtw/index/loadXywhhd`、`GET /zhtw/zyz/{hdzx,wdhd,zyzck}/ajaxList` | `browser/activities.js` |
| 本科评教 | `pjxt.seu.edu.cn/pjfwapp/sys/wspjyyapp/*default/index.do`（模块 `/pjfwapp/sys/wspjyyapp/modules/xspj`） | 页面内 `cx*.do` 系列接口 | `browser/evaluation.js` |

## 财务

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 缴费平台 | `caiwuchu.seu.edu.cn`（`/payment`） | 页面内 fetch，白名单查询接口，`Authorization: Bearer`（token 取自 localStorage `user-store`） | `browser/finance.js` |
| 综合信息平台 | `caiwuchujf.seu.edu.cn/WFManager/home2.jsp`（`WF_CWBS` / `WF_YB6` / `YBX` 的 `main2.jsp`） | 菜单切换 + DOM 读 jqGrid | `browser/reimburse.js` |

## 公开信息（不需要登录）

| 系统 | 入口 | 取数方式 | 脚本 |
| --- | --- | --- | --- |
| 校历 | `jwc.seu.edu.cn/xl/list.htm` | 公开页面 | `browser/campus_info.js` |
| 通知与讲座 | 各部门公开列表页，登记在 `internal/notice/sources/*.json` | Go 侧 HTTP 抓取（HTML 与 JSON 源） | `internal/notice/` |
| 数智东南工作台 | 桌面客户端 | macOS 辅助功能读取 | `native/campus.swift` |

## 通用约定

- 网页业务的请求都在**页面上下文里发**（`fetch` + `credentials: "include"`），用页面自己的会话；不自己登录、不读任何凭据。
- 每个业务命令自建一个命名任务空间，跑完即收；登录空间由 `campus.js` 的状态机单独管理。
- 只读边界由测试守卫：`internal/cli/*_test.go` 断言脚本里不出现写操作与敏感字段。
