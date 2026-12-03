"""Local CLI for Southeast University campus services."""

import argparse
import json
import os
import pwd
import re
import shutil
import subprocess
import sys
from datetime import datetime, timedelta
from decimal import Decimal, ROUND_HALF_UP
from pathlib import Path
from zoneinfo import ZoneInfo

from . import __version__

PORTAL = "https://jsjb.seu.edu.cn/h5/"
CARD_ORIGIN = "https://vcard-app.seu.edu.cn"
SHANGHAI = ZoneInfo("Asia/Shanghai")
BROWSER = Path(shutil.which("ego-browser") or (
    Path(pwd.getpwuid(os.getuid()).pw_dir) / ".local/bin/ego-browser"
))
SERVICE = "总务报修"

SERVICE_INTEGRATIONS = {
    "校园卡": {
        "portal": "https://i.seu.edu.cn/",
        "commands": ["seu-cli balance card", "seu-cli spending"],
    },
    "网络服务": {
        "portal": "https://selfservice.seu.edu.cn/Self/",
        "commands": ["seu-cli balance network"],
    },
    "报修咨询服务": {
        "portal": PORTAL,
        "commands": ["seu-cli repair schema", "seu-cli repair open", "seu-cli repair prepare"],
    },
}

OPEN_FORM = r"""
const spaces = await listTaskSpaces();
const existing = input.space
  ? spaces.find(space => space.id === input.space)
  : spaces.find(space => space.name === "东南大学报修");
const result = (state, space, extra = {}) =>
  console.log("SEU_CLI_RESULT " + JSON.stringify({ state, space, ...extra }));
const repairPath = "/h5/pages/repair/addRepair/AddRepair";
const conversationPath = "/h5/pages/conversation/Conversation";
const campusOrigin = "https://jsjb.seu.edu.cn";
const authOrigin = "https://auth.seu.edu.cn";
const exactText = label => "text=" + JSON.stringify(label);

async function repairPage() {
  if (input.space && !existing) {
    result("space_missing", input.space);
    return;
  }
  if (existing && existing.name !== "东南大学报修") {
    result("wrong_space", existing.id);
    return;
  }
  if (existing?.ownership === "agentDelegatedToUser" && !input.resume) {
    result("login_pending", existing.id);
    return;
  }

  let task;
  if (!existing) {
    task = await taskSpace("东南大学报修");
  } else if (existing.ownership === "agentDelegatedToUser") {
    task = await takeOverTaskSpace(existing.id);
  } else if (existing.ownership === "user") {
    if (!input.resume) {
      result("resume_required", existing.id);
      return;
    }
    task = await claimTaskSpace(existing.id);
  } else {
    task = await taskSpace(existing.id);
  }

  const tabs = await task.tabs();
  const serviceTabs = tabs.filter(tab => {
    try {
      return [campusOrigin, authOrigin].includes(new URL(tab.url).origin);
    } catch {
      return false;
    }
  });
  const blank = tabs.length === 1 && tabs[0].url === "about:blank";
  let target = serviceTabs.length === 1 ? serviceTabs[0] : null;
  if (!target && !serviceTabs.length && blank) target = tabs[0];
  if (!target) {
    result("portal_tab_ambiguous", task.spaceId);
    return;
  }

  const page = target.label ? task.page(target.label) : await task.adopt(target.page);
  if (blank) await page.goto(input.url, { timeout: 15000 });

  const view = () => page.evaluate(() => ({
    origin: location.origin,
    path: location.pathname,
    subject: new URL(location.href).searchParams.get("subjectType"),
    home: [...document.querySelectorAll(".tabTitle")].some(
      element => element.textContent.trim() === "总务报修"),
    limited: [...document.querySelectorAll(".uni-modal")].some(
      element => element.textContent.includes("操作的太频繁") && element.getClientRects().length),
  }));
  let current = await view();
  if (current.home && !current.limited && current.origin === campusOrigin) {
    await page.click(exactText("总务报修"), { label: "进入总务报修服务" });
    await page.waitForFunction(path => location.pathname === path || location.hostname === "auth.seu.edu.cn",
      conversationPath, { timeout: 10000 });
    current = await view();
  }
  if (current.path === conversationPath && current.subject === "zwc" && !current.limited) {
    await page.click('css=.sendType > uni-view:text-is("工单报修")', { label: "打开工单报修表单" });
    await page.waitForFunction(path => location.pathname === path || location.hostname === "auth.seu.edu.cn",
      repairPath, { timeout: 10000 });
    current = await view();
  }
  if (current.origin === authOrigin) {
    await task.handOff();
    result("login_required", task.spaceId);
    return;
  }
  if (current.limited) {
    result("rate_limited", task.spaceId);
    return;
  }
  if (current.origin !== campusOrigin || current.path !== repairPath || current.subject !== "zwc") {
    result("form_unverified", task.spaceId);
    return;
  }
  await page.waitForSelector("css=textarea.uni-textarea-textarea", { state: "visible", timeout: 6000 });
  if (!input.draft) {
    result("form_ready", task.spaceId, { page: page.label });
    return;
  }
  const fields = await prepare(page, input.draft);
  result("prepared", task.spaceId, { page: page.label, fields, submitted: false });
}

async function findFieldControl(page, label, css) {
  const indices = await page.evaluate(({label, css}) =>
    [...document.querySelectorAll(css)].flatMap((control, index) => {
      const name = control.closest(".uni-forms-item")?.querySelector(".uni-forms-item__label")?.textContent.trim();
      return name === label || name === "*" + label ? [index] : [];
    }), { label, css });
  if (indices.length !== 1) throw new Error("field_missing");
  return "css=" + css + " >> nth=" + indices[0];
}

function readFields(page) {
  return page.evaluate(() => {
    const all = [...document.querySelectorAll(".uni-forms-item")];
    const row = label => all.find(element => {
      const name = element.querySelector(".uni-forms-item__label")?.textContent.trim();
      return name === label || name === "*" + label;
    });
    const value = label => row(label)?.querySelector(".uni-forms-item__content")?.textContent.trim();
    const photo = row("拍照上传");
    return {
      campus: value("所属校区"),
      category: value("服务分类"),
      building: value("校区楼宇"),
      room: row("设施地点")?.querySelector("input")?.value,
      description: row("诉求描述")?.querySelector("textarea")?.value,
      urgency: value("是否紧急"),
      photo_required: Boolean(photo?.querySelector(".is-required")),
      photo_count: [...(photo?.querySelectorAll(".imgItem") ?? [])].filter(
        item => !item.matches(".upload") && !item.querySelector(".upload") && item.querySelector("uni-image,img")
      ).length,
    };
  });
}

async function prepare(page, draft) {
  let fields = await readFields(page);
  if (!fields.photo_required || !fields.campus || !fields.category || !fields.building) {
    throw new Error("unexpected_form_fields");
  }
  if (fields.campus !== draft.campus) {
    await page.click(await findFieldControl(page, "所属校区", ".uni-select"), { label: "打开所属校区选项" });
    await page.click(exactText(draft.campus), { label: "选择报修校区" });
    fields = await readFields(page);
  }
  if (fields.campus !== draft.campus) throw new Error("campus_unverified");
  if (fields.category !== draft.category) {
    await page.click(await findFieldControl(page, "服务分类", "uni-view.forms-item"), { label: "打开服务分类" });
    for (const level of draft.category.split(">")) {
      await page.click(exactText(level), { label: "选择报修分类" });
    }
    fields = await readFields(page);
  }
  if (fields.category !== draft.category) throw new Error("category_unverified");
  if (fields.building !== draft.building) {
    const buildingDrawer = await page.evaluate(() => [...document.querySelectorAll(".uni-popup")]
      .some(element => element.getClientRects().length && element.textContent.includes("选择校区楼宇")));
    if (!buildingDrawer) {
      await page.click(await findFieldControl(page, "校区楼宇", "uni-view.forms-item"), { label: "打开楼栋选择器" });
    }
    const search = "css=.uni-popup input.uni-input-input";
    await page.waitForSelector(search, { state: "visible", timeout: 6000 });
    await page.fill(search, draft.building);
    const buildingMatches = building => [...document.querySelectorAll('[role="treeitem"] .ly-radio')]
      .flatMap((radio, index) => radio.getClientRects().length && radio.closest('[role="treeitem"]')
        ?.querySelector(".ly-tree-node__label")?.textContent.trim() === building ? [index] : []);
    await page.waitForFunction(building => [...document.querySelectorAll(".ly-tree-node__label")]
      .some(label => label.getClientRects().length && label.textContent.trim() === building),
      draft.building, { timeout: 6000 });
    const matches = await page.evaluate(buildingMatches, draft.building);
    if (matches.length !== 1) throw new Error("building_ambiguous");
    await page.click('css=[role="treeitem"] .ly-radio >> nth=' + matches[0], { label: "勾选报修楼栋" });
    await page.click('css=.uni-popup uni-button:text-is("确定")', { label: "保存楼栋选择" });
    fields = await readFields(page);
  }
  if (fields.building !== draft.building) throw new Error("building_unverified");
  await page.fill(await findFieldControl(page, "设施地点", "input.uni-input-input"), draft.room);
  await page.fill(await findFieldControl(page, "诉求描述", "textarea.uni-textarea-textarea"), draft.description);
  fields = await readFields(page);
  if (["campus", "category", "building", "room", "description"].some(key => fields[key] !== draft[key])) {
    throw new Error("form_values_unverified");
  }
  return fields;
}

try {
  await repairPage();
} catch (error) {
  const message = /^(field_missing|unexpected_form_fields|campus_unverified|category_unverified|building_ambiguous|building_unverified|form_values_unverified)$/
    .test(error.message) ? error.message : error.name;
  result("browser_error", existing?.id ?? input.space, { reason: message });
}
"""

