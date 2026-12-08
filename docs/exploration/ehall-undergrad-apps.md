# eHall 本科应用端点（外部勘察记录）

> **来源**：用户提供的另一个 `seu-cli` 项目（YunfanGoForIt/seu-cli/seu-cli）的 `docs/exploration.md`，勘察日期 2026-10-23，环境为 Chrome + 浏览器扩展 + 用户本人已登录会话。
> **状态**：**未在本项目实测**。本项目的研究生命令走 `/gsapp/sys/...`（见 `systems.md`），与这里的 `/jwapp/sys/...` 不是同一批应用；「本科 / 研究生」是按路径前缀 `jwapp` / `gsapp` 判断的，未向学校核实。
> 用途：字段名与坑可作交叉校验；不要直接照抄成实现。

## 入口与登录

| 用途 | URL |
| --- | --- |
| 统一身份认证 | `https://auth.seu.edu.cn/dist/#/dist/main/login` |
| 信息门户 / 应用中心 | `https://i.seu.edu.cn/default/index.html#/` |
| 网上办事大厅 | `https://ehall.seu.edu.cn/new/index.html` |

- `my.seu.edu.cn` 会 302 到 `auth.seu.edu.cn`。
- 登录态检查：`GET https://i.seu.edu.cn/getLoginUser?_=<ts>`，返回 `{errcode:"0", data:{userName,userAccount,categoryName,deptName}}`。

## 应用启动方式

```text
https://i.seu.edu.cn/default/index.html#/ServiceShow?isMobile=0&wid=<serviceWid>
        -> 302 / 前端跳转
https://ehall.seu.edu.cn/jwapp/sys/<app>/*default/index.do?gid_=...&amp_sec_version_=1&EMAP_LANG=zh&THEME=
```

深链 `/jwapp/sys/<app>/*default/index.do` 直接打开会 403（见 `portal-and-apps.md`）。

## 我的课表（wdkb）

- serviceWid：`831556292223983616`，appId：`4770397878132218`，路径：`/jwapp/sys/wdkb/`

| 接口 | 请求 | 说明 |
| --- | --- | --- |
| `/jwapp/sys/wdkb/modules/jshkcb/dqxnxq.do` | POST，空 body | 当前学期，`datas.dqxnxq.rows[0].{DM,MC,XNDM,XQDM}` |
| `/jwapp/sys/wdkb/modules/jshkcb/dqzc.do` | `XN=2026-2027&XQ=2&RQ=2026-10-23` | 当前周，`datas.dqzc.rows[0].{ZC,XQJ}` |
| `/jwapp/sys/wdkb/modules/xskcb/xskcb.do` | `*order=%2BKSJC&XNXQDM=2026-2027-2&SKZC=5` | 周课表，`datas.xskcb.rows[]` |

行字段：`KCM` 课程名、`KCH` 课程号、`SKJS` 教师、`JASMC` 地点、`SKXQ` 星期、`KSJC` / `JSJC` 起止节次、`ZCMC` 周次文本、`JXBID` 教学班。

## 成绩查询（cjcx）

- serviceWid：`831556292710522880`，appId：`4768574631264620`，路径：`/jwapp/sys/cjcx/`

| 接口 | 请求 | 说明 |
| --- | --- | --- |
| `/jwapp/sys/cjcx/modules/cjcx/xscjcx.do` | `querySetting=<JSON>&*order=-XNXQDM%2C-KCH%2C-KXH&pageSize=500&pageNumber=1` | 成绩列表 |

`querySetting` 示例：

```json
[
  { "name": "XNXQDM", "value": "2025-2026-2", "linkOpt": "and", "builder": "m_value_equal" },
  { "name": "SFYX", "caption": "是否有效", "linkOpt": "AND", "builderList": "cbl_m_List", "builder": "m_value_equal", "value": "1", "value_display": "是" }
]
```

