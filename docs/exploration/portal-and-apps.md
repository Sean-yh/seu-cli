# 门户授权与应用启动

跨系统结论。核对时间：2026-12-08。

## 深链打不开，必须走门户授权

eHall 系应用**不能直接打开深链**。

- 本项目实测（`evaluation`）：直接打开 `pjxt.seu.edu.cn` 的应用深链，EMAP 直接返回 403 页面。
- 外部项目实测（2026-10-23，见 `ehall-undergrad-apps.md`）：`ehall.seu.edu.cn/jwapp/sys/wdkb/*default/index.do` 返回 403，加 `t_s` / `EMAP_LANG` / `THEME` 仍然 403。

因此本项目 `evaluation` 的入口流程是：

1. 打开门户应用中心 `https://i.seu.edu.cn/`，在**同源 iframe** 里找到含「本科评教」的 frame。
2. 从应用中心自己的前端数据里取该应用的 `serviceWid`，`permission` 必须是 `"true"`（否则 `permission_denied`）。
3. 调门户自己的**只读**授权查询 `shell.serviceShow({ params: { serviceId, isMobile: 0 } })`。
4. `grantData` **恰好一条**才用它的 `serviceUrl` 打开应用；0 条报 `grant_missing`，多于 1 条报 `grant_ambiguous`（只列 `modelName`）。

对应代码：`internal/cli/browser/evaluation.js`。

## 不碰的门户接口

门户的埋点与收藏类**写**接口一律不调，也不点击应用磁贴：

`visitService` / `collectService` / `serviceCollect` / `checkServiceHealth` / `openService`

## 票据保护

- 授权地址及其查询参数值**绝不进入输出**。
- Go 侧还有一道守卫：回执里只要出现 `gid_=` / `sec_version_` / `service_url` / `serviceUrl` / `grantData`，整体判 `evaluation_unverified`。

## 外部结论（未在本项目实测）

以下来自外部项目 2026-10-23 的勘察记录，本项目没有复验：

- 门户 `i.seu.edu.cn` 的 ServiceShow 每次都会换发新的 `gid_`；`gid_` 在同一登录会话内可复用于多个应用，但会过期。
- eHall 会话较短，`i.seu.edu.cn` 的 SSO 会话更稳定；因此以 i.seu 的 ServiceShow 作为应用启动入口。
- eHall 有**两套互不通用的会话**：
  - 应用会话（任意 `/jwapp/.../*.do` 请求里的 Cookie，含 `GS_SESSIONID`、`JSESSIONID`）能访问课表、成绩、考试等应用接口；
  - 门户会话（`ehall.seu.edu.cn/new/index.html` 的 `userDesktopInfo.json` 请求里的 Cookie，含 `asessionid`）能访问应用目录与用户信息。
  - 门户 Cookie 调 `.do` 接口返回 401；应用 Cookie 调 `getUserCategoryAppList.json` 返回 `hasLogin:false`。
- 纯 HTTP 取数时用 `redirect: 'manual'`，出现 3xx / 401 即判会话失效。

本项目目前所有网页业务都在浏览器页面上下文里发请求、用页面自己的会话，不自己组装 Cookie，所以上面这套 Cookie 结论**暂时用不上**；如果以后要做纯 HTTP 后端，先复验这几点。

## 登录判定落点

认证域、密码框、ticket、地址停住的判定集中在 `internal/cli/browser/campus.js`，业务脚本不自己判断。规则与三个可覆盖时限见 `skill/seu-cli/references/login.md`。