CAMPUS_BROWSER = r"""
const emit = value => console.log("SEU_CLI_RESULT " + JSON.stringify(value));
const authHosts = ["auth.seu.edu.cn", "newids.seu.edu.cn", "ids.seu.edu.cn"];

async function lookupTask(name, missingState) {
  const spaces = await listTaskSpaces();
  const current = input.space
    ? spaces.find(space => space.id === input.space)
    : spaces.find(space => space.name === name);
  if ((input.space && !current) || (current && current.name !== name)) {
    emit({ state: missingState, space: input.space });
    return null;
  }
  const handedOff = current?.ownership === "agentDelegatedToUser";
  const userOwned = current?.ownership === "user";
  if ((handedOff || userOwned) && !input.resume) {
    emit({ state: handedOff ? "login_pending" : "resume_required", space: current.id });
    return null;
  }
  const task = !current ? await taskSpace(name)
    : handedOff ? await takeOverTaskSpace(current.id)
    : userOwned ? await claimTaskSpace(current.id)
    : await taskSpace(current.id);
  return { task, newSpace: !current };
}

async function atLogin(page) {
  return await page.evaluate(hosts => hosts.includes(location.hostname)
    || (location.hostname.endsWith(".seu.edu.cn") && !!document.querySelector('input[type="password"]')),
  authHosts).catch(() => false);
}

async function open(page, url) {
  // A normal single sign-on redirect can replace the current document.
  try { await page.goto(url, { timeout: 14000 }); } catch {}
}

async function openCampusCard(task, portal) {
  const portalIsReady = acceptLogin => {
    if (acceptLogin && document.querySelector('input[type="password"]')) return true;
    if (location.origin !== "https://i.seu.edu.cn") return null;
    const frames = [...document.querySelectorAll("iframe")].map(frame => frame.contentDocument).filter(Boolean);
    const lists = [document, ...frames].map(doc => [...doc.querySelectorAll(".favoriteapp-center .we-tooltip.item")])
      .filter(tiles => tiles.length);
    if (lists.length !== 1) return null;
    const matches = lists[0].flatMap((tile, index) =>
      tile.getClientRects().length && tile.textContent.trim() === "校园卡" ? [index] : []);
    return matches.length === 1 ? { index: matches[0] } : null;
  };
  if (!(await portal.evaluate(portalIsReady, false).catch(() => false))) {
    await open(portal, "https://i.seu.edu.cn/");
    await portal.waitForFunction(portalIsReady, true, { timeout: 12000 }).catch(() => {});
  }
  if (await atLogin(portal)) return { state: "login_required" };
  const position = await portal.evaluate(portalIsReady, false);
  if (!position) return { state: "card_entry_unavailable" };
  const tile = "css=.favoriteapp-center .we-tooltip.item >> nth=" + position.index;
  const popup = portal.waitForEvent("popup", { timeout: 10000 }).catch(() => null);
  const receipt = await portal.click(tile, { label: "打开信息门户校园卡" });
  const page = receipt.popups?.[0] ? task.page(receipt.popups[0].label) : await popup ?? portal;
  const cardIsReady = acceptLogin => (acceptLogin && !!document.querySelector('input[type="password"]'))
    || (location.origin === "https://vcard-app.seu.edu.cn"
      && location.pathname === "/campus-card-pc/campusCard"
      && /账户余额\s*[：:]\s*[￥¥]/.test(document.body?.innerText ?? ""));
  await page.waitForFunction(cardIsReady, true, { timeout: 12000 }).catch(() => {});
  if (await atLogin(page)) return { state: "login_required" };
  return await page.evaluate(cardIsReady, false).catch(() => false)
    ? { state: "ok", page }
    : { state: "unavailable" };
}
"""