省略 `XNXQDM` 即返回全部学期。行字段：`KCM`、`KCH`、`XF` 学分、`ZCJ` 总成绩、`DJCJMC` 等级成绩名称、`KCXZDM_DISPLAY` 必修/限选、`KCLBDM_DISPLAY` 课程类别、`XNXQDM(_DISPLAY)`、`CXCKDM_DISPLAY` 首修/重修、`SFJG_DISPLAY` 是否合格。

## 我的考试安排（studentWdksapApp）

- serviceWid：`831556329574260736`，appId：`4768687067472349`，路径：`/jwapp/sys/studentWdksapApp/`

| 接口 | 请求 | 说明 |
| --- | --- | --- |
| `/jwapp/sys/studentWdksapApp/modules/wdksap/dqxnxq.do` | POST，空 body | 当前学期 |
| `/jwapp/sys/studentWdksapApp/modules/wdksap/wdksap.do` | `XNXQDM=2025-2026-2&*order=-KSRQ%2C-KSSJMS` | 考试安排 |

行字段：`KCM`、`KCH`、`KSSJMS` 时间文本、`KSRQ` 日期、`JASMC` 地点、`ZWH` 座位号、`ZJJSXM` 教师、`KSMC` 考试名称、`XF` 学分。

## 验证与请求头

- `POST /jwapp/sys/wdkb/modules/jshkcb/dqxnxq.do` 返回学期即应用会话有效。
- `POST /jwapp/sys/wdkb/modules/xskcb/cxxsjbxx.do` 返回 `XM` 姓名、`XH` 学号、`BJMC` 班级、`YXDM_DISPLAY` 院系。

```text
Cookie: <导入的 Cookie>
X-Requested-With: XMLHttpRequest
Referer: https://ehall.seu.edu.cn/new/index.html
Origin: https://ehall.seu.edu.cn
Content-Type: application/x-www-form-urlencoded; charset=UTF-8   (POST)
```

## 复现片段（课表）

```js
const post = (path, body) => fetch(path, {
  method: 'POST',
  headers: { 'Content-Type': 'application/x-www-form-urlencoded; charset=UTF-8', 'X-Requested-With': 'XMLHttpRequest' },
  body
}).then((r) => r.json());

const term = (await post('/jwapp/sys/wdkb/modules/jshkcb/dqxnxq.do', '')).datas.dqxnxq.rows[0];
const week = (await post('/jwapp/sys/wdkb/modules/jshkcb/dqzc.do',
  `XN=${term.XNDM}&XQ=${term.XQDM}&RQ=2026-10-23`)).datas.dqzc.rows[0].ZC;
const rows = (await post('/jwapp/sys/wdkb/modules/xskcb/xskcb.do',
  `*order=%2BKSJC&XNXQDM=${term.DM}&SKZC=${week}`)).datas.xskcb.rows;
```

## 未能直接使用的入口

| 尝试 | 结果 |
| --- | --- |
| `https://ehall.seu.edu.cn/jwapp/sys/wdkb/*default/index.do` | 403 |
| 加 `t_s` / `EMAP_LANG` / `THEME` | 仍 403 |
| `https://jw.seu.edu.cn` | 纪检监察网站，不是教务系统 |
| `https://ecard.seu.edu.cn` | 连接被重置 |
| `http://zzfw.seu.edu.cn/wec-self-print-app-console/mobile.html`（电子成绩单） | 自带账号密码 + 验证码登录，不接学校 SSO；结论是不自动化，避免处理密码 |

## 节次时间表

来源：[东南大学材料科学与工程学院 上课时间安排表](https://smse.seu.edu.cn/_t637/2017/0831/c17841a194359/page.htm)（2014-2015 学年起执行）。**本项目未核验**，若要做日历导出需先实测。

```text
1  08:00-08:45   2  08:50-09:35   3  09:50-10:35   4  10:40-11:25   5  11:30-12:15
6  14:00-14:45   7  14:50-15:35   8  15:50-16:35   9  16:40-17:25   10 17:30-18:15
11 18:30-19:15   12 19:20-20:05   13 20:10-20:55
```

外部项目生成日历的做法：用 `dqzc.do` 返回的当前周次反推第 1 周周一，再按 `weekday` 与节次时间生成 UTC 时间戳。