READ_BALANCES = CAMPUS_BROWSER + r"""
async function networkBalance(page) {
  await open(page, "https://selfservice.seu.edu.cn/Self/");
  await page.waitForFunction(() => [...document.querySelectorAll("dl > dd")]
    .some(node => node.textContent.trim() === "账户余额") || !!document.querySelector('input[type="password"]'),
    undefined, { timeout: 11000 }).catch(() => {});
  const amount = await page.evaluate(() => {
    if (location.origin !== "https://selfservice.seu.edu.cn" || location.pathname !== "/Self/dashboard") return null;
    const amounts = [...document.querySelectorAll("dl > dd")]
      .filter(label => label.textContent.trim() === "账户余额")
      .flatMap(label => label.parentElement.innerText.split("\n"))
      .map(line => line.trim().match(/^([+-]?\d{1,7}(?:\.\d{1,4})?)\s*元$/)?.[1])
      .filter(Boolean);
    return amounts.length === 1 ? amounts[0] : null;
  }).catch(() => null);
  if (amount !== null) return { state: "ok", amount, unit: "元", source: "校园网用户自助服务系统" };
  return { state: await atLogin(page) ? "login_required" : "unavailable" };
}

async function cardBalance(task, portal) {
  const opened = await openCampusCard(task, portal);
  if (opened.state !== "ok") return opened;
  const { page } = opened;
  const amount = await page.evaluate(() => {
    if (location.origin !== "https://vcard-app.seu.edu.cn" || location.pathname !== "/campus-card-pc/campusCard") return null;
    const amounts = document.body.innerText.split("\n")
      .map(line => line.trim().match(/^账户余额\s*[：:]\s*[￥¥]\s*([+-]?\d{1,7}(?:\.\d{1,4})?)$/)?.[1])
      .filter(Boolean);
    return amounts.length === 1 ? amounts[0] : null;
  }).catch(() => null);
  if (amount !== null) return { state: "ok", amount, unit: "元", source: "校园卡服务" };
  return { state: await atLogin(page) ? "login_required" : "unavailable" };
}

async function run() {
  const lookup = await lookupTask("东南大学余额查询", "balance_space_missing");
  if (!lookup) return;
  const { task, newSpace } = lookup;
  const pages = await task.pages();
  const first = pages[0] ?? await task.adopt((await task.tabs())[0].page);
  const jobs = [];
  if (input.account !== "card") jobs.push(["network", networkBalance(first)]);
  if (input.account !== "network") {
    const portal = input.account === "card" ? first : pages[1] ?? await task.newPage();
    jobs.push(["card", cardBalance(task, portal)]);
  }
  const results = await Promise.allSettled(jobs.map(([,lookup]) => lookup));
  const accounts = Object.fromEntries(jobs.map(([key], i) => [
    key, results[i].status === "fulfilled" ? results[i].value : { state: "unavailable" },
  ]));
  const records = Object.values(accounts);
  let state = records.every(item => item.state === "ok") ? "ok" : "incomplete";
  if (records.some(item => item.state === "login_required")) {
    await task.handOff();
    state = "login_required";
  }
  emit({ state, space: task.spaceId, new_space: newSpace, accounts });
}
try { await run(); }
catch { emit({ state: "browser_error", space: input.space }); }
"""

READ_SPENDING = CAMPUS_BROWSER + r"""
function billingView({ origin, pageNumber, previousLoad, previousRows }) {
  if (location.origin !== origin) return null;
  const requestCount = performance.getEntriesByType("resource").filter(request =>
    request.name.startsWith(origin + "/")
    && ["xmlhttprequest", "fetch"].includes(request.initiatorType)
    && request.responseStatus >= 200 && request.responseStatus < 300).length;
  const load = { documentStarted: performance.timeOrigin, requestCount };
  if (pageNumber === 0) return load;
  if (location.pathname !== "/campus-card-pc/billing") return null;
  const lastCount = load.documentStarted === previousLoad.documentStarted ? previousLoad.requestCount : 0;
  if (requestCount <= lastCount) return null;

  const table = document.querySelector(".el-table");
  const readText = node => node?.innerText.trim().replace(/\s+/g, " ") ?? "";
  const totalText = readText(document.querySelector(".el-pagination__total"));
  const totalMatch = totalText.match(/^共\s*(\d+)\s*条$/);
  const total = totalMatch ? Number(totalMatch[1]) : null;
  const pending = [...document.querySelectorAll(".el-loading-mask")].some(node => node.getClientRects().length);
  if (!table || pending || total === null) return null;

  const next = document.querySelector(".el-pagination .btn-next");
  const active = Number(readText(document.querySelector(".el-pager .active")));
  const body = [...table.querySelectorAll(".el-table__body-wrapper tbody tr")];
  if (total === 0 && pageNumber === 1 && !body.length && table.querySelector(".el-table__empty-text")) {
    return { load, total, next: false, rows: [] };
  }
  if (active !== pageNumber || !body.length || !next) return null;

  const headers = [...table.querySelectorAll(".el-table__header-wrapper th")].map(readText);
  const columns = ["内容", "金额", "支付方式", "入账时间"].map(label => headers.indexOf(label));
  if (columns.includes(-1) || body.some(row => row.cells.length !== headers.length)) return null;
  const rows = body.map(row => columns.map(index => readText(row.cells[index])));
  if (previousRows?.length === rows.length && rows.every((row, index) =>
    row.every((cell, column) => cell === previousRows[index][column]))) return null;
  return { load, total, next: !next.disabled, rows };
}

async function readBilling(page) {
  const origin = input.card_origin;
  const previousLoad = await page.evaluate(billingView, { origin, pageNumber: 0 });
  if (!previousLoad) return { state: await atLogin(page) ? "login_required" : "billing_unavailable" };
  await page.click('text="账单"', { label: "打开校园卡账单" });
  const options = {
    origin,
    pageNumber: 1,
    previousLoad,
  };
  const records = [];
  let first = null;
  let lastTimestamp = null;
  let count = 0;

  while (true) {
    await page.waitForFunction(billingView, options, { timeout: 12000 }).catch(() => {});
    const view = await page.evaluate(billingView, options).catch(() => null);
    if (!view) return { state: await atLogin(page) ? "login_required" : "billing_unavailable" };
    first ??= view;
    count += view.rows.length;
    const expected = Math.min(first.rows.length, view.total - (options.pageNumber - 1) * first.rows.length);
    if (view.total !== first.total || view.rows.length !== expected || view.next !== (count < view.total)) {
      return { state: "billing_changed_during_read" };
    }

    let olderThanStart = false;
    for (const [description, amount, payment, posted] of view.rows) {
      const parts = posted.match(/^(今天|昨天|\d{4}-\d{2}-\d{2}) (\d{2}:\d{2}:\d{2})$/);
      if (!parts) return { state: "billing_time_unrecognized" };
      const date = parts[1] === "今天" ? input.today : parts[1] === "昨天" ? input.yesterday : parts[1];
      const time = parts[2];
      const timestamp = date + " " + time;
      if (lastTimestamp && lastTimestamp < timestamp) return { state: "billing_order_unverified" };
      lastTimestamp = timestamp;
      if (date < input.start) olderThanStart = true;
      if (date >= input.start && date <= input.today) records.push({ date, time, description, amount, payment });
    }
    if (olderThanStart || !view.next) return { state: "ok", records };
    options.pageNumber += 1;
    options.previousLoad = view.load;
    options.previousRows = view.rows;
    await page.click("css=.el-pagination .btn-next", { label: "读取校园卡账单下一页" });
  }
}

async function run() {
  const lookup = await lookupTask("东南大学校园卡流水", "spending_space_missing");
  if (!lookup) return;
  const { task } = lookup;
  try {
    const portal = (await task.pages())[0] ?? await task.adopt((await task.tabs())[0].page);
    const opened = await openCampusCard(task, portal);
    const result = opened.state === "ok" ? await readBilling(opened.page) : opened;
    if (result.state === "login_required") await task.handOff();
    emit({ ...result, space: task.spaceId });
  } catch {
    emit({ state: "browser_error", space: task.spaceId });
  }
}
try { await run(); }
catch { emit({ state: "browser_error", space: input.space }); }
"""


def output(value):
    print(json.dumps(value, ensure_ascii=False, indent=2))


def campus_command(*arguments):
    return ["/usr/bin/swift", str(Path(__file__).with_name("campus.swift")), *arguments]


def campus_main():
    command = campus_command(*sys.argv[1:])
    try:
        os.execv(command[0], command)
    except OSError as exc:
        print(f"无法启动 Swift 辅助程序。{exc.strerror}", file=sys.stderr)
        return 1


def services(args):
    source = {"app": "数智东南", "apps": [{"name": name} for name in SERVICE_INTEGRATIONS]}
    scope = "registered_services"
    if args.live:
        run = subprocess.run(campus_command("catalog"), capture_output=True, text=True, timeout=10)
        source = json.loads(run.stdout)
        if run.returncode != 0:
            output({"state": "catalog_unavailable", "message": source.get("error")})
            return 1
        scope = "visible_workbench"

    entries = []
    for app in source["apps"]:
        integration = SERVICE_INTEGRATIONS.get(app["name"])
        state = "cli_available" if integration else "catalogued"
        entries.append({**app, "state": state, **(integration or {})})
    report = {
        "state": "ok",
        "app": source["app"],
        "scope": scope,
        "count": len(entries),
        "cli_available": sum(entry["state"] == "cli_available" for entry in entries),
    }
    if args.live:
        report.update(version=source["version"], build=source["build"], categories=source["categories"])
    if args.name:
        app = next((entry for entry in entries if args.name in (entry["name"], entry.get("subtitle"))), None)
        if app is None:
            output({"state": "service_not_found", "name": args.name, "scope": scope})
            return 1
        report["service"] = app
    else:
        report["services"] = entries
    output(report)
    return 0


def schema(_args):
    output({
        "service": SERVICE,
        "portal": PORTAL,
        "required_fields": {
            "campus": "所属校区",
            "building": "校区楼宇",
            "category": "服务分类",
            "room": "设施地点",
            "description": "诉求描述",
            "photo": "拍照上传",
        },
        "description_max_utf16_units": 500,
        "integration": "复用浏览器的学校认证会话",
    })
    return 0


def draft_fields(args):
    values = {
        name: getattr(args, name).strip()
        for name in ("campus", "building", "room", "description")
    }
    if any(not value for value in values.values()):
        raise ValueError("校区、楼栋、房间和描述都需要内容。")
    if len(values["description"].encode("utf-16-le")) // 2 > 500:
        raise ValueError("诉求描述超出表单的 500 字符限制。")
    if getattr(args, "photo", None):
        photo = Path(args.photo).expanduser().resolve(strict=True)
        if not photo.is_file() or photo.stat().st_size == 0:
            raise ValueError("请提供非空的现场照片文件。")
        values["photo"] = str(photo)
    category = getattr(args, "category", None)
    values["category"] = ">".join(level.strip() for level in category.split(">")) if category else None
    if values["category"] and any(not level for level in values["category"].split(">")):
        raise ValueError("服务分类应使用平台名称，多级分类以 > 分隔。")
    return values


def draft(args):
    values = draft_fields(args)
    missing = [item for item in ("category", "photo") if not values.get(item)]
    output({
        "state": "draft",
        "service": SERVICE,
        "fields": values,
        "missing": missing,
    })
    return 0


def call_browser(script, arguments, timeout=36):
    if not BROWSER.is_file():
        raise ValueError("没有找到 ego-browser。")
    browser_input = json.dumps(arguments)
    run = subprocess.run(
        [str(BROWSER), "nodejs"],
        input=f"const input = {browser_input};\n" + script,
        capture_output=True,
        text=True,
        timeout=timeout,
        check=False,
    )
    marker = "SEU_CLI_RESULT "
    for line in reversed((run.stdout + "\n" + run.stderr).splitlines()):
        if not line.startswith(marker):
            continue
        try:
            reply = json.loads(line[len(marker):])
        except json.JSONDecodeError:
            continue
        if isinstance(reply, dict) and "state" in reply:
            return reply
    return {"state": "browser_error", "driver_exit": run.returncode}


def browser_form(args):
    reply = call_browser(OPEN_FORM, {
        "space": args.space,
        "resume": args.resume,
        "url": PORTAL,
        "draft": draft_fields(args) if args.prepare else None,
    })
    output(reply)
    return 0 if reply["state"] in ("form_ready", "prepared") else 1


def finish_lookup(reply):
    try:
        cleanup = call_browser(
            'const task = await taskSpace(input.space);'
            'await task.finish({keep: []});'
            'console.log(\'SEU_CLI_RESULT {"state":"finished"}\');',
            {"space": reply["space"]},
            timeout=10,
        )
        if cleanup["state"] == "finished":
            reply.pop("space")
    except (OSError, ValueError, subprocess.TimeoutExpired):
        pass


def balances(args):
    reply = call_browser(READ_BALANCES, {
        "space": args.space,
        "resume": args.resume,
        "account": args.account,
    }, timeout=65)
    if reply.pop("new_space", False) and reply["state"] == "ok":
        finish_lookup(reply)
    output(reply)
    return 0 if reply["state"] == "ok" else 1


DINING_MERCHANT = re.compile(r"食堂|餐厅|餐饮|档口|卤面|牛肉汤|麻辣烫|烧腊")
MONEY = re.compile(r"[+-]?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d{1,2})?")


def summarize_spending(rows):
    records = []
    daily = {}
    merchants = {}
    spent = income = dining_spent = water_spent = Decimal(0)
    dining_count = 0

    for row in rows:
        datetime.fromisoformat(f"{row['date']}T{row['time']}")
        raw_amount = row["amount"].replace("−", "-").replace("￥", "").replace("¥", "").replace(" ", "")
        if MONEY.fullmatch(raw_amount) is None:
            raise ValueError("校园卡账单金额格式无法核验。")
        amount = Decimal(raw_amount.replace(",", ""))
        merchant = row["description"].removesuffix(f"-{row['payment']}") if row["payment"] else row["description"]
        category = "unclassified"
        if "控水" in merchant:
            category = "water"
        elif DINING_MERCHANT.search(merchant):
            category = "dining"
        records.append({**row, "amount": f"{amount:.2f}", "merchant": merchant, "category": category})

        day = daily.setdefault(row["date"], {"spent": Decimal(0), "income": Decimal(0), "transactions": 0})
        day["transactions"] += 1
        if amount < 0:
            expense = -amount
            spent += expense
            day["spent"] += expense
            shop = merchants.setdefault(merchant, {"spent": Decimal(0), "transactions": 0})
            shop["spent"] += expense
            shop["transactions"] += 1
            if category == "dining":
                dining_count += 1
                dining_spent += expense
            elif category == "water":
                water_spent += expense
        elif amount > 0:
            income += amount
            day["income"] += amount

    average = (dining_spent / dining_count).quantize(Decimal("0.01"), rounding=ROUND_HALF_UP) if dining_count else None
    return {
        "summary": {
            "transactions": len(records),
            "spent": f"{spent:.2f}",
            "income": f"{income:.2f}",
            "recognized_dining": {
                "transactions": dining_count,
                "spent": f"{dining_spent:.2f}",
                "average": f"{average:.2f}" if average is not None else None,
            },
            "water_spent": f"{water_spent:.2f}",
            "unclassified_spent": f"{spent - dining_spent - water_spent:.2f}",
        },
        "by_day": [
            {"date": date, "spent": f"{day['spent']:.2f}", "income": f"{day['income']:.2f}",
             "transactions": day["transactions"]}
            for date, day in sorted(daily.items())
        ],
        "by_merchant": [
            {"merchant": merchant, "spent": f"{shop['spent']:.2f}", "transactions": shop["transactions"]}
            for merchant, shop in sorted(merchants.items(), key=lambda pair: (-pair[1]["spent"], pair[0]))
        ],
        "records": records,
    }


def spending(args):
    today = datetime.now(SHANGHAI).date()
    if not 1 <= args.days <= today.toordinal():
        raise ValueError("--days 必须是有效的正整数天数。")
    start = today - timedelta(days=args.days - 1)
    reply = call_browser(READ_SPENDING, {
        "space": args.space,
        "resume": args.resume,
        "card_origin": CARD_ORIGIN,
        "start": start.isoformat(),
        "today": today.isoformat(),
        "yesterday": (today - timedelta(days=1)).isoformat(),
    }, timeout=120)
    if reply["state"] != "ok":
        output(reply)
        return 1
    report = summarize_spending(reply["records"])
    finish_lookup(reply)
    output({
        "state": "ok",
        "source": "校园卡账单",
        "period": {"start": start.isoformat(), "end": today.isoformat(), "timezone": SHANGHAI.key},
        "unit": "元",
        **({"space": reply["space"]} if "space" in reply else {}),
        **report,
    })
    return 0


class CommandParser(argparse.ArgumentParser):
    """Keep schema parameters tied to the registered CLI arguments."""

    def __init__(self, *args, **kwargs):
        self.parameters = []
        super().__init__(*args, **kwargs)

    def add_argument(self, *args, **kwargs):
        action = super().add_argument(*args, **kwargs)
        if action.default != argparse.SUPPRESS:
            self.parameters.append(action)
        return action


def parameter_schema(action):
    kind = "string"
    if action.nargs == 0:
        kind = "boolean"
    elif action.type is int:
        kind = "integer"
    required = action.required
    if not action.option_strings and action.nargs in ("?", "*"):
        required = False
    result = {
        "name": action.dest,
        "flags": action.option_strings,
        "type": kind,
        "description": action.help,
        "required": required,
    }
    if not required:
        result["default"] = action.default
    if action.choices is not None:
        result["choices"] = list(action.choices)
    if action.nargs is not None:
        result["nargs"] = action.nargs
    return result


def command_schema(args):
    query = tuple(args.command)
    commands = {}
    for path, (parser, authentication, effect) in args.command_parsers.items():
        if path[:len(query)] == query:
            commands[path] = {
                "command": path,
                "description": parser.description,
                "authentication": authentication,
                "effect": effect,
            }
    if not commands:
        output({"state": "command_not_found", "command": query})
        return 1
    if query in commands:
        parser = args.command_parsers[query][0]
        output({
            "state": "ok",
            **commands[query],
            "usage": parser.format_usage().strip(),
            "parameters": [parameter_schema(action) for action in parser.parameters],
        })
    else:
        output({"state": "ok", "commands": list(commands.values())})
    return 0


def main():
    parser = CommandParser(prog="seu-cli", description="东南大学校园服务 CLI。")
    parser.add_argument("--version", action="version", version=f"%(prog)s {__version__}", help="显示版本")
    top = parser.add_subparsers(required=True)
    commands = {}

    def add_command(parent, path, summary, handler, *, authentication="none", effect="read", **defaults):
        command = parent.add_parser(path[-1], help=summary, description=summary)
        command.set_defaults(run=handler, **defaults)
        commands[path] = (command, authentication, effect)
        return command

    describe = add_command(top, ("schema",), "查看命令的参数、登录要求和操作影响", command_schema)
    describe.add_argument("command", nargs="*", default=[], help="命令路径，例如 repair prepare")
    describe.set_defaults(command_parsers=commands)

    catalog = add_command(
        top, ("services",), "查看已接入的服务，或用 --live 读取工作台目录", services,
        authentication="desktop_session_for_live",
    )
    catalog.add_argument("name", nargs="?", help="按应用名称查看详情")
    catalog.add_argument("--live", action="store_true", help="读取数智东南当前的工作台应用列表")
    history = add_command(
        top, ("spending",), "查询校园卡流水并统计消费", spending, authentication="browser_session",
    )
    history.add_argument("--days", type=int, default=7, help="查询最近 N 个自然日，包含今天，默认 7 天")
    history.add_argument("--space", type=int, help="已有校园卡流水查询任务空间的编号")
    history.add_argument("--resume", action="store_true", help="在用户完成登录后继续此空间")
    balance = add_command(
        top, ("balance",), "查询网费和校园卡余额", balances, authentication="browser_session",
    )
    balance.add_argument("account", choices=("all", "network", "card"), nargs="?", default="all")
    balance.add_argument("--space", type=int, help="已有余额查询任务空间的编号")
    balance.add_argument("--resume", action="store_true", help="在用户完成登录后继续此空间")
    repair = top.add_parser("repair", help="总务报修")
    actions = repair.add_subparsers(required=True)
    add_command(actions, ("repair", "schema"), "查看报修表单字段", schema)
    make_draft = add_command(
        actions, ("repair", "draft"), "校验并打印报修草稿", draft, effect="preview",
    )
    prepare_form = add_command(
        actions, ("repair", "prepare"), "在已登录的报修表单填写草稿", browser_form,
        authentication="browser_session", effect="prepare_draft", prepare=True,
    )

    for command in (make_draft, prepare_form):
        for key, label in (
            ("campus", "校区"),
            ("building", "平台楼栋名称"),
            ("room", "设施地点与房号"),
            ("description", "故障描述"),
        ):
            command.add_argument("--" + key, required=True, help=label)
        command.add_argument("--category", required=(command is prepare_form), help="平台分类名称，多级以 > 分隔")
    make_draft.add_argument("--photo", help="现场照片的本机路径")
    open_form = add_command(
        actions, ("repair", "open"), "在 Ego Lite 打开学校报修表单", browser_form,
        authentication="browser_session", effect="open_form", prepare=False,
    )
    for command in (open_form, prepare_form):
        command.add_argument("--space", type=int, help="已有报修任务空间的编号")
        command.add_argument("--resume", action="store_true", help="在用户完成登录后继续此空间")

    args = parser.parse_args()
    try:
        return args.run(args)
    except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
        output({"state": "error", "message": str(exc)})
        return 1


if __name__ == "__main__":
    sys.exit(main())
